<template>
  <BaseDialog :show="identity !== null" :title="t(page === 'overview' ? 'community.members.detail' : 'community.members.manageUser')" :close-on-escape="!unbinding && !saving" :show-close-button="!unbinding && !saving" trap-focus @close="$emit('close')">
    <div v-if="identity" class="space-y-5">
      <div class="flex flex-wrap items-center gap-3 rounded-xl border border-primary-100 bg-primary-50/60 p-4 dark:border-primary-900/40 dark:bg-primary-900/10">
        <CommunityAvatar :telegram-id="identity.telegram_user_id" :name="identity.telegram_name" @select="load" />
        <div class="min-w-0 flex-1"><p class="break-words font-semibold [overflow-wrap:anywhere]">{{ detail?.telegram_name || identity.telegram_name || t('community.chat.unknownSender') }}</p><p v-if="detail?.telegram_username || identity.telegram_username" class="mt-1 break-all text-sm text-gray-500 dark:text-dark-300">{{ '@' + (detail?.telegram_username || identity.telegram_username).replace(/^@/, '') }}</p><span v-if="detail?.is_bot || identity.is_bot" class="badge badge-gray mt-1">{{ t('community.members.botAccount') }}</span></div>
        <button v-if="identity.telegram_user_id" type="button" class="btn btn-secondary btn-sm gap-2" :disabled="loading || unbinding || saving" data-test="refresh-member-detail" @click="load"><Icon name="refresh" size="sm" :class="loading ? 'animate-spin' : ''" aria-hidden="true" />{{ t(loading ? 'community.refreshing' : 'community.refresh') }}</button>
      </div>
      <button v-if="page === 'management'" type="button" data-test="back-to-user" class="flex min-h-10 items-center gap-1 rounded text-sm text-primary-600 hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 dark:text-primary-400" :disabled="unbinding || saving" @click="showOverview"><Icon name="arrowLeft" size="sm" />{{ t('community.members.backToUser') }}</button>
      <p v-if="loading" role="status" class="text-sm text-gray-500 dark:text-dark-300">{{ t('common.loading') }}</p>
      <p v-if="error" role="alert" class="rounded-lg bg-red-50 p-3 text-sm text-red-700 dark:bg-red-900/20 dark:text-red-300">{{ error }}</p>
      <dl class="grid gap-x-6 gap-y-5 rounded-xl border border-gray-200 p-4 text-sm sm:grid-cols-2 dark:border-dark-700">
        <div><dt class="text-xs text-gray-500 dark:text-dark-300">{{ t('community.telegramId') }}</dt><dd class="mt-1 font-mono">{{ identity.telegram_user_id || '—' }}</dd></div>
        <div><dt class="text-xs text-gray-500 dark:text-dark-300">{{ t('community.members.membershipStatus') }}</dt><dd class="mt-1"><span v-if="isBanned || member" :class="['badge', isBanned ? 'badge-danger' : member?.status === 'joined' ? 'badge-success' : 'badge-gray']">{{ t('community.members.' + (isBanned ? 'banned' : member?.status)) }}</span><span v-else>{{ t('community.members.notBound') }}</span></dd></div>
        <template v-if="member">
          <div class="sm:col-span-2"><dt class="text-xs text-gray-500 dark:text-dark-300">{{ t('community.members.siteIdentity') }}</dt><dd class="mt-1 break-all">{{ member.email }}<span class="mt-1 block text-xs text-gray-500 dark:text-dark-300">#{{ member.user_id }} · {{ member.username || '—' }}</span></dd></div>
          <div><dt class="text-xs text-gray-500 dark:text-dark-300">{{ t('community.members.userStatus') }}</dt><dd class="mt-1">{{ t('community.members.' + member.user_status) }}</dd></div>
          <div><dt class="text-xs text-gray-500 dark:text-dark-300">{{ t('community.members.joinedAt') }}</dt><dd class="mt-1">{{ member.joined_at ? new Date(member.joined_at).toLocaleString(locale) : '—' }}</dd></div>
        </template>
      </dl>
      <p v-if="isBanned" class="rounded-lg bg-red-50 p-3 text-sm leading-6 text-red-700 dark:bg-red-900/20 dark:text-red-300">{{ t('community.members.bannedHint') }}</p>
      <p v-else-if="member?.status === 'left'" class="text-sm text-gray-500 dark:text-dark-300">{{ t('community.leftHint') }}</p>
      <p v-if="!identity.telegram_user_id" class="text-sm text-gray-500 dark:text-dark-300">{{ t(identity.sender_kind === 'chat' ? 'community.chat.anonymousHint' : 'community.members.notBound') }}</p>

      <template v-if="page === 'overview'">
        <div v-if="member" class="space-y-2">
          <button type="button" data-test="manage-user" class="btn btn-secondary flex w-full items-center justify-between gap-3" @click="page = 'management'">
            <span>{{ t('community.members.manageUser') }}</span><Icon name="chevronRight" size="sm" />
          </button>
          <router-link :to="{ path: '/admin/usage', query: { user_id: String(member.user_id) } }" data-test="view-user-usage" class="btn btn-secondary flex w-full items-center justify-between gap-3 text-primary-600 dark:text-primary-400" @click="emit('close')">
            <span>{{ t('community.members.viewUsage') }}</span><Icon name="arrowRight" size="sm" />
          </router-link>
          <p v-if="userLoadError" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ userLoadError }}</p>
          <UserRechargeHistory v-if="user" :user="user" />
          <p v-else-if="userLoading" role="status" class="py-3 text-center text-sm text-gray-500">{{ t('common.loading') }}</p>
        </div>
      </template>

      <template v-else>
      <section v-if="member && !loading && !error && page === 'management'" class="space-y-3 rounded-xl border border-red-200 bg-red-50/30 p-4 dark:border-red-900/50 dark:bg-red-900/5">
        <div>
          <h4 class="flex items-center gap-2 text-sm font-semibold text-red-700 dark:text-red-300"><Icon name="exclamationTriangle" size="sm" aria-hidden="true" />{{ t('community.members.unbindTitle') }}</h4>
          <p class="mt-1 text-sm leading-6 text-gray-500 dark:text-dark-300">{{ t('community.members.unbindHint') }}</p>
        </div>
        <button type="button" data-test="unbind-user" class="btn btn-danger" :disabled="unbinding || saving || !member.telegram_user_id" @click="selectAction('unbind')">{{ t('community.members.unbind') }}</button>
      </section>
      <section v-if="member && !loading && !error" class="space-y-3 rounded-xl border border-gray-200 p-4 dark:border-dark-700" :aria-busy="saving">
        <div>
          <h4 class="text-sm font-semibold">{{ t('community.members.blacklist') }}</h4>
          <p class="mt-1 text-sm leading-6 text-gray-500 dark:text-dark-300">{{ t('community.members.blacklistHint') }}</p>
        </div>
        <div class="flex flex-wrap gap-2">
          <button v-if="!member.join_blocked" type="button" data-test="block-user" class="btn bg-red-600 text-white hover:bg-red-700" :disabled="saving || unbinding" @click="selectAction('block')">{{ t('community.members.blacklist') }}</button>
          <template v-else>
            <button type="button" data-test="unblock-user" class="btn btn-secondary" :disabled="saving || unbinding" @click="selectAction('unblock')">{{ t('community.members.unblacklist') }}</button>
            <button v-if="member.telegram_user_id" type="button" data-test="retry-remove-user" class="btn btn-secondary text-red-600 dark:text-red-400" :disabled="saving || unbinding" @click="selectAction('block')">{{ t('community.members.retryRemove') }}</button>
          </template>
        </div>
      </section>
      <div v-if="action" data-test="action-confirmation" class="space-y-3 rounded-lg border border-red-200 bg-red-50 p-4 dark:border-red-900/50 dark:bg-red-900/10">
        <p class="text-sm leading-6">{{ t('community.members.' + action + 'ConfirmDetail') }}</p>
        <p class="break-all text-sm font-medium">{{ member?.email }}</p>
        <p v-if="actionError" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ actionError }}</p>
        <div class="flex flex-wrap justify-end gap-2">
          <button type="button" class="btn btn-secondary" :disabled="saving || unbinding" @click="action = null; actionError = ''">{{ t('common.cancel') }}</button>
          <button type="button" data-test="confirm-member-action" class="btn bg-red-600 text-white hover:bg-red-700" :disabled="saving || unbinding" @click="saveAction">{{ t(saving || unbinding ? 'common.saving' : 'common.confirm') }}</button>
        </div>
      </div>
      <p v-if="actionSuccess" role="status" class="rounded-lg bg-green-50 p-3 text-sm text-green-700 dark:bg-green-900/20 dark:text-green-300">{{ actionSuccess }}</p>
      </template>
      <p v-if="success" role="status" class="rounded-lg bg-green-50 p-3 text-sm text-green-700 dark:bg-green-900/20 dark:text-green-300">{{ t('community.members.unbound') }}</p>
    </div>
    <template #footer><button type="button" class="btn btn-secondary min-w-24" :disabled="unbinding || saving" data-test="close-member-detail" @click="emit('close')">{{ t('common.close') }}</button></template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import UserRechargeHistory from '@/components/admin/user/UserRechargeHistory.vue'
