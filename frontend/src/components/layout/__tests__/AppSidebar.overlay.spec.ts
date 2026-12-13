import { beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, RouterLinkStub } from '@vue/test-utils'

import AppSidebar from '../AppSidebar.vue'

const { appStore, authStore, adminSettingsStore, onboardingStore, batchImageAccess, route, routerPush } = vi.hoisted(
  () => {
    const routerPush = vi.fn()
    return {
      appStore: {
        backendModeEnabled: false,
        cachedPublicSettings: {
          available_channels_enabled: true,
          affiliate_enabled: true,
          model_plaza_enabled: true,
          subscription_enabled: true,
          payment_enabled: true,
          risk_control_enabled: false,
          custom_menu_items: [
            {
              id: 'toolbox',
              label: '自定义入口',
              icon_svg: '<svg />',
              url: 'https://example.com/toolbox',
              visibility: 'user',
              sort_order: 1,
            },
          ],
        },
        publicSettingsLoaded: true,
        sidebarCollapsed: false,
        sidebarScrollTop: 0,
        siteLogo: '',
        siteName: 'Sub2API',
        siteVersion: '1.0.0',
        mobileOpen: false,
        fetchPublicSettings: vi.fn(),
        toggleSidebar: vi.fn(),
        setMobileOpen: vi.fn(),
      },
      authStore: {
        isAdmin: false,
        isSimpleMode: false,
        user: { role: 'user' },
      },
      adminSettingsStore: {
        customMenuItems: [],
        opsMonitoringEnabled: true,
        paymentEnabled: true,
        fetch: vi.fn(),
      },
      onboardingStore: {
        isCurrentStep: vi.fn(() => false),
        nextStep: vi.fn(),
        setReplayCallback: vi.fn(),
        getDriverInstance: vi.fn((): object | null => null),
      },
      batchImageAccess: {
        canUseBatchImage: {
          value: false,
        },
        refreshBatchImageAccess: vi.fn(),
      },
      route: {
        path: '/dashboard',
        query: {} as Record<string, string>,
      },
      routerPush,
    }
  },
)

vi.mock('vue-router', () => ({
  useRoute: () => route,
  useRouter: () => ({ push: routerPush }),
}))

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => key,
    }),
  }
})

vi.mock('@/stores', () => ({
  useAppStore: () => appStore,
  useAdminSettingsStore: () => adminSettingsStore,
  useAuthStore: () => authStore,
  useOnboardingStore: () => onboardingStore,
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => appStore,
}))

vi.mock('@/composables/useBatchImageAccess', () => ({
  useBatchImageAccess: () => batchImageAccess,
}))

