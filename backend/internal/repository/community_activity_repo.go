package repository

import (
	"context"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

func (r *communityRepository) RecordActivity(ctx context.Context, activity service.CommunityActivity) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO community_activities(bot_id,update_id,group_chat_id,telegram_user_id,telegram_username,telegram_name,event_type,text,created_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9) ON CONFLICT(bot_id,update_id,event_type,telegram_user_id) DO NOTHING`, activity.BotID, activity.UpdateID, activity.GroupChatID, activity.TelegramUserID, activity.TelegramUsername, activity.TelegramName, activity.EventType, activity.Text, activity.CreatedAt)
	return err
}

func (r *communityRepository) ListActivities(ctx context.Context, groupID, botID int64, filter service.CommunityActivityFilter) (*service.CommunityActivityPage, error) {
	base := ` FROM community_activities a LEFT JOIN community_memberships m ON m.telegram_user_id=a.telegram_user_id AND m.group_chat_id=a.group_chat_id LEFT JOIN users u ON u.id=m.user_id AND u.deleted_at IS NULL WHERE a.group_chat_id=$1 AND a.bot_id=$2 AND ($3::bigint=0 OR u.id=$3)`
	page := &service.CommunityActivityPage{Items: []service.CommunityActivity{}, Page: filter.Page, PageSize: filter.PageSize}
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*)`+base, groupID, botID, filter.UserID).Scan(&page.Total); err != nil {
		return nil, err
	}
	rows, err := r.db.QueryContext(ctx, `SELECT a.id,COALESCE(u.id,0),a.telegram_user_id,a.telegram_username,a.telegram_name,a.event_type,a.text,a.created_at`+base+` ORDER BY a.created_at DESC,a.id DESC LIMIT $4 OFFSET $5`, groupID, botID, filter.UserID, filter.PageSize, int64(filter.Page-1)*int64(filter.PageSize))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var activity service.CommunityActivity
		if err := rows.Scan(&activity.ID, &activity.UserID, &activity.TelegramUserID, &activity.TelegramUsername, &activity.TelegramName, &activity.EventType, &activity.Text, &activity.CreatedAt); err != nil {
			return nil, err
		}
		page.Items = append(page.Items, activity)
	}
	return page, rows.Err()
}
