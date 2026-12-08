package repository

import (
	"context"
	"time"
)

// CloseInactiveTickets 与回复事务锁定同一工单行，跳过正在回复的工单并在更新时重新核对过期条件。
func (r *supportTicketRepository) CloseInactiveTickets(ctx context.Context, cutoff time.Time, limit int) (int64, error) {
	if limit < 1 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}
	const query = `WITH inactive AS (
		SELECT id FROM support_tickets
		WHERE status <> 'closed' AND last_message_at < $1
		ORDER BY last_message_at,id LIMIT $2 FOR UPDATE SKIP LOCKED
	)
	UPDATE support_tickets t SET status='closed',updated_at=NOW()
	FROM inactive i WHERE t.id=i.id AND t.status <> 'closed' AND t.last_message_at < $1`
	result, err := r.db.ExecContext(ctx, query, cutoff, limit)
	if err != nil {
		return 0, err
	}
	// 自动关闭不写入消息或通知队列，保留实际的最后回复时间。
	return result.RowsAffected()
}
