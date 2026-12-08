import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import UserRechargeHistory from '../UserRechargeHistory.vue'
import { getUserBalanceHistory, type BalanceHistoryItem, type BalanceHistoryResponse } from '@/api/admin/users'
import type { AdminUser } from '@/types'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/api/admin/users', () => ({ getUserBalanceHistory: vi.fn() }))
vi.mock('@/utils/format', () => ({ formatDateTime: (value: string) => value }))

const user = (id: number) => ({ id, email: `${id}@example.com` }) as AdminUser
const item = (id: number, type = 'balance', value = 100): BalanceHistoryItem => ({
  id, type, value, code: 'PAY-123456', status: 'used', used_by: 1,
  used_at: '2026-11-28T10:00:00Z', created_at: '2026-11-28T10:00:00Z',
  group_id: null, validity_days: 0, notes: ''
})
const page = (items: BalanceHistoryItem[], total = items.length, totalRecharged = 100): BalanceHistoryResponse => ({
  items, total, page: 1, page_size: 5, pages: Math.ceil(total / 5), total_recharged: totalRecharged
})

describe('简化充值记录', () => {
  beforeEach(() => vi.clearAllMocks())

  it('按服务端分页保留不同类型变动，金额与并发数分别显示', async () => {
    vi.mocked(getUserBalanceHistory).mockResolvedValueOnce(page([
      item(1), item(2, 'admin_balance', -20), item(3, 'admin_concurrency', 2)
    ], 6, 300)).mockResolvedValueOnce(page([item(6, 'affiliate_balance', 10)], 6, 300))
    const wrapper = mount(UserRechargeHistory, { props: { user: user(1) } })
    await flushPromises()
    expect(getUserBalanceHistory).toHaveBeenCalledWith(1, 1, 5)
    expect(wrapper.findAll('[data-test="history-row"]')).toHaveLength(3)
    expect(wrapper.text()).toContain('+$100.00')
    expect(wrapper.text()).toContain('-$20.00')
    expect(wrapper.findAll('[data-test="history-row"]')[2]!.text()).toContain('+2')
    expect(wrapper.text()).toContain('$300.00')
    expect(wrapper.text()).not.toContain('PAY-123456')
    expect(wrapper.get('[data-test="previous-history"]').attributes('disabled')).toBeDefined()
    await wrapper.get('[data-test="next-history"]').trigger('click')
    await flushPromises()
    expect(getUserBalanceHistory).toHaveBeenLastCalledWith(1, 2, 5)
    expect(wrapper.text()).toContain('redeem.balanceAddedAffiliate')
    expect(wrapper.text()).toContain('2 / 2')
    expect(wrapper.get('[data-test="next-history"]').attributes('disabled')).toBeDefined()
    wrapper.unmount()
  })

  it('分页加载失败显示错误并重试相同页，不把失败显示为空记录', async () => {
    vi.mocked(getUserBalanceHistory).mockResolvedValueOnce(page([item(1)], 6))
      .mockRejectedValueOnce(new Error('network'))
      .mockResolvedValueOnce(page([item(6)], 6))
    const wrapper = mount(UserRechargeHistory, { props: { user: user(1) } })
    await flushPromises()
    await wrapper.get('[data-test="next-history"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[role="alert"]').text()).toContain('community.members.rechargeFailed')
    expect(wrapper.text()).not.toContain('admin.users.noBalanceHistory')
    await wrapper.get('[data-test="retry-history"]').trigger('click')
    await flushPromises()
    expect(getUserBalanceHistory).toHaveBeenLastCalledWith(1, 2, 5)
    expect(wrapper.find('[role="alert"]').exists()).toBe(false)
    expect(wrapper.findAll('[data-test="history-row"]')).toHaveLength(1)
    wrapper.unmount()
  })

  it('切换用户重置分页和统计，迟到的旧用户响应不能污染当前用户', async () => {
    let resolveOld!: (value: BalanceHistoryResponse) => void
    vi.mocked(getUserBalanceHistory)
      .mockImplementationOnce(() => new Promise(resolve => { resolveOld = resolve }))
      .mockResolvedValueOnce(page([item(2, 'admin_balance', 20)], 1, 20))
    const wrapper = mount(UserRechargeHistory, { props: { user: user(1) } })
    await wrapper.setProps({ user: user(2) })
    await flushPromises()
    expect(getUserBalanceHistory).toHaveBeenLastCalledWith(2, 1, 5)
    expect(wrapper.text()).toContain('+$20.00')
    resolveOld(page([item(1, 'balance', 900)], 20, 900))
    await flushPromises()
    expect(wrapper.text()).not.toContain('900.00')
    expect(wrapper.text()).toContain('+$20.00')
    expect(wrapper.find('[data-test="next-history"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('没有记录时显示空态和零累计充值', async () => {
    vi.mocked(getUserBalanceHistory).mockResolvedValue(page([], 0, 0))
    const wrapper = mount(UserRechargeHistory, { props: { user: user(1) } })
    await flushPromises()
    expect(wrapper.text()).toContain('admin.users.noBalanceHistory')
    expect(wrapper.text()).toContain('$0.00')
    expect(wrapper.find('[data-test="next-history"]').exists()).toBe(false)
    wrapper.unmount()
  })
})
