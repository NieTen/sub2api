<template>
  <div class="space-y-3">
    <div class="flex flex-wrap items-end gap-2">
      <label class="min-w-40 flex-1 text-xs font-medium">
        <span class="mb-1 block">{{ t('bulkMail.editor.templates') }}</span>
        <select v-model="template" class="input" :disabled="disabled">
          <option v-for="item in templates" :key="item" :value="item">{{ t(`bulkMail.editor.styles.${item}`) }}</option>
        </select>
      </label>
      <button type="button" class="btn btn-secondary" :disabled="disabled" @click="requestTemplate">{{ t('bulkMail.editor.applyTemplate') }}</button>
    </div>
    <div v-if="confirmTemplate" class="space-y-2 rounded-lg bg-amber-50 p-3 text-xs text-amber-800 dark:bg-amber-900/20 dark:text-amber-200">
      <p>{{ t('bulkMail.editor.replaceHint') }}</p>
      <div class="flex gap-3"><button type="button" class="font-semibold underline" :disabled="disabled" @click="applyTemplate">{{ t('bulkMail.editor.replace') }}</button><button type="button" @click="confirmTemplate = false">{{ t('common.cancel') }}</button></div>
    </div>
    <div>
      <span id="bulk-email-body-label" class="mb-1 block text-sm font-medium">{{ t('bulkMail.body') }}</span>
      <div class="overflow-hidden rounded-lg border border-gray-300 dark:border-dark-600">
        <div class="flex flex-wrap gap-1 border-b border-gray-200 bg-gray-50 p-2 dark:border-dark-600 dark:bg-dark-900/50" role="toolbar" :aria-label="t('bulkMail.editor.toolbar')">
          <button v-for="tool in tools" :key="tool.command" type="button" class="rounded px-2 py-1.5 text-xs hover:bg-gray-200 disabled:opacity-40 dark:hover:bg-dark-600" :disabled="disabled" :title="t(`bulkMail.editor.${tool.label}`)" :aria-label="t(`bulkMail.editor.${tool.label}`)" @mousedown.prevent @click="command(tool.command, tool.value)">{{ t(`bulkMail.editor.${tool.label}`) }}</button>
          <label class="flex items-center gap-1 px-2 text-xs">{{ t('bulkMail.editor.color') }}<input type="color" class="h-6 w-7 cursor-pointer border-0 bg-transparent" value="#0f766e" :disabled="disabled" @mousedown="saveSelection" @input="command('foreColor', ($event.target as HTMLInputElement).value)" /></label>
          <button type="button" class="rounded px-2 py-1.5 text-xs hover:bg-gray-200 dark:hover:bg-dark-600" :disabled="disabled" @mousedown.prevent @click="openLink">{{ t('bulkMail.editor.link') }}</button>
        </div>
        <div v-if="showLink" class="flex flex-wrap gap-2 border-b border-gray-200 p-2 dark:border-dark-600">
          <input v-model="linkUrl" type="url" class="input min-w-0 flex-1" placeholder="https://example.com" :aria-label="t('bulkMail.editor.linkUrl')" :disabled="disabled" @keydown.enter.prevent="insertLink" />
          <button type="button" class="btn btn-secondary btn-sm" :disabled="disabled" @click="insertLink">{{ t('bulkMail.editor.insertLink') }}</button>
          <button type="button" class="btn btn-secondary btn-sm" @click="showLink = false">{{ t('common.cancel') }}</button>
        </div>
        <div ref="editor" role="textbox" aria-multiline="true" aria-labelledby="bulk-email-body-label" :contenteditable="!disabled" :aria-disabled="disabled" :data-placeholder="t('bulkMail.editor.placeholder')" class="bulk-email-content min-h-56 max-h-96 overflow-y-auto bg-white p-4 outline-none focus:ring-2 focus:ring-inset focus:ring-primary-400" @input="updateBody" @keyup="saveSelection" @mouseup="saveSelection" @paste="pasteContent" @drop.prevent></div>
      </div>
    </div>
    <div v-if="attachments.length" class="flex flex-wrap gap-3">
      <div v-for="attachment in attachments" :key="attachment.id" class="relative">
        <SupportImage :attachment="attachment" :admin="true" />
        <button type="button" class="absolute -right-2 -top-2 flex h-6 w-6 items-center justify-center rounded-full border bg-white text-gray-600 shadow-sm" :disabled="disabled || busy" :aria-label="`${t('support.removeImage')}: ${attachment.file_name}`" @click="removeImage(attachment.id)">×</button>
      </div>
    </div>
    <div class="flex flex-wrap items-center gap-3">
      <button type="button" class="btn btn-secondary btn-sm" :disabled="disabled || busy || attachments.length >= 4" @click="fileInput?.click()">{{ busy ? t('common.loading') : t('support.addImages') }}</button>
      <span class="text-xs text-gray-500">{{ t('bulkMail.editor.characterCount', { count: textLength }) }}</span>
      <input ref="fileInput" type="file" accept="image/png,image/jpeg,image/gif,image/webp" multiple hidden @change="filesChanged" />
    </div>
    <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('support.imageHint') }}</p>
    <p v-if="error" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ error }}</p>
    <section class="space-y-2 pt-2" data-test="live-preview">
      <div class="flex items-center justify-between"><h3 class="text-sm font-semibold">{{ t('bulkMail.editor.preview') }}</h3><span class="text-xs text-gray-500">{{ t('bulkMail.editor.previewHint') }}</span></div>
      <BulkEmailPreview :subject="subject" :body="modelValue" :attachments="attachments" />
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { supportAPI, supportError, type SupportAttachment } from '@/api/support'
import { bulkEmailTemplate, bulkEmailText, escapeBulkEmailText, safeBulkEmailLink, sanitizeBulkEmailHTML } from '@/utils/bulkEmail'
import SupportImage from './SupportImage.vue'
import BulkEmailPreview from './BulkEmailPreview.vue'

