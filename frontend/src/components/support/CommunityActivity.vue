<template>
  <section class="overflow-hidden rounded-xl border border-gray-200 bg-white text-gray-900 dark:border-dark-700 dark:bg-dark-800 dark:text-gray-100">
    <div class="flex items-center justify-between gap-3 border-b border-gray-100 p-4 dark:border-dark-700">
      <div><h2 class="font-semibold">{{ t('community.activity.title') }}</h2><p class="mt-1 text-xs text-gray-500">{{ t('community.activity.description') }}</p></div>
      <button type="button" class="btn btn-secondary btn-sm" :disabled="loading" @click="load">{{ t('community.refresh') }}</button>
    </div>
    <p v-if="error" role="alert" class="p-4 text-sm text-red-600">{{ error }}</p>
    <p v-else-if="loading" class="p-6 text-center text-sm text-gray-500">{{ t('common.loading') }}</p>
    <ol v-else-if="items.length" class="max-h-96 divide-y divide-gray-100 overflow-y-auto overscroll-contain dark:divide-dark-700">
      <li v-for="event in items" :key="event.id" class="space-y-2 p-4">
        <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm">
          <span :class="['badge', event.event_type === 'joined' ? 'badge-success' : event.event_type === 'pinned' ? 'badge-warning' : 'badge-gray']">{{ t('community.activity.' + event.event_type) }}</span>
          <button
            v-if="event.user_id"
            type="button"
            class="break-words text-left font-medium text-primary-600 hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 dark:text-primary-400"
            :data-test="'activity-member-' + event.id"
            @click="emit('memberClick', event.user_id)"
          >{{ event.telegram_name || event.telegram_username || event.telegram_user_id || '—' }}</button>
          <span v-else class="break-words font-medium">{{ event.telegram_name || event.telegram_username || event.telegram_user_id || '—' }}</span>
          <span v-if="event.telegram_username" class="text-xs text-gray-500">{{ '@' + event.telegram_username.replace(/^@/, '') }}</span>
          <time class="ml-auto text-xs text-gray-500" :datetime="event.created_at">{{ new Date(event.created_at).toLocaleString(locale) }}</time>
        </div>
        <p class="whitespace-pre-wrap break-words text-sm leading-6 [overflow-wrap:anywhere]">{{ event.text }}</p>
      </li>
    </ol>
    <p v-else class="p-6 text-center text-sm text-gray-500">{{ t('community.activity.empty') }}</p>
    <Pagination v-if="total > 20" :total="total" :page="page" :page-size="20" :show-page-size-selector="false" @update:page="changePage" />
  </section>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Pagination from '@/components/common/Pagination.vue'
import { communityAPI, type CommunityEvent } from '@/api/community'
import { supportError } from '@/api/support'

const { t, locale } = useI18n()
const emit = defineEmits<{ memberClick: [userId: number] }>()
const items = ref<CommunityEvent[]>([])
const total = ref(0)
const page = ref(1)
const loading = ref(false)
const error = ref('')
let generation = 0

async function load() {
  const current = ++generation
  loading.value = true
  error.value = ''
  try {
    const data = await communityAPI.events(page.value)
    if (current !== generation) return
    items.value = data.items || []
    total.value = data.total
  } catch (cause) {
    if (current === generation) error.value = supportError(cause, t('community.activity.loadFailed'))
  } finally { if (current === generation) loading.value = false }
}
function changePage(value: number) { page.value = value; void load() }
onMounted(load)
onBeforeUnmount(() => { generation++ })
</script>
