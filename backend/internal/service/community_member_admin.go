package service

import (
	"context"
	"net/http"
	"strconv"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

var (
	ErrCommunityRemoveFailed  = infraerrors.New(http.StatusBadGateway, "COMMUNITY_REMOVE_FAILED", "已禁止该账户再次入群，但移出群组未完成，请重试拉黑并移出")
	ErrCommunityUnblockFailed = infraerrors.New(http.StatusBadGateway, "COMMUNITY_UNBLOCK_FAILED", "恢复 Telegram 入群权限失败，账户仍保持禁入，请重试")
)

func (s *CommunityService) GetMember(ctx context.Context, userID int64) (*CommunityMemberItem, error) {
	if userID <= 0 {
		return nil, ErrCommunityInvalid
	}
	c, err := s.GetSettings(ctx)
	if err != nil {
		return nil, err
	}
	groupID, _ := strconv.ParseInt(c.GroupChatID, 10, 64)
	return s.repo.GetMember(ctx, groupID, c.BotID, userID)
}

func (s *CommunityService) UnbindMember(ctx context.Context, userID int64) error {
	if userID <= 0 {
		return ErrCommunityInvalid
	}
	return s.repo.UnbindMember(ctx, userID)
}

// SetMemberAccess 仅更新是否可领取后续入群邀请。
func (s *CommunityService) SetMemberAccess(ctx context.Context, userID int64, blocked bool) (*CommunityMemberAccess, error) {
	if userID <= 0 {
		return nil, ErrCommunityInvalid
	}
	if err := s.repo.SetJoinBlocked(ctx, userID, blocked); err != nil {
		return nil, err
	}
	return &CommunityMemberAccess{UserID: userID, JoinBlocked: blocked}, nil
}

type communityUnbanMemberRequest struct {
	ChatID       string `json:"chat_id"`
	UserID       int64  `json:"user_id"`
	OnlyIfBanned bool   `json:"only_if_banned"`
}

// SetMemberBlock 拉黑时先持久化禁入，再移出群组；外部失败时保留限制并允许重试。
func (s *CommunityService) SetMemberBlock(ctx context.Context, userID int64, blocked bool) (*CommunityMemberAccess, error) {
	if userID <= 0 {
		return nil, ErrCommunityInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	c, err := s.GetSettings(ctx)
	if err != nil {
		return nil, err
	}
	groupID, _ := strconv.ParseInt(c.GroupChatID, 10, 64)
	member, err := s.repo.GetMember(ctx, groupID, c.BotID, userID)
	if err != nil {
		return nil, err
	}
	if blocked {
		if err = s.repo.SetJoinBlocked(ctx, userID, true); err != nil {
			return nil, err
		}
	}
	if blocked && member.TelegramUserID > 0 {
		if err = s.ejectJoinBlockedMember(ctx, c, userID, member.TelegramUserID, groupID); err != nil {
			return nil, ErrCommunityRemoveFailed.WithCause(err)
		}
	}
	if !blocked {
		if member.JoinBlocked && member.TelegramBanApplied && member.TelegramUserID > 0 {
			if _, err = s.updateTelegramMemberBlock(ctx, c, member.TelegramUserID, false); err != nil {
				return nil, ErrCommunityUnblockFailed.WithCause(err)
			}
		}
		if err = s.repo.SetJoinBlocked(ctx, userID, false); err != nil {
			return nil, err
		}
	}
	return &CommunityMemberAccess{UserID: userID, JoinBlocked: blocked}, nil
}

func (s *CommunityService) updateTelegramMemberBlock(ctx context.Context, c *CommunitySettings, telegramID int64, blocked bool) (bool, error) {
	shared, err := s.delivery.loadSettings(ctx)
	if err != nil {
		return false, err
	}
	if shared.TelegramBotToken == "" || c.GroupChatID == "" || telegramID == c.BotID {
		return false, ErrCommunityInvalid
	}
	if blocked {
		current, err := s.getChatMember(ctx, shared.TelegramBotToken, c.GroupChatID, telegramID)
		if err != nil {
			return false, err
		}
		if communityMemberPrivileged(current) {
			return false, ErrCommunityConflict
		}
		// 已离群或已被封禁均已达到移出目标，保留外部管理员已有封禁。
		if !communityMemberPresent(current) {
			return false, nil
		}
		if err = s.delivery.telegramJSON(ctx, shared.TelegramBotToken, "banChatMember", communityBanMemberRequest{ChatID: c.GroupChatID, UserID: telegramID, RevokeMessages: false}, nil); err != nil {
			return false, err
		}
		return true, nil
	}
	return false, s.delivery.telegramJSON(ctx, shared.TelegramBotToken, "unbanChatMember", communityUnbanMemberRequest{ChatID: c.GroupChatID, UserID: telegramID, OnlyIfBanned: true}, nil)
}

func (s *CommunityService) ejectJoinBlockedMember(ctx context.Context, c *CommunitySettings, userID, telegramID, groupID int64) error {
	shared, err := s.delivery.loadSettings(ctx)
	if err != nil {
		return err
	}
	if shared.TelegramBotToken == "" || c.GroupChatID == "" || telegramID == c.BotID {
		return ErrCommunityInvalid
	}
	current, err := s.getChatMember(ctx, shared.TelegramBotToken, c.GroupChatID, telegramID)
	if err != nil {
		return err
	}
	if communityMemberPrivileged(current) {
		return ErrCommunityConflict
	}
	if communityMemberPresent(current) {
		// 先记录封禁归属；若 Telegram 调用结果不确定，解除禁入时仍可安全重试 unban。
		if err = s.repo.SetJoinRestrictionTelegramBan(ctx, userID, true); err != nil {
			return err
		}
		if err = s.delivery.telegramJSON(ctx, shared.TelegramBotToken, "banChatMember", communityBanMemberRequest{ChatID: c.GroupChatID, UserID: telegramID, RevokeMessages: false}, nil); err != nil {
			return err
		}
	}
	return s.repo.RecordCommunityKick(ctx, telegramID, groupID, time.Now())
}
