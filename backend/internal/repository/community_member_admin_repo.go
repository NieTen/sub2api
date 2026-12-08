package repository

import (
	"context"
	"database/sql"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// GetMember 按网站用户主键精确查询，沿用成员列表的当前群状态口径。
func (r *communityRepository) GetMember(ctx context.Context, groupID, botID, userID int64) (*service.CommunityMemberItem, error) {
	const query = `SELECT u.id,u.email,u.username,u.status,
	COALESCE(m.telegram_user_id,0),COALESCE(m.telegram_username,''),COALESCE(m.telegram_name,''),
		CASE WHEN m.status='banned' OR EXISTS(SELECT 1 FROM community_bans b WHERE b.group_chat_id=$1 AND (b.user_id=u.id OR b.telegram_user_id=m.telegram_user_id)) THEN 'banned' WHEN m.status='joined' THEN 'joined' WHEN inv.expires_at IS NOT NULL THEN 'pending' ELSE COALESCE(m.status,'not_joined') END,
		m.joined_at,inv.expires_at,(restriction.user_id IS NOT NULL),COALESCE(restriction.telegram_ban_applied,FALSE)
	FROM users u
	LEFT JOIN community_join_restrictions restriction ON restriction.user_id=u.id
	LEFT JOIN community_memberships m ON m.user_id=u.id AND m.group_chat_id=$1
	LEFT JOIN LATERAL (SELECT i.expires_at FROM community_invites i WHERE i.user_id=u.id AND i.group_chat_id=$1 AND i.bot_id=$2 AND i.status='active' AND i.expires_at>NOW() ORDER BY i.id DESC LIMIT 1) inv ON TRUE
	WHERE u.id=$3 AND u.deleted_at IS NULL`
	item := &service.CommunityMemberItem{}
	err := r.db.QueryRowContext(ctx, query, groupID, botID, userID).Scan(&item.UserID, &item.Email, &item.Username, &item.UserStatus, &item.TelegramUserID, &item.TelegramUsername, &item.TelegramName, &item.Status, &item.JoinedAt, &item.InviteExpiresAt, &item.JoinBlocked, &item.TelegramBanApplied)
	if err != nil {
		return nil, communityError(err)
	}
	return item, nil
}

// UnbindMember 与领取邀请、认领身份共用用户锁，先作废所有旧凭证再释放绑定。
func (r *communityRepository) UnbindMember(ctx context.Context, userID int64) error {
	return r.transaction(ctx, func(tx *sql.Tx) error {
		var id int64
		if err := tx.QueryRowContext(ctx, `SELECT id FROM users WHERE id=$1 AND deleted_at IS NULL FOR NO KEY UPDATE`, userID).Scan(&id); err != nil {
			return err
		}
		// 删除生成租约后，在途 Telegram 链接无法保存；旧入群事件也失去授权记录。
		for _, query := range []string{
			`UPDATE community_invites SET status='revoke_pending',available_at=NOW() WHERE user_id=$1 AND status='active'`,
			`UPDATE community_challenges SET status='superseded',updated_at=NOW() WHERE user_id=$1 AND status IN ('waiting','claimed','confirmed')`,
			`DELETE FROM community_invite_leases WHERE user_id=$1`,
			`DELETE FROM community_memberships WHERE user_id=$1`,
		} {
			if _, err := tx.ExecContext(ctx, query, userID); err != nil {
				return err
			}
		}
		// 禁入记录独立保留，解绑不会解除管理员限制。
		return nil
	})
}
