import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'
import CommunityMemberDialog from '../CommunityMemberDialog.vue'
import { communityAPI, type CommunityMember } from '@/api/community'
import { getById } from '@/api/admin/users'
import type { AdminUser } from '@/types'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/api/community', () => ({ communityAPI: { member: vi.fn(), unbindMember: vi.fn(), blockMember: vi.fn() } }))
vi.mock('@/api/admin/users', () => ({ getById: vi.fn() }))
vi.mock('@/api/support', () => ({ supportError: (error: Error, fallback: string) => error.message || fallback }))
vi.mock('@/components/common/BaseDialog.vue', () => ({ default: {
  props: ['show'], template: '<section v-if="show"><slot /></section>'
} }))
vi.mock('@/components/admin/user/UserRechargeHistory.vue', () => ({ default: {
  props: ['user'], template: '<div data-test="compact-history">{{ user.id }}</div>'
} }))

const account = (id = 9) => ({ id, email: `user${id}@example.com`, balance: 148.8 } as AdminUser)
const membership = (id = 9): CommunityMember => ({
  user_id: id, email: `user${id}@example.com`, username: '', user_status: 'active',
  telegram_user_id: 123, telegram_name: '群成员', telegram_username: 'member', status: 'joined', join_blocked: false
})

async function render(initialPage: 'overview' | 'management' = 'overview') {
  const router = createRouter({ history: createMemoryHistory(), routes: [
    { path: '/', component: { template: '<div />' } },
    { path: '/admin/usage', component: { template: '<div />' } }
  ] })
  await router.push('/')
  const wrapper = mount(CommunityMemberDialog, { props: { userId: 9, initialPage }, global: { plugins: [router] } })
  await flushPromises()
  return { wrapper, router }
}