import CommunityAvatar from './CommunityAvatar.vue'
import { communityAPI, type CommunityMember, type CommunityTelegramUser } from '@/api/community'
import { supportError } from '@/api/support'
import { getById } from '@/api/admin/users'
import type { AdminUser } from '@/types'

const props = defineProps<{ identity: (CommunityTelegramUser & { sender_kind?: string }) | null }>()
const emit = defineEmits<{ close: []; changed: [] }>()
const { t, locale } = useI18n()
const page = ref<'overview' | 'management'>('overview')
const detail = ref<CommunityTelegramUser | null>(null)
const user = ref<AdminUser | null>(null)
const loading = ref(false)
const error = ref('')
const userLoading = ref(false)
const userLoadError = ref('')
const unbinding = ref(false)
const success = ref(false)
const saving = ref(false)
const action = ref<'unbind' | 'block' | 'unblock' | null>(null)
const actionError = ref('')
const actionSuccess = ref('')
const member = computed<CommunityMember | null>(() => detail.value ? detail.value.member : (success.value ? null : props.identity?.member ?? null))
const isBanned = computed(() => (detail.value?.banned ?? props.identity?.banned) || member.value?.status === 'banned')
let generation = 0
let userGeneration = 0
async function load() {
  if (unbinding.value || saving.value) return
  const current = ++generation
  detail.value = null
  error.value = ''
  loading.value = false
  if (!props.identity?.telegram_user_id) return
  loading.value = true
  try { const result = await communityAPI.telegramUser(props.identity.telegram_user_id); if (current === generation) detail.value = result }
  catch (cause) { if (current === generation) error.value = supportError(cause, t('community.members.detailFailed')) }
  finally { if (current === generation) loading.value = false }
}
function showOverview() {
  page.value = 'overview'
  action.value = null
  actionError.value = ''
}

