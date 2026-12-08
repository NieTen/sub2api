<template>
  <section class="border-t border-gray-200 pt-4 dark:border-dark-700" :aria-busy="loading" data-test="recharge-history">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <h4 class="text-sm font-semibold text-gray-900 dark:text-gray-100">{{ t('community.members.rechargeHistory') }}</h4>
      <p class="text-xs text-gray-500 dark:text-dark-400">
        {{ t('admin.users.totalRecharged') }}
        <span class="ml-1 font-semibold tabular-nums text-emerald-600 dark:text-emerald-400">{{ totalRecharged === null ? '—' : '$' + totalRecharged.toFixed(2) }}</span>
      </p>
    </div>

    <p v-if="loading" class="py-6 text-center text-sm text-gray-500" role="status">{{ t('common.loading') }}</p>
    <div v-else-if="error" class="flex flex-wrap items-center justify-between gap-3 py-4">
      <p role="alert" class="text-sm text-red-600 dark:text-red-400">{{ error }}</p>
      <button type="button" class="btn btn-secondary btn-sm" data-test="retry-history" @click="loadHistory(currentPage)">{{ t('community.members.retry') }}</button>
    </div>
    <p v-else-if="history.length === 0" class="py-6 text-center text-sm text-gray-500">{{ t('admin.users.noBalanceHistory') }}</p>
    <ul v-else class="mt-2 divide-y divide-gray-100 dark:divide-dark-700">
      <li v-for="item in history" :key="item.id" class="flex items-start justify-between gap-4 py-3" data-test="history-row">
        <div class="min-w-0">
          <p class="text-sm text-gray-800 dark:text-gray-200">{{ getItemTitle(item) }}</p>
          <p v-if="item.notes" class="mt-0.5 break-words text-xs text-gray-500 dark:text-dark-400">{{ item.notes }}</p>
          <time class="mt-1 block text-xs text-gray-400 dark:text-dark-500" :datetime="item.used_at || item.created_at">{{ formatDateTime(item.used_at || item.created_at) }}</time>
        </div>
        <p class="max-w-[50%] shrink-0 break-words text-right text-sm font-semibold tabular-nums" :class="item.value < 0 ? 'text-red-600 dark:text-red-400' : 'text-emerald-600 dark:text-emerald-400'">{{ formatValue(item) }}</p>
      </li>
    </ul>

    <nav v-if="totalPages > 1" class="mt-2 flex items-center justify-between gap-2 border-t border-gray-100 pt-3 dark:border-dark-700" :aria-label="t('community.members.rechargeHistory')">
      <button type="button" class="btn btn-secondary btn-sm" data-test="previous-history" :disabled="loading || currentPage <= 1" @click="loadHistory(currentPage - 1)">{{ t('pagination.previous') }}</button>
      <span class="text-xs tabular-nums text-gray-500">{{ currentPage }} / {{ totalPages }}</span>
      <button type="button" class="btn btn-secondary btn-sm" data-test="next-history" :disabled="loading || currentPage >= totalPages" @click="loadHistory(currentPage + 1)">{{ t('pagination.next') }}</button>
    </nav>
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { getUserBalanceHistory, type BalanceHistoryItem } from '@/api/admin/users'
import type { AdminUser } from '@/types'
import { formatDateTime } from '@/utils/format'

const props = defineProps<{ user: AdminUser }>()
const { t } = useI18n()
const history = ref<BalanceHistoryItem[]>([])
const loading = ref(false)
const error = ref('')
const currentPage = ref(1)
const total = ref(0)
const totalRecharged = ref<number | null>(null)
const pageSize = 5
const totalPages = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))
let generation = 0

async function loadHistory(page: number) {
  const current = ++generation
  const userID = props.user.id
  currentPage.value = page
  loading.value = true
  error.value = ''
  history.value = []
  try {
    // 接口仅支持单种类型；保留服务端完整分页，避免遗漏赠送、返佣或并发等变动。
    const result = await getUserBalanceHistory(userID, page, pageSize)
    if (current !== generation || props.user.id !== userID) return
    history.value = result.items || []
    total.value = result.total || 0
    totalRecharged.value = result.total_recharged || 0
  } catch {
    if (current === generation && props.user.id === userID) error.value = t('community.members.rechargeFailed')
  } finally {
    if (current === generation && props.user.id === userID) loading.value = false
  }
}

watch(() => props.user.id, () => {
  total.value = 0
  totalRecharged.value = null
  void loadHistory(1)
}, { immediate: true })

onBeforeUnmount(() => { generation++ })

function getItemTitle(item: BalanceHistoryItem) {
  switch (item.type) {
    case 'balance': return t('redeem.balanceAddedRedeem')
    case 'affiliate_balance': return t('redeem.balanceAddedAffiliate')
    case 'admin_balance': return t(item.value >= 0 ? 'redeem.balanceAddedAdmin' : 'redeem.balanceDeductedAdmin')
    case 'concurrency': return t('redeem.concurrencyAddedRedeem')
    case 'admin_concurrency': return t(item.value >= 0 ? 'redeem.concurrencyAddedAdmin' : 'redeem.concurrencyReducedAdmin')
    case 'subscription': return t('redeem.subscriptionAssigned')
    default: return t('common.unknown')
  }
}

function formatValue(item: BalanceHistoryItem) {
  if (['balance', 'admin_balance', 'affiliate_balance'].includes(item.type)) {
    return `${item.value < 0 ? '-' : '+'}$${Math.abs(item.value).toFixed(2)}`
  }
  if (item.type === 'subscription') {
    const days = `${item.validity_days || Math.round(item.value)} ${t('redeem.days')}`
    return item.group?.name ? `${days} · ${item.group.name}` : days
  }
  return `${item.value >= 0 ? '+' : ''}${item.value}`
}
</script>
