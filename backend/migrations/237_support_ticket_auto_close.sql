-- 后台按最后一条用户或管理员消息扫描未关闭工单，避免扫描全部历史工单。
-- 工单消息与 last_message_at 已在同一事务内写入，此索引不依赖浏览或状态更新时间。
CREATE INDEX IF NOT EXISTS idx_support_tickets_inactive_open
    ON support_tickets(last_message_at,id)
    WHERE status <> 'closed';