describe('社群用户详情', () => {
  beforeEach(() => {
    vi.resetAllMocks()
    vi.mocked(getById).mockImplementation(async id => account(id))
    vi.mocked(communityAPI.member).mockImplementation(async id => membership(id))
    vi.mocked(communityAPI.blockMember).mockImplementation(async (id, blocked) => ({ user_id: id, join_blocked: blocked }))
    vi.mocked(communityAPI.unbindMember).mockResolvedValue({ user_id: 9 })
  })

  it('首屏只显示管理入口，使用记录跳转携带用户 ID，下面展示简化记录', async () => {
    const { wrapper, router } = await render()
    expect(wrapper.get('[data-test="manage-user"]').exists()).toBe(true)
    expect(wrapper.find('[data-test="unbind-user"]').exists()).toBe(false)
    expect(wrapper.find('[data-test="block-user"]').exists()).toBe(false)
    const usage = wrapper.get('[data-test="view-user-usage"]')
    expect(usage.attributes('href')).toBe('/admin/usage?user_id=9')
    expect(wrapper.get('[data-test="compact-history"]').text()).toBe('9')
    await usage.trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.user_id).toBe('9')
    expect(wrapper.emitted('close')).toHaveLength(1)
    wrapper.unmount()
  })

  it('进入管理子页后确认解绑，保留拉黑状态并可返回首屏', async () => {
    vi.mocked(communityAPI.member).mockResolvedValue({ ...membership(), join_blocked: true })
    const { wrapper } = await render()
    await wrapper.get('[data-test="manage-user"]').trigger('click')
    expect(wrapper.find('[data-test="compact-history"]').exists()).toBe(false)
    await wrapper.get('[data-test="unbind-user"]').trigger('click')
    expect(communityAPI.unbindMember).not.toHaveBeenCalled()
    vi.mocked(communityAPI.member).mockResolvedValue({ ...membership(), telegram_user_id: undefined, join_blocked: true, status: 'not_joined' })
    await wrapper.get('[data-test="confirm-member-action"]').trigger('click')
    await flushPromises()
    expect(communityAPI.unbindMember).toHaveBeenCalledWith(9)
    expect(wrapper.get('[data-test="unbind-user"]').attributes('disabled')).toBeDefined()
    expect(wrapper.find('[data-test="unblock-user"]').exists()).toBe(true)
    expect(wrapper.emitted('updated')).toHaveLength(1)
    await wrapper.get('[data-test="back-to-user"]').trigger('click')
    expect(wrapper.find('[data-test="compact-history"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('拉黑必须确认，失败后刷新真实禁入状态并可重试移出', async () => {
    const { wrapper } = await render('management')
    await wrapper.get('[data-test="block-user"]').trigger('click')
    expect(communityAPI.blockMember).not.toHaveBeenCalled()
    vi.mocked(communityAPI.blockMember).mockRejectedValueOnce(new Error('禁入已保存，移出失败'))
    vi.mocked(communityAPI.member).mockResolvedValue({ ...membership(), join_blocked: true })
    await wrapper.get('[data-test="confirm-member-action"]').trigger('click')
    await flushPromises()
    expect(communityAPI.blockMember).toHaveBeenCalledWith(9, true)
    expect(wrapper.get('[role="alert"]').text()).toContain('移出失败')
    expect(wrapper.find('[data-test="retry-remove-user"]').exists()).toBe(true)
    expect(wrapper.find('[data-test="action-confirmation"]').exists()).toBe(true)
    await wrapper.get('[data-test="confirm-member-action"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[role="alert"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('community.members.blockSuccess')
    wrapper.unmount()
  })

  it('解除拉黑传递 false，未绑定用户仍可管理黑名单', async () => {
    vi.mocked(communityAPI.member).mockResolvedValue({ ...membership(), telegram_user_id: undefined, join_blocked: true })
    const { wrapper } = await render('management')
    expect(wrapper.get('[data-test="unbind-user"]').attributes('disabled')).toBeDefined()
    await wrapper.get('[data-test="unblock-user"]').trigger('click')
    vi.mocked(communityAPI.member).mockResolvedValue({ ...membership(), telegram_user_id: undefined, join_blocked: false })
    await wrapper.get('[data-test="confirm-member-action"]').trigger('click')
    await flushPromises()
    expect(communityAPI.blockMember).toHaveBeenCalledWith(9, false)
    expect(wrapper.find('[data-test="block-user"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('拉黑待入群用户后回读服务端已清除的绑定', async () => {
    vi.mocked(communityAPI.member).mockResolvedValue({ ...membership(), status: 'pending' })
    const { wrapper } = await render('management')
    await wrapper.get('[data-test="block-user"]').trigger('click')
    vi.mocked(communityAPI.member).mockResolvedValue({ ...membership(), telegram_user_id: undefined, join_blocked: true, status: 'not_joined' })
    await wrapper.get('[data-test="confirm-member-action"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-test="unbind-user"]').attributes('disabled')).toBeDefined()
    expect(wrapper.find('[data-test="retry-remove-user"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('community.members.notBound')
    wrapper.unmount()
  })

  it('操作后读取失败仍显示操作成功，并提示刷新状态', async () => {
    const { wrapper } = await render('management')
    await wrapper.get('[data-test="block-user"]').trigger('click')
    vi.mocked(communityAPI.member).mockRejectedValue(new Error('加载失败'))
    await wrapper.get('[data-test="confirm-member-action"]').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('community.members.blockSuccess')
    expect(wrapper.get('[role="alert"]').text()).toBe('community.members.refreshAfterActionFailed')
    expect(wrapper.find('[data-test="action-confirmation"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('快速切换用户时忽略旧详情响应', async () => {
    let resolveOld!: (user: AdminUser) => void
    vi.mocked(getById).mockImplementationOnce(() => new Promise(resolve => { resolveOld = resolve }))
    const { wrapper } = await render()
    await wrapper.setProps({ userId: 12 })
    await flushPromises()
    resolveOld(account(9))
    await flushPromises()
    expect(wrapper.text()).toContain('user12@example.com')
    expect(wrapper.text()).not.toContain('user9@example.com')
    expect(wrapper.get('[data-test="view-user-usage"]').attributes('href')).toBe('/admin/usage?user_id=12')
    wrapper.unmount()
  })
})
