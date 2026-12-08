import { describe, expect, it } from 'vitest'
import type { RouteLocationNormalized } from 'vue-router'
import { scrollBehavior } from '../scrollBehavior'

const route = (name: string, id?: string): RouteLocationNormalized => ({ name, params: id ? { id } : {} } as RouteLocationNormalized)

describe('工单工作区路由滚动', () => {
  it.each(['AdminSupportTickets', 'SupportTickets'])('%s 内部选择、切换和返回列表均保留整页位置', name => {
    expect(scrollBehavior(route(name, '5'), route(name), null)).toBe(false)
    expect(scrollBehavior(route(name, '6'), route(name, '5'), null)).toBe(false)
    expect(scrollBehavior(route(name), route(name, '6'), null)).toBe(false)
  })

  it('工单历史导航优先恢复保存的位置', () => {
    const saved = { top: 240, left: 0 }
    expect(scrollBehavior(route('AdminSupportTickets', '5'), route('AdminSupportTickets', '6'), saved)).toEqual(saved)
  })

  it('从其他页面进入、离开工单或切换其他页面仍回到顶部', () => {
    expect(scrollBehavior(route('AdminSupportTickets', '5'), route('AdminDashboard'), null)).toEqual({ top: 0 })
    expect(scrollBehavior(route('AdminDashboard'), route('AdminSupportTickets', '5'), null)).toEqual({ top: 0 })
    expect(scrollBehavior(route('AdminUsers'), route('AdminUsers'), null)).toEqual({ top: 0 })
    expect(scrollBehavior(route('SupportTickets'), route('AdminSupportTickets'), null)).toEqual({ top: 0 })
  })
})
