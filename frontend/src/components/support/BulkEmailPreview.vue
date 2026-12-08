<template>
  <div class="overflow-hidden rounded-lg border border-gray-200 bg-white text-gray-800">
    <div v-if="subject" class="border-b border-gray-100 px-5 py-3 text-sm font-semibold [overflow-wrap:anywhere]">{{ subject }}</div>
    <div class="max-h-[32rem] overflow-y-auto p-5">
      <!-- 展示前使用与发送端对应的标签、样式和链接白名单。 -->
      <div v-if="bodyFormat === 'html'" class="bulk-email-content" v-html="safeBody"></div>
      <p v-else class="whitespace-pre-wrap text-sm leading-7 [overflow-wrap:anywhere]">{{ body }}</p>
      <p v-if="!hasBody && !attachments.length" class="py-8 text-center text-sm text-gray-400">{{ t('bulkMail.editor.previewEmpty') }}</p>
      <div v-if="attachments.length" class="mt-4 flex flex-wrap gap-3">
        <SupportImage v-for="attachment in attachments" :key="attachment.id" :attachment="attachment" :admin="true" :bulk-id="bulkId" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { SupportAttachment } from '@/api/support'
import { bulkEmailText, sanitizeBulkEmailHTML } from '@/utils/bulkEmail'
import SupportImage from './SupportImage.vue'

const props = withDefaults(defineProps<{ subject?: string; body: string; bodyFormat?: string; attachments?: SupportAttachment[]; bulkId?: number }>(), { bodyFormat: 'html', attachments: () => [] })
const { t } = useI18n()
const safeBody = computed(() => sanitizeBulkEmailHTML(props.body))
const hasBody = computed(() => props.bodyFormat === 'html' ? !!bulkEmailText(props.body) : !!props.body.trim())
</script>

<style>
.bulk-email-content { font-family: Arial, sans-serif; font-size: 14px; line-height: 1.7; color: #1f2937; overflow-wrap: anywhere; }
.bulk-email-content p { margin: 1em 0; }
.bulk-email-content h1 { font-size: 2em; font-weight: bold; margin: .67em 0; }
.bulk-email-content h2 { font-size: 1.5em; font-weight: bold; margin: .83em 0; }
.bulk-email-content h3 { font-size: 1.17em; font-weight: bold; margin: 1em 0; }
.bulk-email-content ul, .bulk-email-content ol { margin: 1em 0; padding-left: 40px; }
.bulk-email-content ul { list-style-type: disc; }
.bulk-email-content ol { list-style-type: decimal; }
.bulk-email-content blockquote { margin: 1em 40px; }
.bulk-email-content a { color: #2563eb; text-decoration: underline; }
.bulk-email-content pre { white-space: pre-wrap; }
.bulk-email-content hr { border-top: 1px solid #d1d5db; margin: 1em 0; }
</style>