const props = withDefaults(defineProps<{ modelValue: string; subject: string; attachments: SupportAttachment[]; disabled?: boolean }>(), { disabled: false })
const emit = defineEmits<{ 'update:modelValue': [value: string]; 'update:attachments': [value: SupportAttachment[]]; busy: [value: boolean] }>()
const { t } = useI18n()
const editor = ref<HTMLDivElement>()
const fileInput = ref<HTMLInputElement>()
const busy = ref(false)
const error = ref('')
const template = ref('classic')
const templates = ['classic', 'announcement', 'warm', 'newsletter']
const confirmTemplate = ref(false)
const showLink = ref(false)
const linkUrl = ref('')
const textLength = computed(() => bulkEmailText(props.modelValue).length)
let selection: Range | null = null
let disposed = false
const tools = [
  { command: 'bold', label: 'bold' }, { command: 'italic', label: 'italic' }, { command: 'underline', label: 'underline' },
  { command: 'formatBlock', value: 'h2', label: 'heading' }, { command: 'formatBlock', value: 'p', label: 'paragraph' },
  { command: 'insertUnorderedList', label: 'bullets' }, { command: 'insertOrderedList', label: 'numbered' },
  { command: 'justifyLeft', label: 'alignLeft' }, { command: 'justifyCenter', label: 'alignCenter' },
  { command: 'removeFormat', label: 'clearFormat' }, { command: 'undo', label: 'undo' }, { command: 'redo', label: 'redo' }
]

watch([() => props.modelValue, editor], () => {
  const safe = sanitizeBulkEmailHTML(props.modelValue)
  if (editor.value && sanitizeBulkEmailHTML(editor.value.innerHTML) !== safe) editor.value.innerHTML = safe
}, { immediate: true, flush: 'post' })