describe('AppSidebar 普通用户参考布局', () => {
  beforeEach(() => {
    vi.restoreAllMocks()
    vi.spyOn(window, 'matchMedia').mockReturnValue({
      matches: false,
    } as MediaQueryList)
    localStorage.clear()
    routerPush.mockClear()
    adminSettingsStore.fetch.mockClear()
    onboardingStore.isCurrentStep.mockClear()
    onboardingStore.nextStep.mockClear()
    onboardingStore.getDriverInstance.mockReset().mockReturnValue(null)
    appStore.toggleSidebar.mockClear()
    authStore.isAdmin = false
    authStore.isSimpleMode = false
    route.path = '/dashboard'
    route.query = {}
    appStore.sidebarCollapsed = false
    batchImageAccess.canUseBatchImage.value = true
    appStore.cachedPublicSettings = {
      ...appStore.cachedPublicSettings,
      available_channels_enabled: true,
      affiliate_enabled: true,
      model_plaza_enabled: true,
      subscription_enabled: true,
      payment_enabled: true,
      risk_control_enabled: false,
      custom_menu_items: [
        {
          id: 'toolbox',
          label: '自定义入口',
          icon_svg: '<svg />',
          url: 'https://example.com/toolbox',
          visibility: 'user',
          sort_order: 1,
        },
      ],
    }
  })

  it('按参考文件的顺序分组，隐藏指定入口并保留其他已有功能', () => {
    const wrapper = mount(AppSidebar, {
      global: {
        stubs: {
          RouterLink: RouterLinkStub,
          VersionBadge: { template: '<span />' },
        },
      },
    })

    const sectionTitles = wrapper
      .findAll('.sidebar-user-group-title')
      .map((node) => node.text())

    expect(sectionTitles).toEqual(['nav.console', 'nav.account', 'nav.extension'])
    expect(wrapper.findAll('.sidebar-user-section')).toHaveLength(1)

    const linkTargets = wrapper
      .get('.sidebar-nav')
      .findAllComponents(RouterLinkStub)
      .map((node) => node.props('to'))

    expect(linkTargets).not.toContain('/subscriptions')
    expect(linkTargets).not.toContain('/redeem')
    expect(linkTargets).not.toContain('/admin/communications')
    expect(linkTargets).toEqual([
      '/dashboard',
      '/keys',
      '/usage',
      '/purchase',
      '/orders',
      '/profile',
      '/batch-image',
      '/available-channels',
      '/monitor',
      '/affiliate',
      '/tickets',
      '/community',
      '/custom/toolbox',
    ])

    const purchaseLink = wrapper
      .findAllComponents(RouterLinkStub)
      .find((node) => node.props('to') === '/purchase')

    expect(purchaseLink?.text()).toContain('nav.balanceRecharge')
  })

  it.each([
    ['/admin/communications', '/admin/communications'],
    ['/admin/support/settings', '/admin/communications'],
    ['/admin/bulk-emails', '/admin/bulk-emails'],
    ['/admin/bulk-emails/7', '/admin/bulk-emails'],
    ['/admin/community/settings', '/admin/community/settings'],
    ['/admin/community/members', '/admin/community/members'],
    ['/admin/community/members/7', '/admin/community/members'],
    ['/admin/tickets', '/admin/tickets'],
    ['/admin/tickets/3', '/admin/tickets'],
  ])('管理员访问 %s 时只高亮当前菜单 %s', (path, activePath) => {
    authStore.isAdmin = true
    authStore.isSimpleMode = true
    route.path = path
    const wrapper = mount(AppSidebar, {
      global: { stubs: { RouterLink: RouterLinkStub, VersionBadge: { template: '<span />' } } }
    })
    const links = wrapper.findAllComponents(RouterLinkStub)
    const link = links.find(node => node.props('to') === '/admin/communications')
    expect(link?.text()).toContain('communications.title')
    expect(links.filter(node => node.classes().includes('sidebar-link-active')).map(node => node.props('to'))).toEqual([activePath])
    wrapper.unmount()
  })

  it.each(['/admin/communications-old', '/admin/support/settings-old', '/admin/tickets-old', '/admin/community/members-old'])('相似路径 %s 不误高亮现有菜单', (path) => {
    authStore.isAdmin = true
    route.path = path
    const wrapper = mount(AppSidebar, {
      global: { stubs: { RouterLink: RouterLinkStub, VersionBadge: { template: '<span />' } } }
    })
    expect(wrapper.findAllComponents(RouterLinkStub).filter(node => node.classes().includes('sidebar-link-active'))).toHaveLength(0)
    wrapper.unmount()
  })

  it('折叠时不保留分组标题或分隔线占位，并保留各组入口', () => {
    appStore.sidebarCollapsed = true
    const wrapper = mount(AppSidebar, {
      global: {
        stubs: {
          RouterLink: RouterLinkStub,
          VersionBadge: { template: '<span />' },
        },
      },
    })

    expect(wrapper.find('.sidebar-user-group-title').exists()).toBe(false)
    expect(wrapper.find('.sidebar-section-title').exists()).toBe(false)
    expect(wrapper.findAll('.sidebar-user-section > .sidebar-link')).toHaveLength(13)
    const groupLinks = wrapper.findAll('.sidebar-user-section > [data-sidebar-group]')
    expect(groupLinks.map((link) => link.attributes('data-sidebar-group'))).toEqual([
      'console',
      'account',
      'extension',
    ])
    expect(groupLinks.every((link) => link.classes().includes('sidebar-link-collapsed'))).toBe(true)
  })

  it('管理员的个人账户入口收进“我的账户”分组，点击后展开原有入口', async () => {
    authStore.isAdmin = true
    const wrapper = mount(AppSidebar, {
      global: {
        stubs: {
          RouterLink: RouterLinkStub,
          VersionBadge: { template: '<span />' },
        },
      },
    })

    expect(wrapper.find('.sidebar-user-section').exists()).toBe(false)
    const toggle = wrapper.get('[data-sidebar-group-toggle="/__my-account"]')
    expect(toggle.text()).toContain('nav.myAccount')
    expect(toggle.attributes('aria-expanded')).toBe('false')
    expect(wrapper.findAllComponents(RouterLinkStub).some((link) => link.props('to') === '/profile')).toBe(false)

    await toggle.trigger('click')
    expect(toggle.attributes('aria-expanded')).toBe('true')
    const links = wrapper.get('[data-sidebar-section="personal"]').findAllComponents(RouterLinkStub)
    expect(links.some((link) => link.props('to') === '/subscriptions')).toBe(true)
    expect(links.some((link) => link.props('to') === '/redeem')).toBe(true)
    expect(links.find((link) => link.props('to') === '/purchase')?.text()).toBe('nav.buySubscription')
    expect(links.find((link) => link.props('to') === '/keys')?.attributes('data-tour')).toBe('sidebar-my-keys')

    await toggle.trigger('click')
    expect(wrapper.get('[data-sidebar-section="personal"]').findAllComponents(RouterLinkStub)).toHaveLength(0)
  })

  it('管理员菜单默认收起低频分组，只保留高频入口和分组标题', () => {
    authStore.isAdmin = true
    route.path = '/admin/dashboard'
    const wrapper = mount(AppSidebar, {
      global: { stubs: { RouterLink: RouterLinkStub, VersionBadge: true } },
    })

    const adminSection = wrapper.get('[data-sidebar-section="admin"]')
    expect(adminSection.findAllComponents(RouterLinkStub).map((link) => link.props('to'))).toEqual([
      '/admin/dashboard', '/admin/ops', '/admin/users', '/admin/groups', '/admin/accounts', '/admin/usage', '/admin/settings',
    ])
    const toggles = wrapper.findAll('[data-sidebar-group-toggle]')
    expect(toggles.map((node) => node.attributes('data-sidebar-group-toggle'))).toEqual([
      '/admin/channels',
      '/admin/security-audit',
      '/admin/subscription-codes',
      '/admin/orders',
      '/admin/affiliates',
      '/admin/communication-center',
      '/__my-account',
    ])
    expect(toggles.every((node) => node.attributes('aria-expanded') === 'false')).toBe(true)
    expect(wrapper.find('[data-sidebar-group-children]').exists()).toBe(false)
    expect(wrapper.get('#sidebar-group-manage').exists()).toBe(true)
    expect(wrapper.get('#sidebar-channel-manage').exists()).toBe(true)
    wrapper.unmount()
  })

  it.each([
    ['/admin/orders/plans', '/admin/orders', ['/admin/orders/plans']],
    ['/admin/orders', '/admin/orders', ['/admin/orders']],
    ['/admin/tickets/3', '/admin/communication-center', ['/admin/tickets']],
    ['/admin/proxies', '/admin/channels', ['/admin/proxies']],
    ['/admin/audit-logs', '/admin/security-audit', ['/admin/audit-logs']],
    ['/admin/redeem', '/admin/subscription-codes', ['/admin/redeem']],
  ])('访问 %s 时只展开所在分组 %s 并高亮最具体的子菜单', (path, group, active) => {
    authStore.isAdmin = true
    route.path = path
    const wrapper = mount(AppSidebar, {
      global: { stubs: { RouterLink: RouterLinkStub, VersionBadge: true } },
    })

    expect(wrapper.findAll('[data-sidebar-group-children]').map((node) => node.attributes('data-sidebar-group-children'))).toEqual([group])
    const links = wrapper.findAllComponents(RouterLinkStub)
    expect(links.filter((link) => link.classes().includes('sidebar-link-active')).map((link) => link.props('to'))).toEqual(active)
    // 展开后分组标题不再重复高亮。
    expect(wrapper.get(`[data-sidebar-group-toggle="${group}"]`).classes()).not.toContain('sidebar-link-active')
    wrapper.unmount()
  })

  it('点击分组标题可展开和收起，即使当前页面位于该分组内', async () => {
    authStore.isAdmin = true
    route.path = '/admin/proxies'
    const wrapper = mount(AppSidebar, {
      global: { stubs: { RouterLink: RouterLinkStub, VersionBadge: true } },
    })

    const channels = wrapper.get('[data-sidebar-group-toggle="/admin/channels"]')
    expect(wrapper.get('[data-sidebar-group-children="/admin/channels"]').findAllComponents(RouterLinkStub).map((link) => link.props('to'))).toEqual([
      '/admin/channels/pricing', '/admin/channels/monitor', '/admin/model-detection', '/admin/proxies',
    ])
    await channels.trigger('click')
    expect(wrapper.find('[data-sidebar-group-children="/admin/channels"]').exists()).toBe(false)
    expect(channels.classes()).toContain('sidebar-link-active')

    const community = wrapper.get('[data-sidebar-group-toggle="/admin/communication-center"]')
    await community.trigger('click')
    expect(wrapper.get('[data-sidebar-group-children="/admin/communication-center"]').findAllComponents(RouterLinkStub).map((link) => link.props('to'))).toEqual([
      '/admin/announcements', '/admin/communications', '/admin/tickets', '/admin/bulk-emails', '/admin/community/settings', '/admin/community/members',
    ])
    expect(routerPush).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('侧栏折叠时点击分组图标会展开侧栏，保证分组内入口可达', async () => {
    authStore.isAdmin = true
    appStore.sidebarCollapsed = true
    route.path = '/admin/tickets'
    const wrapper = mount(AppSidebar, {
      global: { stubs: { RouterLink: RouterLinkStub, VersionBadge: true } },
    })

    const toggle = wrapper.get('[data-sidebar-group-toggle="/admin/communication-center"]')
    expect(toggle.attributes('title')).toBe('nav.communicationCenter')
    expect(toggle.classes()).toContain('sidebar-link-active')
    await toggle.trigger('click')
    expect(appStore.toggleSidebar).toHaveBeenCalledOnce()
    expect(routerPush).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('新手引导进行中时“我的账户”保持展开，确保 API 密钥入口可被高亮', () => {
    authStore.isAdmin = true
    route.path = '/admin/accounts'
    onboardingStore.getDriverInstance.mockReturnValue({})
    const wrapper = mount(AppSidebar, {
      global: { stubs: { RouterLink: RouterLinkStub, VersionBadge: true } },
    })

    expect(wrapper.get('[data-sidebar-group-toggle="/__my-account"]').attributes('aria-expanded')).toBe('true')
    expect(wrapper.find('[data-tour="sidebar-my-keys"]').exists()).toBe(true)
    expect(wrapper.find('[data-sidebar-group-children="/admin/channels"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('子项被开关和简易模式全部隐藏时不显示空分组', async () => {
    authStore.isAdmin = true
    authStore.isSimpleMode = true
    route.path = '/admin/dashboard'
    const wrapper = mount(AppSidebar, {
      global: { stubs: { RouterLink: RouterLinkStub, VersionBadge: true } },
    })

    expect(wrapper.findAll('[data-sidebar-group-toggle]').map((node) => node.attributes('data-sidebar-group-toggle'))).toEqual([
      '/admin/channels', '/admin/communication-center',
    ])
    await wrapper.get('[data-sidebar-group-toggle="/admin/channels"]').trigger('click')
    expect(wrapper.get('[data-sidebar-group-children="/admin/channels"]').findAllComponents(RouterLinkStub).map((link) => link.props('to'))).toEqual([
      '/admin/model-detection', '/admin/proxies',
    ])
    expect(wrapper.find('[data-sidebar-section="personal"]').exists()).toBe(false)
    expect(wrapper.find('[data-tour="sidebar-my-keys"]').exists()).toBe(true)
    wrapper.unmount()

    appStore.cachedPublicSettings.risk_control_enabled = true
    const withRisk = mount(AppSidebar, {
      global: { stubs: { RouterLink: RouterLinkStub, VersionBadge: true } },
    })
    await withRisk.get('[data-sidebar-group-toggle="/admin/security-audit"]').trigger('click')
    expect(withRisk.get('[data-sidebar-group-children="/admin/security-audit"]').findAllComponents(RouterLinkStub).map((link) => link.props('to'))).toEqual([
      '/admin/risk-control', '/admin/prompt-audit',
    ])
    withRisk.unmount()
  })

  it.each(['', 'guide', 'classic'])('仪表盘 %s 内容视图保留原菜单、名称和高亮', (view) => {
    route.query = view ? { view } : {}
    const wrapper = mount(AppSidebar, {
      global: { stubs: { RouterLink: RouterLinkStub, VersionBadge: true } },
    })
    const links = wrapper.get('.sidebar-user-section').findAllComponents(RouterLinkStub)
    expect(links.map(link => link.props('to'))).toEqual([
      '/dashboard', '/keys', '/usage', '/purchase', '/orders', '/profile',
      '/batch-image', '/available-channels', '/monitor', '/affiliate', '/tickets', '/community', '/custom/toolbox',
    ])
    expect(links.filter(link => link.classes().includes('sidebar-link-active')).map(link => link.props('to'))).toEqual(['/dashboard'])
    expect(links.find(link => link.props('to') === '/dashboard')?.text()).toContain('nav.dashboard')
    expect(links.find(link => link.props('to') === '/usage')?.text()).toContain('nav.usage')
    expect(links.find(link => link.props('to') === '/profile')?.text()).toContain('nav.profile')
    expect(wrapper.get('.sidebar-nav').findAll('button')).toHaveLength(0)
    expect(wrapper.findComponent({ name: 'VersionBadge' }).exists()).toBe(true)
    wrapper.unmount()
  })

  it('原菜单继续遵循可用渠道、返利、支付和批量生图权限', () => {
    appStore.cachedPublicSettings.available_channels_enabled = false
    appStore.cachedPublicSettings.affiliate_enabled = false
    appStore.cachedPublicSettings.payment_enabled = false
    batchImageAccess.canUseBatchImage.value = false
    const wrapper = mount(AppSidebar, {
      global: { stubs: { RouterLink: RouterLinkStub, VersionBadge: true } },
    })
    const targets = wrapper.get('.sidebar-nav').findAllComponents(RouterLinkStub).map(link => link.props('to'))
    for (const path of ['/available-channels', '/affiliate', '/purchase', '/orders', '/batch-image']) expect(targets).not.toContain(path)
    expect(targets).toContain('/keys')
    expect(targets).toContain('/usage')
    expect(targets).toContain('/custom/toolbox')
    wrapper.unmount()
  })

  it('简易模式仍保留原密钥、资料及自定义入口', () => {
    authStore.isSimpleMode = true
    const wrapper = mount(AppSidebar, {
      global: { stubs: { RouterLink: RouterLinkStub, VersionBadge: true } },
    })
    const targets = wrapper.get('.sidebar-nav').findAllComponents(RouterLinkStub).map(link => link.props('to'))
    expect(targets).toEqual(['/dashboard', '/keys', '/profile', '/monitor', '/tickets', '/community', '/custom/toolbox'])
    wrapper.unmount()
  })

  it.each([
    { view: '', simple: false, collapsed: false },
    { view: 'guide', simple: true, collapsed: false },
    { view: 'classic', simple: true, collapsed: true },
  ])('历史扩展在 $view 视图（简易 $simple、折叠 $collapsed）保留原配置并按顺序展示', ({ view, simple, collapsed }) => {
    route.query = view ? { view } : {}
    authStore.isSimpleMode = simple
    appStore.sidebarCollapsed = collapsed

    // 模拟公开接口返回空字符串、HTML 注入省略字段两种历史载荷，不能先补全可见范围。
    const configuredMenus: typeof appStore.cachedPublicSettings.custom_menu_items = JSON.parse(JSON.stringify([
      { id: 'current-tool', label: '现有工具', icon_svg: '<svg />', url: 'https://example.test/current', visibility: 'user', sort_order: 30, hide_open_button: true },
      { id: 'admin-only', label: '管理员工具', icon_svg: '<svg />', url: 'https://example.test/admin', visibility: 'admin', sort_order: 0 },
      { id: 'legacy-injected', label: '历史扩展 B', icon_svg: '<svg />', url: 'https://example.test/injected', sort_order: 20, page_slug: 'legacy-guide' },
      { id: 'legacy-public', label: '历史扩展 A', icon_svg: '<svg />', url: 'https://example.test/public', visibility: '', sort_order: 10 },
    ]))
    const originalConfig = JSON.parse(JSON.stringify(configuredMenus))
    configuredMenus.forEach(menu => Object.freeze(menu))
    Object.freeze(configuredMenus)
    appStore.cachedPublicSettings.custom_menu_items = configuredMenus

    const wrapper = mount(AppSidebar, {
      global: { stubs: { RouterLink: RouterLinkStub, VersionBadge: true } },
    })
    const links = wrapper.get('.sidebar-user-section').findAllComponents(RouterLinkStub)
    const customLinks = links.filter(link => String(link.props('to')).startsWith('/custom/'))
    expect(customLinks.map(link => ({ to: link.props('to'), label: link.get('.sidebar-label').text() }))).toEqual([
      { to: '/custom/legacy-public', label: '历史扩展 A' },
      { to: '/custom/legacy-injected', label: '历史扩展 B' },
      { to: '/custom/current-tool', label: '现有工具' },
    ])
    expect(customLinks[0].attributes('data-sidebar-group')).toBe('extension')
    expect(customLinks.slice(1).every(link => link.attributes('data-sidebar-group') === undefined)).toBe(true)
    if (collapsed) {
      expect(customLinks.every(link => link.classes().includes('sidebar-link-collapsed'))).toBe(true)
      expect(customLinks.map(link => link.attributes('title'))).toEqual(['历史扩展 A', '历史扩展 B', '现有工具'])
    } else {
      expect(customLinks[0].get('.sidebar-user-group-title').text()).toBe('nav.extension')
    }
    expect(links.some(link => link.props('to') === '/custom/admin-only')).toBe(false)
    expect(appStore.cachedPublicSettings.custom_menu_items).toBe(configuredMenus)
    expect(configuredMenus).toEqual(originalConfig)
    expect(Object.prototype.hasOwnProperty.call(configuredMenus[2], 'visibility')).toBe(false)
    wrapper.unmount()
  })

})
