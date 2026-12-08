package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestCommunityAdminMemberLookupUsesUserPrimaryKey(t *testing.T) {
	r, mock := communityTestRepo(t)
	mock.ExpectQuery(`SELECT u.id,u.email,u.username,u.status,.*WHERE u.id=\$3 AND u.deleted_at IS NULL`).WithArgs(int64(-100), int64(88), int64(2)).WillReturnRows(sqlmock.NewRows([]string{"user_id", "email", "username", "user_status", "telegram_user_id", "telegram_username", "telegram_name", "status", "joined_at", "invite_expires_at", "join_blocked", "telegram_ban_applied"}).AddRow(2, "user@example.com", "用户", "disabled", 99, "alice", "成员", "left", nil, nil, true, true))
	member, err := r.GetMember(context.Background(), -100, 88, 2)
	require.NoError(t, err)
	require.EqualValues(t, 2, member.UserID)
	require.EqualValues(t, 99, member.TelegramUserID)
	require.True(t, member.JoinBlocked)
	require.True(t, member.TelegramBanApplied)
	require.Equal(t, "disabled", member.UserStatus)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestCommunityUnbindInvalidatesCredentialsAtomicallyWithoutRemovingRestriction(t *testing.T) {
	for _, failure := range []bool{false, true} {
		t.Run(map[bool]string{false: "解绑提交", true: "清理失败整体回滚"}[failure], func(t *testing.T) {
			r, mock := communityTestRepo(t)
			mock.ExpectBegin()
			mock.ExpectQuery(`SELECT id FROM users WHERE id=\$1 AND deleted_at IS NULL FOR NO KEY UPDATE`).WithArgs(int64(2)).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(2))
			mock.ExpectExec(`UPDATE community_invites SET status='revoke_pending'.*WHERE user_id=\$1 AND status='active'`).WithArgs(int64(2)).WillReturnResult(sqlmock.NewResult(0, 1))
			mock.ExpectExec(`UPDATE community_challenges SET status='superseded'.*WHERE user_id=\$1 AND status IN \('waiting','claimed','confirmed'\)`).WithArgs(int64(2)).WillReturnResult(sqlmock.NewResult(0, 1))
			mock.ExpectExec(`DELETE FROM community_invite_leases WHERE user_id=\$1`).WithArgs(int64(2)).WillReturnResult(sqlmock.NewResult(0, 1))
			deletion := mock.ExpectExec(`DELETE FROM community_memberships WHERE user_id=\$1`).WithArgs(int64(2))
			broken := errors.New("删除绑定失败")
			if failure {
				deletion.WillReturnError(broken)
				mock.ExpectRollback()
			} else {
				deletion.WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectCommit()
			}
			err := r.UnbindMember(context.Background(), 2)
			if failure {
				require.ErrorIs(t, err, broken)
			} else {
				require.NoError(t, err)
			}
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestCommunityUnbindOldInviteCannotRestoreMembership(t *testing.T) {
	r, mock := communityTestRepo(t)
	mock.ExpectBegin()
	communityExpectAdmissionLock(mock)
	mock.ExpectQuery(`SELECT user_id FROM community_invites`).WithArgs("old-invite", int64(-100), int64(88)).WillReturnRows(sqlmock.NewRows([]string{"user_id"}).AddRow(2))
	communityExpectActiveLock(mock)
	communityExpectJoinNotBlocked(mock, 2)
	communityExpectAdmissionAllowed(mock)
	mock.ExpectQuery(`SELECT .* FROM community_memberships WHERE user_id=\$1 FOR UPDATE`).WithArgs(int64(2)).WillReturnError(sql.ErrNoRows)
	// 解绑后无旧授权 ID；撤销队列中的邀请不能再命中有效链接或同事件重试分支。
	mock.ExpectQuery(`SELECT .* FROM community_invites .*status='active' AND expires_at>NOW\(\).*FOR UPDATE`).WithArgs("old-invite", int64(2), int64(99), int64(-100), int64(88), int64(0), int64(1000), int64(0), int64(25), int64(-1)).WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()
	member, invite, err := r.AuthorizeJoin(context.Background(), "old-invite", service.CommunityTelegramIdentity{ID: 99}, -100, 1000, 25, 88, false)
	require.ErrorIs(t, err, service.ErrCommunityNotFound)
	require.Nil(t, member)
	require.Nil(t, invite)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestCommunityKickMarksMemberLeftWithoutCreatingModeratorBan(t *testing.T) {
	r, mock := communityTestRepo(t)
	at := time.Date(2026, time.December, 8, 10, 30, 0, 0, time.UTC)
	mock.ExpectBegin()
	communityExpectAdmissionLock(mock)
	joinedAt := time.Date(2026, time.December, 1, 10, 0, 0, 0, time.UTC)
	memberRows := sqlmock.NewRows([]string{"user_id", "telegram_user_id", "telegram_username", "telegram_name", "group_chat_id", "status", "joined_at", "authorized_invite_id", "last_event_date", "last_update_id", "bound_at"}).AddRow(2, 99, "alice", "用户", -100, "joined", joinedAt, 7, 100, 2, joinedAt)
	mock.ExpectQuery(`SELECT .* FROM community_memberships WHERE telegram_user_id=\$1`).WithArgs(int64(99)).WillReturnRows(memberRows)
	mock.ExpectQuery(`SELECT id FROM users WHERE id=\$1 FOR NO KEY UPDATE`).WithArgs(int64(2)).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(2))
	mock.ExpectQuery(`SELECT .* FROM community_memberships WHERE telegram_user_id=\$1 FOR UPDATE`).WithArgs(int64(99)).WillReturnRows(sqlmock.NewRows([]string{"user_id", "telegram_user_id", "telegram_username", "telegram_name", "group_chat_id", "status", "joined_at", "authorized_invite_id", "last_event_date", "last_update_id", "bound_at"}).AddRow(2, 99, "alice", "用户", -100, "joined", joinedAt, 7, 100, 2, joinedAt))
	mock.ExpectExec(`UPDATE community_memberships SET status='left',authorized_invite_id=NULL,updated_at=\$4 WHERE user_id=\$1 AND telegram_user_id=\$2 AND group_chat_id=\$3`).WithArgs(int64(2), int64(99), int64(-100), at).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE community_invites SET status='revoke_pending'.*WHERE user_id=\$1 AND status='active'`).WithArgs(int64(2)).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	require.NoError(t, r.RecordCommunityKick(context.Background(), 99, -100, at))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestCommunityRestrictionTracksOnlyItsTelegramBan(t *testing.T) {
	r, mock := communityTestRepo(t)
	mock.ExpectExec(`UPDATE community_join_restrictions SET telegram_ban_applied=\$2 WHERE user_id=\$1`).WithArgs(int64(2), true).WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, r.SetJoinRestrictionTelegramBan(context.Background(), 2, true))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestCommunityUnbindInvalidatesInflightInviteLease(t *testing.T) {
	r, mock := communityTestRepo(t)
	mock.ExpectBegin()
	communityExpectAdmissionLock(mock)
	communityExpectActiveLock(mock)
	communityExpectJoinNotBlocked(mock, 2)
	communityExpectAdmissionAllowed(mock)
	mock.ExpectExec(`DELETE FROM community_invite_leases l WHERE l.user_id=\$1.*lease_token=\$3`).WithArgs(int64(2), int64(-100), "stale-lease").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectRollback()
	err := r.SaveInvite(context.Background(), &service.CommunityInvite{UserID: 2, GroupChatID: -100}, "stale-lease")
	require.ErrorIs(t, err, service.ErrCommunityConflict)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestCommunityUnbindStaleMembershipLookupCannotRestoreDeletedBinding(t *testing.T) {
	r, mock := communityTestRepo(t)
	mock.ExpectBegin()
	communityExpectAdmissionLock(mock)
	mock.ExpectQuery(`SELECT user_id FROM community_memberships`).WithArgs(int64(99), int64(-100)).WillReturnRows(sqlmock.NewRows([]string{"user_id"}).AddRow(2))
	communityExpectActiveLock(mock)
	communityExpectAdmissionAllowed(mock)
	mock.ExpectQuery(`SELECT .* FROM community_memberships WHERE user_id=\$1 FOR UPDATE`).WithArgs(int64(2)).WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()
	require.ErrorIs(t, r.MarkMembership(context.Background(), 99, -100, "joined", 1001, 26), service.ErrCommunityNotFound)
	require.NoError(t, mock.ExpectationsWereMet())
}