function saveSelection() {
  const current = window.getSelection()
  if (current?.rangeCount && editor.value?.contains(current.getRangeAt(0).commonAncestorContainer)) selection = current.getRangeAt(0).cloneRange()
}
function restoreSelection() {
  editor.value?.focus()
  const current = window.getSelection()
  if (selection && current && editor.value?.contains(selection.commonAncestorContainer)) {
    current.removeAllRanges()
    current.addRange(selection)
  }
}
function updateBody() {
  const body = sanitizeBulkEmailHTML(editor.value?.innerHTML || '')
  emit('update:modelValue', body)
  error.value = new TextEncoder().encode(body).length > 100000 ? t('bulkMail.editor.tooLong') : ''
  saveSelection()
}
function command(name: string, value?: string) {
  if (props.disabled) return
  restoreSelection()
  // Chrome 原生编辑命令保留撤销栈，不引入额外编辑框架。
  document.execCommand('styleWithCSS', false, 'true')
  document.execCommand(name, false, value)
  updateBody()
}
function openLink() { saveSelection(); showLink.value = !showLink.value; linkUrl.value = '' }
function insertLink() {
  const url = linkUrl.value.trim()
  if (!safeBulkEmailLink(url)) { error.value = t('bulkMail.editor.invalidLink'); return }
  restoreSelection()
  if (window.getSelection()?.isCollapsed) command('insertHTML', `<a href="${escapeBulkEmailText(url).replace(/"/g, '&quot;')}">${escapeBulkEmailText(url)}</a>`)
  else command('createLink', url)
  showLink.value = false
}
function requestTemplate() {
  if (textLength.value) confirmTemplate.value = true
  else applyTemplate()
}
function applyTemplate() {
  if (props.disabled) return
  const body = bulkEmailTemplate(template.value, props.subject || t('bulkMail.editor.templateHeading'), t('bulkMail.editor.templateGreeting'), t('bulkMail.editor.templateMessage'), t('bulkMail.editor.templateClosing'))
  emit('update:modelValue', body)
  confirmTemplate.value = false
  selection = null
}
function pasteContent(event: ClipboardEvent) {
  if (props.disabled) return
  event.preventDefault()
  const files = Array.from(event.clipboardData?.files || []).filter(file => file.type.startsWith('image/'))
  if (files.length) { void upload(files); return }
  const html = event.clipboardData?.getData('text/html')
  const plain = event.clipboardData?.getData('text/plain') || ''
  command('insertHTML', html ? sanitizeBulkEmailHTML(html) : escapeBulkEmailText(plain).replace(/\n/g, '<br>'))
}
async function upload(files: File[]) {
  if (props.disabled || busy.value || !files.length) return
  error.value = ''
  if (files.length + props.attachments.length > 4) { error.value = t('support.tooManyImages'); return }
  if (files.some(file => !['image/png', 'image/jpeg', 'image/gif', 'image/webp'].includes(file.type) || file.size > 5 * 1024 * 1024 || !file.size)) { error.value = t('support.invalidImage'); return }
  busy.value = true
  emit('busy', true)
  const attachments = [...props.attachments]
  try {
    for (const file of files) {
      const attachment = await supportAPI.upload(true, file)
      if (disposed) return
      attachments.push(attachment)
      emit('update:attachments', [...attachments])
    }
  } catch (cause) { error.value = supportError(cause, t('support.uploadFailed')) }
  finally { busy.value = false; emit('busy', false) }
}
function filesChanged(event: Event) {
  const input = event.target as HTMLInputElement
  void upload(Array.from(input.files || []))
  input.value = ''
}
async function removeImage(id: number) {
  if (props.disabled || busy.value) return
  busy.value = true
  emit('busy', true)
  error.value = ''
  try {
    await supportAPI.deleteAttachment(true, id)
    emit('update:attachments', props.attachments.filter(attachment => attachment.id !== id))
  } catch (cause) { error.value = supportError(cause, t('support.saveFailed')) }
  finally { busy.value = false; emit('busy', false) }
}
onBeforeUnmount(() => { disposed = true })
</script>

<style scoped>
[contenteditable]:empty::before { content: attr(data-placeholder); color: #9ca3af; pointer-events: none; }
</style>
