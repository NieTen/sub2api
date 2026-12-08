package repository

import (
	"context"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestCommunityBanInvalidatesAllJoinCredentialsUnderUserLock(t *testing.T) {
	for _, blocked := range []bool{true, false} {
		t.Run(map[bool]string{true: "禁止加入", false: "解除禁入"}[blocked], func(t *testing.T) {
			r, mock := communityTestRepo(t)
			mock.ExpectBegin()
			mock.ExpectQuery(`SELECT id FROM users WHERE id=\$1 AND deleted_at IS NULL FOR NO KEY UPDATE`).WithArgs(int64(2)).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(2))
			if blocked {
				mock.ExpectExec(`INSERT INTO community_join_restrictions`).WithArgs(int64(2)).WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectExec(`UPDATE community_invites SET status='revoke_pending'.*WHERE user_id=\$1 AND status='active'`).WithArgs(int64(2)).WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectExec(`UPDATE community_challenges SET status='superseded'.*WHERE user_id=\$1 AND status IN`).WithArgs(int64(2)).WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectExec(`DELETE FROM community_invite_leases WHERE user_id=\$1`).WithArgs(int64(2)).WillReturnResult(sqlmock.NewResult(0, 1))
			} else {
				mock.ExpectExec(`DELETE FROM community_join_restrictions WHERE user_id=\$1`).WithArgs(int64(2)).WillReturnResult(sqlmock.NewResult(0, 1))
			}
			mock.ExpectCommit()
			require.NoError(t, r.SetJoinBlocked(context.Background(), 2, blocked))
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestCommunityBanPrecedesPaymentAndIdentityReservation(t *testing.T) {
	r, mock := communityTestRepo(t)
	mock.ExpectBegin()
	communityExpectAdmissionLock(mock)
	mock.ExpectQuery(`SELECT user_id FROM community_invites`).WithArgs("old-invite", int64(-100), int64(88)).WillReturnRows(sqlmock.NewRows([]string{"user_id"}).AddRow(2))
	mock.ExpectQuery(`SELECT id FROM users.*FOR NO KEY UPDATE`).WithArgs(int64(2)).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(2))
	mock.ExpectQuery(regexp.QuoteMeta(communityJoinBlockedQuery)).WithArgs(int64(2)).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectRollback()
	_, _, err := r.AuthorizeJoin(context.Background(), "old-invite", service.CommunityTelegramIdentity{ID: 99}, -100, 1000, 25, 88, true)
	require.ErrorIs(t, err, service.ErrCommunityJoinBlocked)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestCommunityBanPreventsAlreadyCreatedTelegramLinkFromBeingSaved(t *testing.T) {
	r, mock := communityTestRepo(t)
	mock.ExpectBegin()
	communityExpectAdmissionLock(mock)
	mock.ExpectQuery(`SELECT id FROM users.*FOR NO KEY UPDATE`).WithArgs(int64(2)).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(2))
	mock.ExpectQuery(regexp.QuoteMeta(communityJoinBlockedQuery)).WithArgs(int64(2)).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectRollback()
	err := r.SaveInvite(context.Background(), &service.CommunityInvite{UserID: 2, GroupChatID: -100, URL: "https://t.me/+new-link"}, "lease")
	require.ErrorIs(t, err, service.ErrCommunityJoinBlocked)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestCommunityMembersSearchTelegramIdentityAndOrderByLatestJoin(t *testing.T) {
	for _, search := range []string{"Lyoko6", "@Lyoko6", "a ca", "5639813059"} {
		t.Run(search, func(t *testing.T) {
			r, mock := communityTestRepo(t)
			require.Contains(t, communityMemberListBase, "m.telegram_name ILIKE $4")
			require.Contains(t, communityMemberListBase, "m.telegram_username ILIKE $4")
			require.Contains(t, communityMemberListBase, "('@'||m.telegram_username) ILIKE $4")
			require.Contains(t, communityMemberListBase, "m.telegram_user_id::text=$3")
			pattern := "%" + search + "%"
			mock.ExpectQuery(`WITH members AS .*SELECT COUNT\(\*\).*FROM members`).WithArgs(int64(-100), int64(88), search, pattern).WillReturnRows(sqlmock.NewRows([]string{"total", "joined", "not_joined", "pending", "left", "banned"}).AddRow(1, 1, 0, 0, 0, 0))
			joinedAt := time.Now().Add(-time.Hour)
			mock.ExpectQuery(`WITH members AS .*SELECT user_id,email.*ORDER BY user_id DESC LIMIT \$6 OFFSET \$7`).WithArgs(int64(-100), int64(88), search, pattern, "all", 20, int64(0)).WillReturnRows(sqlmock.NewRows([]string{"user_id", "email", "username", "user_status", "telegram_user_id", "telegram_username", "telegram_name", "status", "joined_at", "invite_expires_at", "join_blocked", "telegram_ban_applied"}).AddRow(2, "user@example.com", "账户", "active", 5639813059, "Lyoko6", "a ca", "joined", joinedAt, nil, true, true))
			page, err := r.ListMembers(context.Background(), -100, 88, service.CommunityMemberFilter{Search: search})
			require.NoError(t, err)
			require.Len(t, page.Items, 1)
			require.True(t, page.Items[0].JoinBlocked)
			require.True(t, page.Items[0].TelegramBanApplied)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestCommunityActivityFiltersGroupAndBoundAccount(t *testing.T) {
	r, mock := communityTestRepo(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM community_activities.*a.group_chat_id=\$1 AND a.bot_id=\$2 AND \(\$3::bigint=0 OR u.id=\$3\)`).WithArgs(int64(-100), int64(88), int64(2)).WillReturnRows(sqlmock.NewRows([]string{"total"}).AddRow(1))
	mock.ExpectQuery(`SELECT a.id.*ORDER BY a.created_at DESC,a.id DESC LIMIT \$4 OFFSET \$5`).WithArgs(int64(-100), int64(88), int64(2), 20, int64(0)).WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "telegram_user_id", "telegram_username", "telegram_name", "event_type", "text", "created_at"}).AddRow(7, 2, 99, "alice", "用户", "joined", "此用户加入群组", time.Now()))
	page, err := r.ListActivities(context.Background(), -100, 88, service.CommunityActivityFilter{Page: 1, PageSize: 20, UserID: 2})
	require.NoError(t, err)
	require.Equal(t, int64(1), page.Total)
	require.Equal(t, int64(2), page.Items[0].UserID)
	require.NoError(t, mock.ExpectationsWereMet())
}
