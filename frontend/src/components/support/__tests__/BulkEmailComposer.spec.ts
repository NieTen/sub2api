import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent } from 'vue'
import { describe, expect, it, vi } from 'vitest'
import BulkEmailComposer from '../BulkEmailComposer.vue'
import BulkEmailPreview from '../BulkEmailPreview.vue'
import { bulkEmailTemplate, sanitizeBulkEmailHTML } from '@/utils/bulkEmail'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/api/support', () => ({ supportAPI: { upload: vi.fn(), deleteAttachment: vi.fn() }, supportError: (_cause: unknown, fallback: string) => fallback }))

describe('邮件富文本编辑与预览', () => {
  it('输入立即更新预览，模板在确认后替换正文，保留格式', async () => {
    const host = defineComponent({
      components: { BulkEmailComposer }, data: () => ({ body: '', attachments: [] }),
      template: '<BulkEmailComposer v-model="body" v-model:attachments="attachments" subject="测试公告" />'
    })
    const wrapper = mount(host)
    await flushPromises()
    const editor = wrapper.find('[contenteditable]')
    editor.element.innerHTML = '<p><strong>实时正文</strong></p>'
    await editor.trigger('input')
    expect(wrapper.find('[data-test="live-preview"] strong').text()).toBe('实时正文')
    await wrapper.find('select').setValue('announcement')
    await wrapper.findAll('button').find(button => button.text() === 'bulkMail.editor.applyTemplate')!.trigger('click')
    expect(wrapper.find('[data-test="live-preview"] strong').text()).toBe('实时正文')
    await wrapper.findAll('button').find(button => button.text() === 'bulkMail.editor.replace')!.trigger('click')
    expect(wrapper.find('[data-test="live-preview"] h2').text()).toBe('测试公告')
    expect(wrapper.find('[data-test="live-preview"]').html()).toContain('#eff6ff')
    expect(wrapper.find('[contenteditable]').html()).toContain('测试公告')
    wrapper.unmount()
  })

  it('预览清除脚本、外链图片和危险样式，旧纯文本不会按 HTML 渲染', () => {
    const body = '<p style="color:#123456;position:fixed;background-image:url(https://tracker.example)" onclick="evil()"><b>正文</b><script>alert(1)</script><img src=x><a href="javascript:alert(1)">链接</a></p>'
    const wrapper = mount(BulkEmailPreview, { props: { body, bodyFormat: 'html' } })
    expect(wrapper.find('b').text()).toBe('正文')
    expect(wrapper.find('img').exists()).toBe(false)
    expect(wrapper.find('script').exists()).toBe(false)
    expect(wrapper.find('a').attributes('href')).toBeUndefined()
    const safe = sanitizeBulkEmailHTML(body)
    expect(safe).toContain('color:#123456')
    expect(safe).not.toMatch(/onclick|position|tracker/)
    const legacy = mount(BulkEmailPreview, { props: { body: '<b>正文</b>', bodyFormat: 'plain' } })
    expect(legacy.find('b').exists()).toBe(false)
    expect(legacy.text()).toContain('<b>正文</b>')
    wrapper.unmount()
    legacy.unmount()
  })

  it.each(['classic', 'announcement', 'warm', 'newsletter'])('%s 模板保留可编辑样式并转义主题', (style) => {
    const body = sanitizeBulkEmailHTML(bulkEmailTemplate(style, '<img src=x>', '您好', '通知内容', '谢谢'))
    expect(body).toContain('通知内容')
    expect(body).toContain('style=')
    expect(body).toContain('&lt;img src=x&gt;')
    expect(body).not.toContain('<img')
  })
})
