import { flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import CommunityMemberDialog from '../CommunityMemberDialog.vue'
import { communityAPI, type CommunityTelegramUser } from '@/api/community'
import { getById } from '@/api/admin/users'
import type { AdminUser } from '@/types'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key, locale: { value: 'zh' } }) }))
vi.mock('@/api/client', () => ({ apiClient: {} }))
vi.mock('@/api/community', () => ({ communityAPI: { telegramUser: vi.fn(), unbindMember: vi.fn(), blockMember: vi.fn() } }))
vi.mock('@/api/admin/users', () => ({ getById: vi.fn() }))
vi.mock('@/api/support', () => ({ supportError: (error: Error, fallback: string) => error.message || fallback }))
vi.mock('@/components/common/BaseDialog.vue', () => ({ default: { props: ['show'], template: '<section v-if="show"><slot /><slot name="footer" /></section>' } }))
vi.mock('@/components/admin/user/UserRechargeHistory.vue', () => ({ default: { props: ['user'], template: '<div data-test="compact-history">{{ user.id }}</div>' } }))
vi.mock('../CommunityAvatar.vue', () => ({ default: { emits: ['select'], template: '<button data-test="avatar" @click="$emit(\'select\')">头像</button>' } }))

const identity: CommunityTelegramUser = {
  telegram_user_id: 5939067819,
  telegram_name: '测试用户',
  telegram_username: 'tester',
  banned: false,
  member: {
    user_id: 7,
    email: 'member@example.com',
    username: '网站用户',
    user_status: 'active',
    telegram_user_id: 5939067819,
    telegram_name: '测试用户',
    telegram_username: 'tester',
    status: 'joined',
    join_blocked: false
  }
}

async function render(selectedIdentity: CommunityTelegramUser = identity) {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', component: { template: '<div />' } },
      { path: '/admin/usage', component: { template: '<div />' } }
    ]
  })
  await router.push('/')
  const wrapper = mount(CommunityMemberDialog, { props: { identity: selectedIdentity }, global: { plugins: [router] } })
  await flushPromises()
  return { wrapper, router }
}

describe('群消息中的社群用户详情', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.mocked(communityAPI.telegramUser).mockResolvedValue(identity)
    vi.mocked(communityAPI.unbindMember).mockResolvedValue({ user_id: 7 })
    vi.mocked(communityAPI.blockMember).mockImplementation(async (userID, joinBlocked) => ({ user_id: userID, join_blocked: joinBlocked }))
    vi.mocked(getById).mockImplementation(async (userID) => ({ id: userID, email: 'member@example.com', balance: 10 } as AdminUser))
  })

  it('首屏展示管理入口、携带用户 ID 的使用记录链接和简化充值记录', async () => {
    const { wrapper, router } = await render()
    expect(communityAPI.telegramUser).toHaveBeenCalledWith(5939067819)
    expect(wrapper.text()).toContain('member@example.com')
    expect(wrapper.get('[data-test="manage-user"]').exists()).toBe(true)
    expect(wrapper.find('[data-test="unbind-user"]').exists()).toBe(false)
    expect(wrapper.find('[data-test="block-user"]').exists()).toBe(false)
    const usage = wrapper.get('[data-test="view-user-usage"]')
    expect(usage.attributes('href')).toBe('/admin/usage?user_id=7')
    expect(wrapper.get('[data-test="compact-history"]').text()).toBe('7')
    await usage.trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.user_id).toBe('7')
    expect(wrapper.emitted('close')).toHaveLength(1)
    wrapper.unmount()
  })

  it('管理子页确认解绑并保留后端原有工单解绑接口之外的直接解绑入口', async () => {
    const { wrapper } = await render()
    await wrapper.get('[data-test="manage-user"]').trigger('click')
    await wrapper.get('[data-test="unbind-user"]').trigger('click')
    expect(communityAPI.unbindMember).not.toHaveBeenCalled()
    await wrapper.get('[data-test="confirm-member-action"]').trigger('click')
    await flushPromises()
    expect(communityAPI.unbindMember).toHaveBeenCalledWith(7)
    expect(communityAPI.blockMember).not.toHaveBeenCalled()
    expect(wrapper.emitted('changed')).toHaveLength(1)
    expect(wrapper.text()).toContain('community.members.unbindSuccess')
    expect(wrapper.find('[data-test="view-user-usage"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('拉黑失败后读取禁入状态并允许重试踢出群组', async () => {
    const blockedIdentity = {
      ...identity,
      banned: true,
      member: { ...identity.member!, status: 'banned' as const, join_blocked: true }
    }
    vi.mocked(communityAPI.telegramUser).mockResolvedValueOnce(identity).mockResolvedValueOnce(blockedIdentity)
    vi.mocked(communityAPI.blockMember).mockRejectedValueOnce(new Error('移出群组失败'))
    const { wrapper } = await render()
    await wrapper.get('[data-test="manage-user"]').trigger('click')
    await wrapper.get('[data-test="block-user"]').trigger('click')
    await wrapper.get('[data-test="confirm-member-action"]').trigger('click')
    await flushPromises()
    expect(communityAPI.blockMember).toHaveBeenCalledWith(7, true)
    expect(wrapper.get('[role="alert"]').text()).toBe('移出群组失败')
    expect(wrapper.find('[data-test="retry-remove-user"]').exists()).toBe(true)
    await wrapper.get('[data-test="retry-remove-user"]').trigger('click')
    await wrapper.get('[data-test="confirm-member-action"]').trigger('click')
    await flushPromises()
    expect(communityAPI.blockMember).toHaveBeenCalledTimes(2)
    expect(wrapper.text()).toContain('community.members.blockSuccess')
    wrapper.unmount()
  })

  it('匿名群身份只展示身份来源，不提供用户管理入口', async () => {
    const anonymous = { ...identity, telegram_user_id: 0, member: null, sender_kind: 'chat' }
    const { wrapper } = await render(anonymous)
    expect(communityAPI.telegramUser).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('community.chat.anonymousHint')
    expect(wrapper.find('[data-test="manage-user"]').exists()).toBe(false)
    expect(wrapper.find('[data-test="view-user-usage"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('详情加载失败后仍能重试并关闭弹窗', async () => {
    vi.mocked(communityAPI.telegramUser).mockRejectedValueOnce(new Error('暂时不可用'))
    const { wrapper } = await render()
    expect(wrapper.get('[role="alert"]').text()).toBe('暂时不可用')
    await wrapper.get('[data-test="refresh-member-detail"]').trigger('click')
    await flushPromises()
    expect(communityAPI.telegramUser).toHaveBeenCalledTimes(2)
    expect(wrapper.text()).toContain('member@example.com')
    await wrapper.get('[data-test="close-member-detail"]').trigger('click')
    expect(wrapper.emitted('close')).toHaveLength(1)
    wrapper.unmount()
  })
})
