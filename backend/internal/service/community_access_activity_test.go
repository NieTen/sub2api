package service

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestCommunityBlockedUserCannotJoinDespitePayment(t *testing.T) {
	s, repo, telegram := communityTestService(t)
	communityVIPSettings(t, s, true, true)
	repo.paid, repo.blocked = true, true
	repo.invite = &CommunityInvite{URL: "https://t.me/+existing", Status: "active", ExpiresAt: time.Now().Add(time.Hour)}
	state, err := s.Get(context.Background(), 1)
	require.NoError(t, err)
	require.True(t, state.JoinBlocked)
	require.False(t, state.Eligible)
	require.False(t, state.ShowJoinPrompt)
	require.Nil(t, state.Invite)
	require.Nil(t, state.Challenge)
	_, err = s.CreateInvite(context.Background(), 1, CommunityInviteInput{})
	require.ErrorIs(t, err, ErrCommunityJoinBlocked)
	_, err = s.StartVerification(context.Background(), 1)
	require.ErrorIs(t, err, ErrCommunityJoinBlocked)
	require.Empty(t, telegram.methods)
	require.Zero(t, repo.paidChecks)
}

func TestCommunityBanRejectsOldInvitationAndCanBeReversed(t *testing.T) {
	s, repo, telegram := communityTestService(t)
	state, err := s.CreateInvite(context.Background(), 1, CommunityInviteInput{})
	require.NoError(t, err)
	c, shared, err := s.checkedConfiguration(context.Background())
	require.NoError(t, err)
	repo.blocked = true
	request := &communityTelegramJoinRequest{Chat: communityTelegramChat{ID: -100}, From: communityTelegramUser{ID: 42}, Date: time.Now().Unix(), InviteLink: &communityTelegramInvite{InviteLink: state.Invite.URL}}
	require.NoError(t, s.processJoinRequest(context.Background(), c, shared, 20, request))
	require.Nil(t, repo.member)
	require.Contains(t, telegram.methods, "declineChatJoinRequest")
	require.NotContains(t, telegram.methods, "approveChatJoinRequest")
	access, err := s.SetMemberAccess(context.Background(), 1, false)
	require.NoError(t, err)
	require.False(t, access.JoinBlocked)
	require.NoError(t, s.processJoinRequest(context.Background(), c, shared, 21, request))
	require.Contains(t, telegram.methods, "approveChatJoinRequest")
}

func TestCommunityBanPreservesExistingMemberButRejectsRejoin(t *testing.T) {
	for _, present := range []bool{true, false} {
		t.Run(map[bool]string{true: "群内权限变更保留", false: "离群后重新加入拒绝"}[present], func(t *testing.T) {
			s, repo, telegram := communityTestService(t)
			joinedAt := time.Now().Add(-time.Hour)
			repo.blocked = true
			repo.member = &CommunityMembership{UserID: 1, TelegramUserID: 42, GroupChatID: -100, Status: "joined", JoinedAt: &joinedAt, AuthorizedInviteID: 10}
			telegram.present = true
			c, shared, err := s.checkedConfiguration(context.Background())
			require.NoError(t, err)
			oldStatus := "left"
			if present {
				oldStatus = "member"
			}
			update := &communityTelegramMemberUpdate{Chat: communityTelegramChat{ID: -100}, Date: time.Now().Unix(), OldChatMember: communityTelegramMember{Status: oldStatus}, NewChatMember: communityTelegramMember{User: communityTelegramUser{ID: 42}, Status: "member"}}
			require.NoError(t, s.processMemberUpdate(context.Background(), c, shared, 20, update))
			if present {
				require.NotContains(t, telegram.methods, "banChatMember")
				require.Equal(t, "joined", repo.member.Status)
			} else {
				require.Contains(t, telegram.methods, "banChatMember")
				require.Equal(t, "left", repo.member.Status)
			}
		})
	}
}

func TestCommunityBanReadFailureRetainsRetryWithoutKicking(t *testing.T) {
	s, repo, telegram := communityTestService(t)
	dbErr := errors.New("禁入策略查询暂时失败")
	repo.blockedErr = dbErr
	_, err := s.Get(context.Background(), 1)
	require.ErrorIs(t, err, dbErr)
	_, err = s.CreateInvite(context.Background(), 1, CommunityInviteInput{})
	require.ErrorIs(t, err, dbErr)
	require.Empty(t, telegram.methods)
}

func TestCommunityBanRacingMembershipUpdatePreservesOnlyExistingMembers(t *testing.T) {
	for _, tc := range []struct {
		name, membershipStatus, oldStatus string
		wantPreserved                     bool
	}{
		{name: "群内权限变更期间禁入不会误踢", membershipStatus: "joined", oldStatus: "member", wantPreserved: true},
		{name: "重新加入期间禁入仍移除", membershipStatus: "joined", oldStatus: "left"},
		{name: "首次加入期间禁入仍移除", membershipStatus: "pending", oldStatus: "left"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, repo, telegram := communityTestService(t)
			repo.blocked = tc.wantPreserved
			repo.blockOnJoinedMark = !tc.wantPreserved
			joinedAt := time.Now().Add(-time.Hour)
			repo.member = &CommunityMembership{UserID: 1, TelegramUserID: 42, GroupChatID: -100, Status: tc.membershipStatus, AuthorizedInviteID: 10}
			if tc.membershipStatus == "joined" {
				repo.member.JoinedAt = &joinedAt
			}
			telegram.present = true
			c, shared, err := s.checkedConfiguration(context.Background())
			require.NoError(t, err)
			update := &communityTelegramMemberUpdate{Chat: communityTelegramChat{ID: -100}, Date: time.Now().Unix(), OldChatMember: communityTelegramMember{Status: tc.oldStatus}, NewChatMember: communityTelegramMember{User: communityTelegramUser{ID: 42}, Status: "member"}}
			require.NoError(t, s.processMemberUpdate(context.Background(), c, shared, 20, update))
			require.True(t, repo.blocked)
			if tc.wantPreserved {
				require.NotContains(t, telegram.methods, "banChatMember")
				require.Equal(t, "joined", repo.member.Status)
				require.Empty(t, repo.marked)
			} else {
				require.Contains(t, telegram.methods, "banChatMember")
				require.Equal(t, []string{"left"}, repo.marked)
			}
		})
	}
}

