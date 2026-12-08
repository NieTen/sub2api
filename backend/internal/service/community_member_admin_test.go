package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestCommunityAdminMemberUsesExactUserAndCurrentGroup(t *testing.T) {
	s, repo, _ := communityTestService(t)
	member, err := s.GetMember(context.Background(), 42)
	require.NoError(t, err)
	require.EqualValues(t, 42, member.UserID)
	require.EqualValues(t, 42, repo.adminUserID)
	require.EqualValues(t, -100, repo.listGroupID)
	require.EqualValues(t, 77, repo.listBotID)
	_, err = s.GetMember(context.Background(), 0)
	require.ErrorIs(t, err, ErrCommunityInvalid)
	require.ErrorIs(t, s.UnbindMember(context.Background(), -1), ErrCommunityInvalid)
}

func TestCommunityUnbindPreservesRestrictionAndDoesNotContactTelegram(t *testing.T) {
	s, repo, telegram := communityTestService(t)
	repo.blocked = true
	repo.member = &CommunityMembership{UserID: 1, TelegramUserID: 42, GroupChatID: -100, Status: "joined"}
	require.NoError(t, s.UnbindMember(context.Background(), 1))
	require.Nil(t, repo.member)
	require.True(t, repo.blocked)
	require.Empty(t, telegram.methods)
	broken := errors.New("解绑事务失败")
	repo.adminErr = broken
	require.ErrorIs(t, s.UnbindMember(context.Background(), 1), broken)
}

func TestCommunityAdminBlockRemovesMemberAndCanBeReversed(t *testing.T) {
	s, repo, telegram := communityTestService(t)
	joinedAt := time.Now().Add(-time.Hour)
	repo.member = &CommunityMembership{UserID: 1, TelegramUserID: 42, GroupChatID: -100, Status: "joined", JoinedAt: &joinedAt}
	telegram.present = true
	access, err := s.SetMemberBlock(context.Background(), 1, true)
	require.NoError(t, err)
	require.True(t, access.JoinBlocked)
	require.True(t, repo.blocked)
	require.Equal(t, "left", repo.member.Status)
	require.Equal(t, []string{"getChatMember", "banChatMember"}, telegram.methods)
	access, err = s.SetMemberBlock(context.Background(), 1, false)
	require.NoError(t, err)
	require.False(t, access.JoinBlocked)
	require.False(t, repo.blocked)
	require.Equal(t, []string{"getChatMember", "banChatMember", "unbanChatMember"}, telegram.methods)
}

func TestCommunityAdminBlockFailureKeepsRestrictionAndSupportsRetry(t *testing.T) {
	for _, failedMethod := range []string{"getChatMember", "banChatMember"} {
		t.Run(failedMethod, func(t *testing.T) {
			s, repo, telegram := communityTestService(t)
			joinedAt := time.Now().Add(-time.Hour)
			repo.member = &CommunityMembership{UserID: 1, TelegramUserID: 42, GroupChatID: -100, Status: "joined", JoinedAt: &joinedAt}
			telegram.present, telegram.failedMethod = true, failedMethod
			access, err := s.SetMemberBlock(context.Background(), 1, true)
			require.ErrorIs(t, err, ErrCommunityRemoveFailed)
			require.Nil(t, access)
			require.True(t, repo.blocked)
			telegram.failedMethod = ""
			access, err = s.SetMemberBlock(context.Background(), 1, true)
			require.NoError(t, err)
			require.True(t, access.JoinBlocked)
		})
	}
}

func TestCommunityAdminUnblockFailureDoesNotRestoreLocalAccess(t *testing.T) {
	s, repo, telegram := communityTestService(t)
	repo.member = &CommunityMembership{UserID: 1, TelegramUserID: 42, GroupChatID: -100, Status: "left"}
	repo.blocked, repo.telegramBanApplied, telegram.failedMethod = true, true, "unbanChatMember"
	access, err := s.SetMemberBlock(context.Background(), 1, false)
	require.ErrorIs(t, err, ErrCommunityUnblockFailed)
	require.Nil(t, access)
	require.True(t, repo.blocked)
}

func TestCommunityAdminBlockPreservesExistingTelegramBan(t *testing.T) {
	for _, status := range []string{"left", "kicked"} {
		t.Run(status, func(t *testing.T) {
			s, repo, telegram := communityTestService(t)
			joinedAt := time.Now().Add(-time.Hour)
			repo.member = &CommunityMembership{UserID: 1, TelegramUserID: 42, GroupChatID: -100, Status: "joined", JoinedAt: &joinedAt}
			telegram.memberStatus = status
			access, err := s.SetMemberBlock(context.Background(), 1, true)
			require.NoError(t, err)
			require.True(t, access.JoinBlocked)
			require.Equal(t, "left", repo.member.Status)
			require.Equal(t, []string{"getChatMember"}, telegram.methods)
		})
	}
}

func TestCommunityAdminBlockProtectsAdministratorAndHandlesUnboundUser(t *testing.T) {
	s, repo, telegram := communityTestService(t)
	repo.member = &CommunityMembership{UserID: 1, TelegramUserID: 42, GroupChatID: -100, Status: "joined"}
	telegram.memberStatus = "administrator"
	_, err := s.SetMemberBlock(context.Background(), 1, true)
	require.ErrorIs(t, err, ErrCommunityRemoveFailed)
	require.True(t, repo.blocked)
	require.NotContains(t, telegram.methods, "banChatMember")
	repo.member, telegram.methods = nil, nil
	_, err = s.SetMemberBlock(context.Background(), 1, false)
	require.NoError(t, err)
	require.False(t, repo.blocked)
	require.Empty(t, telegram.methods)
}

func TestCommunityUnboundExistingMemberRoleChangeDoesNotKick(t *testing.T) {
	s, repo, telegram := communityTestService(t)
	repo.member = &CommunityMembership{UserID: 1, TelegramUserID: 42, GroupChatID: -100, Status: "joined"}
	require.NoError(t, s.UnbindMember(context.Background(), 1))
	c, shared, err := s.checkedConfiguration(context.Background())
	require.NoError(t, err)
	telegram.methods = nil
	update := &communityTelegramMemberUpdate{Chat: communityTelegramChat{ID: -100}, Date: time.Now().Unix(), OldChatMember: communityTelegramMember{Status: "member"}, NewChatMember: communityTelegramMember{User: communityTelegramUser{ID: 42}, Status: "member"}}
	require.NoError(t, s.processMemberUpdate(context.Background(), c, shared, 20, update))
	require.Empty(t, telegram.methods)
	require.Nil(t, repo.member)
}
