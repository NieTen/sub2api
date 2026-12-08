//go:build integration

package repository

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func newAutoCloseIntegrationUser(t *testing.T) int64 {
	t.Helper()
	var userID int64
	err := integrationDB.QueryRowContext(context.Background(), `INSERT INTO users(email,password_hash) VALUES($1,'test') RETURNING id`, fmt.Sprintf("auto-close-%d@example.com", time.Now().UnixNano())).Scan(&userID)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := integrationDB.ExecContext(context.Background(), `DELETE FROM users WHERE id=$1`, userID)
		require.NoError(t, err)
	})
	return userID
}

func newAutoCloseIntegrationTicket(t *testing.T, userID int64, lastMessage time.Time, status string) int64 {
	t.Helper()
	repo := NewSupportTicketRepository(integrationDB)
	ticket := &service.SupportTicket{UserID: userID, Subject: "无回复自动关闭测试"}
	message := &service.SupportTicketMessage{SenderID: userID, SenderRole: "user", Source: "web", Content: "工单首条消息"}
	require.NoError(t, repo.CreateTicket(context.Background(), ticket, message, nil))
	_, err := integrationDB.ExecContext(context.Background(), `UPDATE support_tickets SET created_at=$2,last_message_at=$2,status=$3,updated_at=NOW() WHERE id=$1`, ticket.ID, lastMessage, status)
	require.NoError(t, err)
	_, err = integrationDB.ExecContext(context.Background(), `UPDATE support_ticket_messages SET created_at=$2 WHERE id=$1`, message.ID, lastMessage)
	require.NoError(t, err)
	return ticket.ID
}

func TestSupportTicketAutoCloseIntegrationBoundaryBatchAndReopen(t *testing.T) {
	ctx := context.Background()
	repo := NewSupportTicketRepository(integrationDB)
	userID := newAutoCloseIntegrationUser(t)
	// 使用历史截止时间隔离其他集成测试的当前工单，验证严格边界而无需等待七天。
	cutoff := time.Date(1900, time.January, 8, 0, 0, 0, 0, time.UTC)
	old := cutoff.Add(-time.Microsecond)
	first := newAutoCloseIntegrationTicket(t, userID, old, "open")
	exact := newAutoCloseIntegrationTicket(t, userID, cutoff, "open")
	recent := newAutoCloseIntegrationTicket(t, userID, cutoff.Add(time.Microsecond), "open")
	alreadyClosed := newAutoCloseIntegrationTicket(t, userID, old, "closed")
	newAutoCloseIntegrationTicket(t, userID, old, "open")
	newAutoCloseIntegrationTicket(t, userID, old, "open")
	for _, expected := range []int64{2, 1, 0} {
		closed, err := repo.CloseInactiveTickets(ctx, cutoff, 2)
		require.NoError(t, err)
		require.Equal(t, expected, closed)
	}
	for _, id := range []int64{exact, recent} {
		ticket, err := repo.GetTicket(ctx, id)
		require.NoError(t, err)
		require.Equal(t, "open", ticket.Status)
	}
	for _, id := range []int64{first, alreadyClosed} {
		ticket, err := repo.GetTicket(ctx, id)
		require.NoError(t, err)
		require.Equal(t, "closed", ticket.Status)
		require.True(t, old.Equal(ticket.LastMessageAt))
	}
	var messages, notifications int
	require.NoError(t, integrationDB.QueryRowContext(ctx, `SELECT COUNT(m.id) FROM support_ticket_messages m JOIN support_tickets t ON t.id=m.ticket_id WHERE t.user_id=$1`, userID).Scan(&messages))
	require.NoError(t, integrationDB.QueryRowContext(ctx, `SELECT COUNT(n.id) FROM support_ticket_notifications n JOIN support_tickets t ON t.id=n.ticket_id WHERE t.user_id=$1`, userID).Scan(&notifications))
	require.Equal(t, 6, messages)
	require.Equal(t, 12, notifications)
	// 手工重开不伪造回复时间；新增真实回复后才重新开始七天计时。
	require.NoError(t, repo.SetStatus(ctx, first, "open"))
	closed, err := repo.CloseInactiveTickets(ctx, cutoff, 100)
	require.NoError(t, err)
	require.EqualValues(t, 1, closed)
	require.NoError(t, repo.SetStatus(ctx, first, "open"))
	require.NoError(t, repo.AddMessage(ctx, &service.SupportTicketMessage{TicketID: first, SenderID: userID, SenderRole: "user", Source: "web", Content: "重新打开后补充回复"}, nil))
	closed, err = repo.CloseInactiveTickets(ctx, cutoff, 100)
	require.NoError(t, err)
	require.Zero(t, closed)
}

func TestSupportTicketAutoCloseIntegrationUserAndAdminRepliesResetClock(t *testing.T) {
	ctx := context.Background()
	repo := NewSupportTicketRepository(integrationDB)
	userID := newAutoCloseIntegrationUser(t)
	cutoff := time.Date(1900, time.January, 8, 0, 0, 0, 0, time.UTC)
	for _, reply := range []struct{ role, source string }{{"user", "web"}, {"admin", "web"}, {"admin", "telegram"}} {
		id := newAutoCloseIntegrationTicket(t, userID, cutoff.Add(-time.Hour), "open")
		require.NoError(t, repo.AddMessage(ctx, &service.SupportTicketMessage{TicketID: id, SenderID: userID, SenderRole: reply.role, Source: reply.source, Content: "最近回复"}, nil))
	}
	closed, err := repo.CloseInactiveTickets(ctx, cutoff, 100)
	require.NoError(t, err)
	require.Zero(t, closed)
}

func TestSupportTicketAutoCloseIntegrationSkipsConcurrentReplyAndRechecksAfterCommit(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	repo := NewSupportTicketRepository(integrationDB)
	userID := newAutoCloseIntegrationUser(t)
	cutoff := time.Date(1900, time.January, 8, 0, 0, 0, 0, time.UTC)
	id := newAutoCloseIntegrationTicket(t, userID, cutoff.Add(-time.Hour), "open")
	tx, err := integrationDB.BeginTx(ctx, nil)
	require.NoError(t, err)
	defer tx.Rollback()
	var status string
	require.NoError(t, tx.QueryRowContext(ctx, `SELECT status FROM support_tickets WHERE id=$1 FOR UPDATE`, id).Scan(&status))
	// 回复尚未提交时跳过持锁行；提交后重新扫描也不能按旧时间关闭。
	closed, err := repo.CloseInactiveTickets(ctx, cutoff, 100)
	require.NoError(t, err)
	require.Zero(t, closed)
	require.NoError(t, insertSupportMessage(ctx, tx, &service.SupportTicketMessage{TicketID: id, SenderID: userID, SenderRole: "admin", Source: "web", Content: "并发回复"}, nil))
	require.NoError(t, tx.Commit())
	closed, err = repo.CloseInactiveTickets(ctx, cutoff, 100)
	require.NoError(t, err)
	require.Zero(t, closed)
	ticket, err := repo.GetTicket(ctx, id)
	require.NoError(t, err)
	require.Equal(t, "open", ticket.Status)
}
