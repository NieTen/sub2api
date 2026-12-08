-- 修复误发布的 236 迁移：它与 253 内容相同，若已在 254 之后执行，会把批次状态约束改回不含 paused 的版本。
-- 这里重新声明完整约束，可重复执行；已有数据均满足该约束。
ALTER TABLE bulk_email_batches
    DROP CONSTRAINT IF EXISTS bulk_email_batches_status_check,
    ADD CONSTRAINT bulk_email_batches_status_check
        CHECK (status IN ('draft','queued','sending','paused','completed','partial_failed','failed','needs_review'));
