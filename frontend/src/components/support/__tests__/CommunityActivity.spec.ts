import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import CommunityActivity from '../CommunityActivity.vue'
import { communityAPI } from '@/api/community'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key, locale: { value: 'zh' } }) }))
vi.mock('@/api/community', () => ({ communityAPI: { events: vi.fn() } }))
vi.mock('@/api/support', () => ({ supportError: (_cause: unknown, fallback: string) => fallback }))
vi.mock('@/components/common/Pagination.vue', () => ({ default: {
  props: ['page'], emits: ['update:page'], template: '<button data-test="next" @click="$emit(\'update:page\', page + 1)">下一页</button>'
} }))

describe('群组动态', () => {
  beforeEach(() => vi.clearAllMocks())

  it('展示入群与置顶文案，消息内容仅作为文本并支持分页', async () => {
    vi.mocked(communityAPI.events).mockResolvedValue({
      items: [
        { id: 2, telegram_user_id: 12, telegram_name: 'a ca', telegram_username: 'Lyoko6', event_type: 'joined', text: '此用户加入群组并绑定账户', created_at: '2026-09-29T09:22:44Z' },
        { id: 1, telegram_user_id: 13, telegram_name: 'Kevina', telegram_username: 'Kevin_gbc', event_type: 'pinned', text: '置顶：<img src=x onerror=alert(1)>', created_at: '2026-09-29T08:22:44Z' }
      ], total: 25, page: 1, page_size: 20
    })
    const wrapper = mount(CommunityActivity)
    await flushPromises()
    expect(wrapper.text()).toContain('此用户加入群组并绑定账户')
    expect(wrapper.text()).toContain('community.activity.pinned')
    expect(wrapper.text()).toContain('@Lyoko6')
    expect(wrapper.find('img').exists()).toBe(false)
    await wrapper.get('[data-test="next"]').trigger('click')
    await flushPromises()
    expect(communityAPI.events).toHaveBeenLastCalledWith(2)
    wrapper.unmount()
  })

  it('接口失败显示可重试的错误而非空记录', async () => {
    vi.mocked(communityAPI.events).mockRejectedValue(new Error('network'))
    const wrapper = mount(CommunityActivity)
    await flushPromises()
    expect(wrapper.get('[role="alert"]').text()).toContain('community.activity.loadFailed')
    vi.mocked(communityAPI.events).mockResolvedValue({ items: [], total: 0, page: 1, page_size: 20 })
    await wrapper.get('button').trigger('click')
    await flushPromises()
    expect(wrapper.find('[role="alert"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('community.activity.empty')
    wrapper.unmount()
  })

  it('仅关联网站账户的消息作者可点击，并传递网站用户编号而非 Telegram 编号', async () => {
    vi.mocked(communityAPI.events).mockResolvedValue({
      items: [
        { id: 3, user_id: 28, telegram_user_id: 123456, telegram_name: '已关联用户', telegram_username: '', event_type: 'text', text: '你好', created_at: '2026-09-29T09:22:44Z' },
        { id: 2, telegram_user_id: 987654, telegram_name: '未关联用户', telegram_username: '', event_type: 'text', text: '你好', created_at: '2026-09-29T08:22:44Z' },
        { id: 1, user_id: 0, telegram_user_id: 567890, telegram_name: '未知用户', telegram_username: '', event_type: 'text', text: '你好', created_at: '2026-09-29T07:22:44Z' }
      ], total: 3, page: 1, page_size: 20
    })
    const wrapper = mount(CommunityActivity)
    await flushPromises()
    const authors = wrapper.findAll('[data-test^="activity-member-"]')
    expect(authors).toHaveLength(1)
    expect(authors[0].text()).toBe('已关联用户')
    expect(wrapper.find('[data-test="activity-member-2"]').exists()).toBe(false)
    expect(wrapper.find('[data-test="activity-member-1"]').exists()).toBe(false)
    await authors[0].trigger('click')
    expect(wrapper.emitted('memberClick')).toEqual([[28]])
    expect(wrapper.text()).toContain('未关联用户')
    expect(wrapper.text()).toContain('未知用户')
    wrapper.unmount()
  })
})
