<template>
  <BaseDialog
    :show="userId !== null"
    :title="t(page === 'overview' ? 'community.members.userDetails' : 'community.members.manageUser')"
    width="normal"
    :show-close-button="!saving"
    :close-on-escape="!saving"
    @close="close"
  >
    <p v-if="loading" role="status" class="py-8 text-center text-sm text-gray-500">{{ t('common.loading') }}</p>
    <div v-else-if="loadError" class="space-y-3">
      <p role="alert" class="text-sm text-red-600 dark:text-red-400">{{ loadError }}</p>
      <button type="button" class="btn btn-secondary" @click="loadDetails">{{ t('community.members.retry') }}</button>
    </div>
    <div v-else-if="user && member" class="space-y-5 text-gray-900 dark:text-gray-100">
      <button v-if="page === 'management'" type="button" data-test="back-to-user" class="flex items-center gap-1 text-sm text-primary-600 hover:underline focus-visible:ring-2 focus-visible:ring-primary-500 dark:text-primary-400" :disabled="saving" @click="showOverview">
        <Icon name="arrowLeft" size="sm" />{{ t('community.members.backToUser') }}
      </button>

      <div class="rounded-xl bg-gray-50 p-4 dark:bg-dark-700">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div class="min-w-0 flex-1">
            <p class="break-all font-medium">{{ user.email }}</p>
            <p class="mt-1 break-words text-xs text-gray-500 dark:text-dark-400">#{{ user.id }}<template v-if="user.username"> · {{ user.username }}</template></p>
          </div>
          <div class="text-right">
            <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.users.currentBalance') }}</p>
            <p class="text-lg font-semibold tabular-nums">${{ (user.balance ?? 0).toFixed(2) }}</p>
          </div>
        </div>
        <div class="mt-3 flex flex-wrap items-center gap-2 border-t border-gray-200/60 pt-3 dark:border-dark-600">
          <p class="min-w-0 flex-1 break-words text-sm text-gray-600 dark:text-dark-300">
            <template v-if="member.telegram_user_id">
              {{ member.telegram_name || member.telegram_username || member.telegram_user_id }}
              <span class="block text-xs text-gray-500 dark:text-dark-400"><template v-if="member.telegram_username">{{ '@' + member.telegram_username.replace(/^@/, '') }} · </template>TGID {{ member.telegram_user_id }}</span>
            </template>
            <template v-else>{{ t('community.members.notBound') }}</template>
          </p>
          <span class="badge" :class="member.join_blocked ? 'badge-danger' : member.status === 'joined' ? 'badge-success' : 'badge-gray'">{{ t('community.members.' + (member.join_blocked ? 'blocked' : member.status)) }}</span>
        </div>
      </div>

      <template v-if="page === 'overview'">
        <div class="space-y-2">
          <button type="button" data-test="manage-user" class="btn btn-secondary flex w-full items-center justify-between gap-3" @click="page = 'management'">
            <span>{{ t('community.members.manageUser') }}</span><Icon name="chevronRight" size="sm" />
          </button>
          <router-link :to="{ path: '/admin/usage', query: { user_id: String(user.id) } }" data-test="view-user-usage" class="btn btn-secondary flex w-full items-center justify-between gap-3 text-primary-600 dark:text-primary-400" @click="close">
            <span>{{ t('community.members.viewUsage') }}</span><Icon name="arrowRight" size="sm" />
          </router-link>
        </div>
        <UserRechargeHistory :user="user" />
      </template>

      <template v-else>
        <p v-if="success" role="status" class="text-sm text-emerald-600 dark:text-emerald-400">{{ success }}</p>
        <div v-if="refreshWarning" class="space-y-2">
          <p role="alert" class="text-sm text-amber-700 dark:text-amber-400">{{ refreshWarning }}</p>
          <button type="button" class="btn btn-secondary btn-sm" :disabled="saving" @click="loadDetails">{{ t('community.members.retry') }}</button>
        </div>
        <div class="space-y-4 divide-y divide-gray-100 dark:divide-dark-700">
          <section class="space-y-2">
            <h4 class="text-sm font-medium">{{ t('community.members.unbind') }}</h4>
            <p class="text-sm leading-6 text-gray-500 dark:text-dark-400">{{ t('community.members.unbindHint') }}</p>
            <button type="button" data-test="unbind-user" class="btn btn-secondary" :disabled="saving || !member.telegram_user_id" @click="selectAction('unbind')">{{ t('community.members.unbind') }}</button>
          </section>
          <section class="space-y-2 pt-4">
            <h4 class="text-sm font-medium">{{ t('community.members.blacklist') }}</h4>
            <p class="text-sm leading-6 text-gray-500 dark:text-dark-400">{{ t('community.members.blacklistHint') }}</p>
            <div class="flex flex-wrap gap-2">
              <button v-if="!member.join_blocked" type="button" data-test="block-user" class="btn bg-red-600 text-white hover:bg-red-700" :disabled="saving" @click="selectAction('block')">{{ t('community.members.blacklist') }}</button>
              <template v-else>
                <button type="button" data-test="unblock-user" class="btn btn-secondary" :disabled="saving" @click="selectAction('unblock')">{{ t('community.members.unblacklist') }}</button>
                <button v-if="member.telegram_user_id" type="button" data-test="retry-remove-user" class="btn btn-secondary text-red-600 dark:text-red-400" :disabled="saving" @click="selectAction('block')">{{ t('community.members.retryRemove') }}</button>
              </template>
            </div>
          </section>
        </div>
        <div v-if="action" data-test="action-confirmation" class="space-y-3 rounded-lg border border-red-200 bg-red-50 p-4 dark:border-red-900/50 dark:bg-red-900/10">
          <p class="text-sm leading-6">{{ t('community.members.' + action + 'ConfirmDetail') }}</p>
          <p class="break-all text-sm font-medium">{{ user.email }}</p>
          <p v-if="actionError" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ actionError }}</p>
          <div class="flex flex-wrap justify-end gap-2">
            <button type="button" class="btn btn-secondary" :disabled="saving" @click="action = null; actionError = ''">{{ t('common.cancel') }}</button>
            <button type="button" data-test="confirm-member-action" class="btn" :class="action === 'unblock' ? 'btn-primary' : 'bg-red-600 text-white hover:bg-red-700'" :disabled="saving" @click="saveAction">{{ t(saving ? 'common.saving' : 'common.confirm') }}</button>
          </div>
        </div>
      </template>
    </div>
  </BaseDialog>
