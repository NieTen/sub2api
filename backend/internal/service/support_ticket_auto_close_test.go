package service

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
)

type supportTicketAutoCloseTestRepository struct {
	SupportTicketRepository
	close func(context.Context, time.Time, int) (int64, error)
}

func (r *supportTicketAutoCloseTestRepository) CloseInactiveTickets(ctx context.Context, cutoff time.Time, limit int) (int64, error) {
	return r.close(ctx, cutoff, limit)
}

func (r *supportTicketAutoCloseTestRepository) ClaimNotifications(context.Context, int, time.Duration) ([]SupportTicketNotification, error) {
	return nil, nil
}

func TestSupportTicketAutoCloseUsesSevenFullDaysAndBoundedBatches(t *testing.T) {
	now := time.Date(2026, time.November, 29, 15, 30, 0, 0, time.FixedZone("上海", 8*60*60))
	for _, tc := range []struct {
		name      string
		counts    []int64
		wantTotal int64
		wantCalls int
	}{
		{name: "没有过期工单", counts: []int64{0}, wantCalls: 1},
		{name: "继续处理满批直到不足一批", counts: []int64{100, 100, 12}, wantTotal: 212, wantCalls: 3},
		{name: "积压很多时每轮限十批", counts: []int64{100}, wantTotal: 1000, wantCalls: 10},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			repo := &supportTicketAutoCloseTestRepository{close: func(_ context.Context, cutoff time.Time, limit int) (int64, error) {
				require.Equal(t, 168*time.Hour, now.Sub(cutoff))
				require.Equal(t, 100, limit)
				count := tc.counts[min(calls, len(tc.counts)-1)]
				calls++
				return count, nil
			}}
			total, err := NewSupportTicketService(repo).CloseInactive(context.Background(), now)
			require.NoError(t, err)
			require.Equal(t, tc.wantTotal, total)
			require.Equal(t, tc.wantCalls, calls)
		})
	}
}

func TestSupportTicketAutoCloseStopsOnErrorAndCancellation(t *testing.T) {
	broken := errors.New("数据库暂时不可用")
	calls := 0
	repo := &supportTicketAutoCloseTestRepository{close: func(_ context.Context, _ time.Time, _ int) (int64, error) {
		calls++
		if calls == 1 {
			return 100, nil
		}
		return 0, broken
	}}
	total, err := NewSupportTicketService(repo).CloseInactive(context.Background(), time.Now())
	require.ErrorIs(t, err, broken)
	require.EqualValues(t, 100, total)
	require.Equal(t, 2, calls)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	total, err = NewSupportTicketService(repo).CloseInactive(ctx, time.Now())
	require.ErrorIs(t, err, context.Canceled)
	require.Zero(t, total)
	require.Equal(t, 2, calls)
}

func TestSupportTicketAutoCloseWorkerRunsWithoutNotificationsAndStopsWithLifecycle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		calls := 0
		repo := &supportTicketAutoCloseTestRepository{close: func(ctx context.Context, _ time.Time, _ int) (int64, error) {
			deadline, ok := ctx.Deadline()
			require.True(t, ok)
			require.Equal(t, 30*time.Second, time.Until(deadline))
			calls++
			return 0, nil
		}}
		// 未配置通知、没有页面访问，后台生命周期仍然立即开始扫描。
		worker := NewSupportDeliveryService(newNotificationEmailMemorySettingRepo(), nil, repo, NewSupportTicketService(repo))
		worker.Start()
		worker.Start()
		synctest.Wait()
		require.Equal(t, 1, calls)
		time.Sleep(time.Minute)
		synctest.Wait()
		require.Equal(t, 2, calls)
		worker.Stop()
		time.Sleep(2 * time.Minute)
		synctest.Wait()
		require.Equal(t, 2, calls)
	})
}

func TestSupportTicketAutoCloseWorkerCancelsInflightDatabaseWork(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		started := false
		repo := &supportTicketAutoCloseTestRepository{close: func(ctx context.Context, _ time.Time, _ int) (int64, error) {
			started = true
			<-ctx.Done()
			return 0, ctx.Err()
		}}
		worker := NewSupportDeliveryService(newNotificationEmailMemorySettingRepo(), nil, repo, NewSupportTicketService(repo))
		worker.Start()
		synctest.Wait()
		require.True(t, started)
		worker.Stop()
		synctest.Wait()
	})
}
