package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestSupportTicketAutoCloseLocksAndRechecksOnlyExpiredNonClosedTickets(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	cutoff := time.Date(2026, time.November, 22, 12, 30, 0, 0, time.UTC)
	// 两处严格小于判断保证恰满七天尚不关闭；行锁与消息事务互斥，自动关闭不改回复时间。
	mock.ExpectExec(`WITH inactive AS \( SELECT id FROM support_tickets WHERE status <> 'closed' AND last_message_at < \$1 ORDER BY last_message_at,id LIMIT \$2 FOR UPDATE SKIP LOCKED \) UPDATE support_tickets t SET status='closed',updated_at=NOW\(\) FROM inactive i WHERE t.id=i.id AND t.status <> 'closed' AND t.last_message_at < \$1`).WithArgs(cutoff, 100).WillReturnResult(sqlmock.NewResult(0, 12))
	closed, err := NewSupportTicketRepository(db).CloseInactiveTickets(context.Background(), cutoff, 100)
	require.NoError(t, err)
	require.EqualValues(t, 12, closed)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestSupportTicketAutoCloseLimitsBatchAndPropagatesFailure(t *testing.T) {
	for _, tc := range []struct{ input, expected int }{{0, 100}, {5000, 1000}} {
		db, mock, err := sqlmock.New()
		require.NoError(t, err)
		cutoff := time.Now().Add(-168 * time.Hour)
		broken := errors.New("扫描失败")
		mock.ExpectExec(`WITH inactive AS`).WithArgs(cutoff, tc.expected).WillReturnError(broken)
		closed, err := NewSupportTicketRepository(db).CloseInactiveTickets(context.Background(), cutoff, tc.input)
		require.ErrorIs(t, err, broken)
		require.Zero(t, closed)
		require.NoError(t, mock.ExpectationsWereMet())
		mock.ExpectClose()
		require.NoError(t, db.Close())
	}
}