func TestCommunityBanRevocationReleasesPendingMembershipBeforeLinkExpires(t *testing.T) {
	s, repo, telegram := communityTestService(t)
	repo.blocked = true
	repo.member = &CommunityMembership{UserID: 1, TelegramUserID: 42, GroupChatID: -100, Status: "pending", AuthorizedInviteID: 10}
	c, shared, err := s.checkedConfiguration(context.Background())
	require.NoError(t, err)
	err = s.reconcileExpiringInvite(context.Background(), c, shared, CommunityInvite{ID: 10, BotID: 77, UserID: 1, TelegramUserID: 42, GroupChatID: -100, ExpiresAt: time.Now().Add(time.Hour), Status: "revoke_pending"})
	require.NoError(t, err)
	require.Nil(t, repo.member)
	require.NotContains(t, telegram.methods, "banChatMember")
}

func TestCommunityMemberListDefaultsToCurrentMembers(t *testing.T) {
	s, repo, _ := communityTestService(t)
	_, err := s.ListMembers(context.Background(), CommunityMemberFilter{Search: " @Lyoko6 "})
	require.NoError(t, err)
	require.Equal(t, "all", repo.listFilter.Status)
	require.Equal(t, "@Lyoko6", repo.listFilter.Search)
}

func TestCommunityLegacyActivityJSONBecomesReadable(t *testing.T) {
	for _, tc := range []struct {
		name, raw, wantType, wantText string
		userID                        int64
	}{
		{name: "已绑定用户入群", raw: `[{"id":5639813059,"username":"Lyoko6","last_name":"ca","first_name":"a"}]`, userID: 1, wantType: "joined", wantText: "此用户加入群组并绑定账户"},
		{name: "未绑定用户不虚构绑定", raw: `[{"id":5639813059,"first_name":"a"}]`, wantType: "joined", wantText: "此用户加入群组"},
		{name: "历史置顶消息对象", raw: `{"chat":{"id":-1004302762427,"type":"supergroup"},"text":"群公告","message_id":337}`, wantType: "pinned", wantText: "置顶：群公告"},
		{name: "完整置顶服务消息", raw: `{"pinned_message":{"message_id":337,"text":"最新公告"}}`, wantType: "pinned", wantText: "置顶：最新公告"},
		{name: "普通正文不误识别", raw: "普通文本", wantType: "other", wantText: "普通文本"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			activity := &CommunityActivity{UserID: tc.userID, EventType: "other", Text: tc.raw}
			NormalizeCommunityActivity(activity)
			require.Equal(t, tc.wantType, activity.EventType)
			require.Equal(t, tc.wantText, activity.Text)
		})
	}
}

func TestCommunityGroupActivitiesOnlyRecordConfiguredGroup(t *testing.T) {
	s, repo, telegram := communityTestService(t)
	c, shared, err := s.checkedConfiguration(context.Background())
	require.NoError(t, err)
	message := &communityTelegramMessage{MessageID: 100, Date: time.Now().Unix(), Chat: communityTelegramChat{ID: -100, Type: "supergroup"}, From: &communityTelegramUser{ID: 42}, NewChatMembers: []communityTelegramUser{{ID: 42, FirstName: "a", LastName: "ca", Username: "Lyoko6"}}}
	update := communityTelegramUpdate{UpdateID: 21, Message: message}
	raw, err := json.Marshal(update)
	require.NoError(t, err)
	require.NoError(t, s.HandleTelegramWebhook(context.Background(), shared.TelegramWebhookSecret, raw))
	require.Equal(t, 1, repo.queued)
	require.NoError(t, s.processWebhook(context.Background(), c, shared, CommunityWebhookEvent{BotID: c.BotID, Payload: raw}))
	require.Len(t, repo.activities, 1)
	require.Equal(t, "joined", repo.activities[0].EventType)
	require.Equal(t, "a ca", repo.activities[0].TelegramName)
	message.NewChatMembers = nil
	message.PinnedMessage = &communityTelegramMessage{Text: "<b>群公告</b>"}
	update.UpdateID++
	raw, err = json.Marshal(update)
	require.NoError(t, err)
	require.NoError(t, s.processWebhook(context.Background(), c, shared, CommunityWebhookEvent{BotID: c.BotID, Payload: raw}))
	require.Len(t, repo.activities, 2)
	require.Equal(t, "置顶：<b>群公告</b>", repo.activities[1].Text)
	message.Chat.ID = -200
	raw, err = json.Marshal(update)
	require.NoError(t, err)
	require.NoError(t, s.HandleTelegramWebhook(context.Background(), shared.TelegramWebhookSecret, raw))
	require.Equal(t, 1, repo.queued)
	require.NoError(t, s.processWebhook(context.Background(), c, shared, CommunityWebhookEvent{BotID: c.BotID, Payload: raw}))
	require.Len(t, repo.activities, 2)
	require.NotContains(t, telegram.methods, "sendMessage")
}
