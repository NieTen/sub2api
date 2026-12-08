-- 禁入独立于充值与网站账户状态；设置后撤销入群凭证并移出群组，解封后可重新申请。
CREATE TABLE IF NOT EXISTS community_join_restrictions (
    user_id BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    telegram_ban_applied BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 当前成员按最近一次入群时间排序，用户主键提供稳定的分页顺序。
CREATE INDEX IF NOT EXISTS idx_community_membership_joined_time
    ON community_memberships(group_chat_id,status,joined_at DESC,user_id DESC);

-- 保存可读的群活动，不保留邀请链接、身份确认令牌等敏感回调原文。
CREATE TABLE IF NOT EXISTS community_activities (
    id BIGSERIAL PRIMARY KEY,
    bot_id BIGINT NOT NULL,
    update_id BIGINT NOT NULL,
    group_chat_id BIGINT NOT NULL,
    telegram_user_id BIGINT NOT NULL,
    telegram_username VARCHAR(256) NOT NULL DEFAULT '',
    telegram_name VARCHAR(512) NOT NULL DEFAULT '',
    event_type VARCHAR(24) NOT NULL,
    text TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    UNIQUE(bot_id,update_id,event_type,telegram_user_id)
);
CREATE INDEX IF NOT EXISTS idx_community_activity_group_time
    ON community_activities(group_chat_id,bot_id,created_at DESC,id DESC);
CREATE INDEX IF NOT EXISTS idx_community_activity_member_time
    ON community_activities(group_chat_id,bot_id,telegram_user_id,created_at DESC,id DESC);
