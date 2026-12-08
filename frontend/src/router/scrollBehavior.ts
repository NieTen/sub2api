import type { RouterScrollBehavior } from 'vue-router'

export const scrollBehavior: RouterScrollBehavior = (to, from, savedPosition) => {
  // 浏览器前进、后退仍恢复历史位置。
  if (savedPosition) return savedPosition

  // 选择或切换工单只是更新同一工作区，不能滚动整个页面。
  if (to.name === from.name && (to.name === 'AdminSupportTickets' || to.name === 'SupportTickets')) {
    return false
  }

  // 首页快速开始入口定位到介绍区。
  if (to.path === '/home' && to.hash === '#support' && document.getElementById('support')) {
    return { el: '#support', top: 96 }
  }

  return { top: 0 }
}