</template>

<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import UserRechargeHistory from '@/components/admin/user/UserRechargeHistory.vue'
import { communityAPI, type CommunityMember } from '@/api/community'
import { getById } from '@/api/admin/users'
import { supportError } from '@/api/support'
import type { AdminUser } from '@/types'

const props = withDefaults(defineProps<{ userId: number | null; initialPage?: 'overview' | 'management' }>(), { initialPage: 'overview' })
const emit = defineEmits<{ close: []; updated: [] }>()
const { t } = useI18n()
const page = ref<'overview' | 'management'>('overview')
const user = ref<AdminUser | null>(null)
const member = ref<CommunityMember | null>(null)
const loading = ref(false)
const loadError = ref('')
const saving = ref(false)
const action = ref<'unbind' | 'block' | 'unblock' | null>(null)
const actionError = ref('')
const success = ref('')
const refreshWarning = ref('')
let generation = 0

async function loadDetails() {
  const userId = props.userId
  const current = ++generation
  user.value = null
  member.value = null
  loadError.value = ''
  refreshWarning.value = ''
  if (userId === null) { loading.value = false; return }
  loading.value = true
  try {
    const [account, membership] = await Promise.all([getById(userId), communityAPI.member(userId)])
    if (current !== generation) return
    user.value = account
    member.value = membership
  } catch (cause) {
    if (current === generation) loadError.value = supportError(cause, t('community.members.historyFailed'))
  } finally {
    if (current === generation) loading.value = false
  }
}

function close() {
  if (!saving.value) emit('close')
}

function showOverview() {
  page.value = 'overview'
  action.value = null
  actionError.value = ''
}

function selectAction(value: 'unbind' | 'block' | 'unblock') {
  action.value = value
  actionError.value = ''
  success.value = ''
}

async function saveAction() {
  if (!member.value || !action.value || saving.value) return
  const current = generation
  const userId = member.value.user_id
  const selected = action.value
  saving.value = true
  actionError.value = ''
  refreshWarning.value = ''
  try {
    if (selected === 'unbind') {
      await communityAPI.unbindMember(userId)
      if (current !== generation) return
      // 解绑不改变黑名单权限，立即清除失效的身份和邀请展示。
      member.value = { ...member.value!, telegram_user_id: undefined, telegram_name: '', telegram_username: '', joined_at: undefined, invite_expires_at: undefined, status: 'not_joined' }
    } else {
      const result = await communityAPI.blockMember(userId, selected === 'block')
      if (current !== generation) return
      member.value = { ...member.value!, join_blocked: result.join_blocked }
    }
    action.value = null
    success.value = t('community.members.' + selected + 'Success')
    emit('updated')
    // 待入群身份可能被服务端清除；操作成功后以服务端实际绑定状态为准。
    try {
      const refreshed = await communityAPI.member(userId)
      if (current === generation) member.value = refreshed
    } catch {
      if (current === generation) refreshWarning.value = t('community.members.refreshAfterActionFailed')
    }
  } catch (cause) {
    if (current !== generation) return
    actionError.value = supportError(cause, t('community.members.actionFailed'))
    // 移出群组失败时，服务端可能已保存禁入；重新读取真实状态并保留重试入口。
    try {
      const refreshed = await communityAPI.member(userId)
      if (current === generation) member.value = refreshed
    } catch { /* 保留已显示的操作错误，允许重试。 */ }
    if (current === generation) emit('updated')
  } finally {
    if (current === generation) saving.value = false
  }
}

watch(() => [props.userId, props.initialPage] as const, () => {
  page.value = props.initialPage
  action.value = null
  actionError.value = ''
  success.value = ''
  refreshWarning.value = ''
  saving.value = false
  void loadDetails()
}, { immediate: true })
onBeforeUnmount(() => { generation++ })
</script>
