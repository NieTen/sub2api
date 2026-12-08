-- 保留既有纯文本邮件的显示方式，新增批次可保存经过清理的富文本。
-- 正文格式不参与检索，无需额外索引。
ALTER TABLE bulk_email_batches
    ADD COLUMN IF NOT EXISTS body_format VARCHAR(10) NOT NULL DEFAULT 'plain'
    CHECK (body_format IN ('plain', 'html'));
