package service

import (
	"context"
	"log/slog"
	"time"
)

const (
	supportTicketInactivityPeriod    = 7 * 24 * time.Hour
	supportTicketAutoCloseInterval   = time.Minute
	supportTicketAutoCloseBatchSize  = 100
	supportTicketAutoCloseMaxBatches = 10
)

// CloseInactive 只按最近一次双方消息计时；手工重开但没有新回复的旧工单仍可再次自动关闭。
func (s *SupportTicketService) CloseInactive(ctx context.Context, now time.Time) (int64, error) {
	cutoff := now.Add(-supportTicketInactivityPeriod)
	var total int64
	for batch := 0; batch < supportTicketAutoCloseMaxBatches; batch++ {
		if err := ctx.Err(); err != nil {
			return total, err
		}
		closed, err := s.repo.CloseInactiveTickets(ctx, cutoff, supportTicketAutoCloseBatchSize)
		if err != nil {
			return total, err
		}
		total += closed
		if closed < supportTicketAutoCloseBatchSize {
			break
		}
	}
	return total, nil
}

// runTicketAutoClose 独立于通知发送循环，关闭通知或外部发送阻塞均不会暂停工单清理。
func (s *SupportDeliveryService) runTicketAutoClose(ctx context.Context) {
	if s.tickets == nil {
		return
	}
	s.closeInactiveTickets(ctx)
	ticker := time.NewTicker(supportTicketAutoCloseInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.closeInactiveTickets(ctx)
		}
	}
}

func (s *SupportDeliveryService) closeInactiveTickets(ctx context.Context) {
	batchCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if _, err := s.tickets.CloseInactive(batchCtx, time.Now()); err != nil && ctx.Err() == nil {
		slog.Warn("无回复工单自动关闭失败", "error", err)
	}
}
