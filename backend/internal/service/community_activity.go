package service

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

// NormalizeCommunityActivity 兼容旧版直接保存 Telegram JSON 的活动正文。
func NormalizeCommunityActivity(activity *CommunityActivity) {
	if activity.EventType == "other" {
		var joined []communityTelegramUser
		if json.Unmarshal([]byte(activity.Text), &joined) == nil && len(joined) > 0 && joined[0].ID > 0 {
			activity.EventType = "joined"
			if activity.TelegramUserID == 0 {
				activity.TelegramUserID = joined[0].ID
				activity.TelegramUsername = joined[0].Username
				activity.TelegramName = strings.TrimSpace(joined[0].FirstName + " " + joined[0].LastName)
			}
		} else {
			var message communityTelegramMessage
			if json.Unmarshal([]byte(activity.Text), &message) == nil {
				switch {
				case len(message.NewChatMembers) > 0:
					activity.EventType = "joined"
				case message.PinnedMessage != nil:
					activity.EventType, activity.Text = "pinned", communityPinnedText(message.PinnedMessage)
				case message.MessageID > 0 && message.Chat.ID != 0:
					// 旧版 other 正文会直接存储 pinned_message 对象；新普通消息明确标记为 text。
					activity.EventType, activity.Text = "pinned", communityPinnedText(&message)
				}
			}
		}
	}
	switch activity.EventType {
	case "joined":
		activity.Text = "此用户加入群组"
		if activity.UserID > 0 {
			activity.Text += "并绑定账户"
		}
	case "left":
		activity.Text = "此用户离开群组"
	case "pinned":
		if !strings.HasPrefix(activity.Text, "置顶") {
			activity.Text = "置顶：" + activity.Text
		}
	}
}

func communityPinnedText(message *communityTelegramMessage) string {
	text := strings.TrimSpace(message.Text)
	if text == "" {
		text = strings.TrimSpace(message.Caption)
	}
	if text == "" {
		return "置顶消息"
	}
	return "置顶：" + text
}

func (s *CommunityService) ListActivities(ctx context.Context, filter CommunityActivityFilter) (*CommunityActivityPage, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Page > 1000000 || filter.UserID < 0 {
		return nil, ErrCommunityInvalid
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 20
	}
	if filter.PageSize > 100 {
		filter.PageSize = 100
	}
	c, err := s.GetSettings(ctx)
	if err != nil {
		return nil, err
	}
	groupID, _ := strconv.ParseInt(c.GroupChatID, 10, 64)
	page, err := s.repo.ListActivities(ctx, groupID, c.BotID, filter)
	if err != nil {
		return nil, err
	}
	for i := range page.Items {
		NormalizeCommunityActivity(&page.Items[i])
	}
	return page, nil
}

func (s *CommunityService) recordGroupMessage(ctx context.Context, c *CommunitySettings, updateID int64, message *communityTelegramMessage) error {
	if message.Date <= 0 {
		return nil
	}
	activity := CommunityActivity{BotID: c.BotID, UpdateID: updateID, GroupChatID: message.Chat.ID, CreatedAt: time.Unix(message.Date, 0)}
	var members []communityTelegramUser
	switch {
	case len(message.NewChatMembers) > 0:
		activity.EventType, activity.Text, members = "joined", "此用户加入群组", message.NewChatMembers
	case message.LeftChatMember != nil:
		activity.EventType, activity.Text, members = "left", "此用户离开群组", []communityTelegramUser{*message.LeftChatMember}
	case message.PinnedMessage != nil:
		activity.EventType, activity.Text = "pinned", communityPinnedText(message.PinnedMessage)
	case message.Text != "" || message.Caption != "":
		activity.EventType, activity.Text = "text", message.Text
		if activity.Text == "" {
			activity.Text = message.Caption
		}
	default:
		// 未识别的服务消息和纯媒体不输出原始 JSON，避免误导管理员。
		activity.EventType, activity.Text = "other", "群组服务消息或媒体消息"
	}
	if len(members) == 0 && message.From != nil {
		members = []communityTelegramUser{*message.From}
	}
	if len(members) == 0 {
		members = []communityTelegramUser{{}}
	}
	for _, member := range members {
		activity.TelegramUserID = member.ID
		activity.TelegramUsername = member.Username
		activity.TelegramName = strings.TrimSpace(member.FirstName + " " + member.LastName)
		if err := s.repo.RecordActivity(ctx, activity); err != nil {
			return err
		}
	}
	return nil
}