function selectAction(value: 'unbind' | 'block' | 'unblock') {
  action.value = value
  actionError.value = ''
  actionSuccess.value = ''
}

async function saveAction() {
  if (!member.value || !action.value || saving.value || unbinding.value) return
  const current = generation
  const userID = member.value.user_id
  const selectedAction = action.value
  actionError.value = ''
  actionSuccess.value = ''
  try {
    if (selectedAction === 'unbind') {
      unbinding.value = true
      await communityAPI.unbindMember(userID)
      if (current !== generation) return
      if (detail.value) detail.value = { ...detail.value, member: null }
      success.value = true
      actionSuccess.value = t('community.members.unbindSuccess')
    } else {
      saving.value = true
      const result = await communityAPI.blockMember(userID, selectedAction === 'block')
      if (current !== generation) return
      if (detail.value) {
        detail.value = { ...detail.value, member: { ...detail.value.member!, join_blocked: result.join_blocked } }
      }
      actionSuccess.value = t('community.members.' + selectedAction + 'Success')
      if (identityTelegramID.value) {
        const refreshed = await communityAPI.telegramUser(identityTelegramID.value)
        if (current === generation) detail.value = refreshed
      }
    }
    action.value = null
    emit('changed')
  } catch (cause) {
    if (current === generation) {
      actionError.value = supportError(cause, t('community.members.actionFailed'))
      if (identityTelegramID.value) {
        try {
          const refreshed = await communityAPI.telegramUser(identityTelegramID.value)
          if (current === generation) detail.value = refreshed
        } catch { /* 保留操作错误，允许用户重试。 */ }
      }
    }
  } finally {
    if (current === generation) { saving.value = false; unbinding.value = false }
  }
}

const identityTelegramID = computed(() => props.identity?.telegram_user_id || 0)

watch(() => member.value?.user_id, async userID => {
  const current = ++userGeneration
  user.value = null
  userLoadError.value = ''
  if (!userID) { userLoading.value = false; return }
  userLoading.value = true
  try {
    const account = await getById(userID)
    if (current === userGeneration) user.value = account
  } catch {
    if (current === userGeneration) userLoadError.value = t('community.members.historyFailed')
  } finally {
    if (current === userGeneration) userLoading.value = false
  }
}, { immediate: true })

watch(() => props.identity, () => { page.value = 'overview'; action.value = null; actionError.value = ''; actionSuccess.value = ''; unbinding.value = false; saving.value = false; success.value = false; void load() }, { immediate: true })
onBeforeUnmount(() => { generation++ })
</script>
