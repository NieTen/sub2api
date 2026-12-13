<template>
  <section ref="sectionRef" class="card" data-testid="home-models-editor" aria-labelledby="home-models-title" :aria-busy="loading || saving || syncing">
    <div class="border-b border-gray-100 px-6 py-4 dark:border-dark-700">
      <h2 id="home-models-title" class="text-lg font-semibold text-gray-900 dark:text-white">首页模型与价格</h2>
      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
        首页只展示此处保存的模型，并按列表顺序排列。输入模型名称后自动补全系统价格，所有价格均可手动修改。
      </p>
      <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">
        此处配置首页展示价格；实际调用费用以渠道和分组计费设置为准。
      </p>
    </div>

    <div class="space-y-4 p-6">
      <p v-if="loading" role="status" class="text-sm text-gray-500 dark:text-gray-400">正在加载首页模型…</p>
      <div v-else-if="!loaded" class="space-y-3">
        <p role="alert" class="text-sm text-red-600 dark:text-red-400">{{ loadError }}</p>
        <button type="button" class="btn btn-secondary btn-sm" data-testid="retry-load" @click="loadModels">重新加载</button>
      </div>

      <template v-else>
        <div class="flex flex-wrap items-center justify-between gap-3">
          <p class="text-sm text-gray-500 dark:text-gray-400">共 {{ drafts.length }} 个模型，最多 {{ maxModels }} 个</p>
          <div class="flex flex-wrap gap-2">
            <button type="button" class="btn btn-secondary btn-sm" :disabled="saving || syncing || drafts.length === 0" data-testid="sync-prices" @click="syncPrices">{{ syncing ? '正在同步…' : '一键同步价格' }}</button>
            <button type="button" class="btn btn-secondary btn-sm" :disabled="saving || syncing || drafts.length >= maxModels" data-testid="add-text" @click="addModel('text')">添加文本模型</button>
            <button type="button" class="btn btn-secondary btn-sm" :disabled="saving || syncing || drafts.length >= maxModels" data-testid="add-image" @click="addModel('image')">添加图片模型</button>
          </div>
        </div>

        <div class="space-y-1 text-xs leading-5 text-gray-500 dark:text-gray-400">
          <p>按住模型行左侧拖动可调整首页展示顺序，也可使用置顶、上移、下移按钮。点击“编辑”修改名称、厂商和价格，点击“同步”用系统官方报价更新该模型的价格。</p>
          <p>文本模型价格单位为 USD / 百万 tokens，图片模型价格单位为 USD / 张。自动补全只填写空价格；同步会更新有系统报价的价格。未匹配的模型和系统未提供的价格保留手填值，保存后生效。</p>
        </div>

        <p v-if="drafts.length === 0" class="rounded-lg border border-dashed border-gray-300 px-4 py-8 text-center text-sm text-gray-500 dark:border-dark-600 dark:text-gray-400">
          暂无模型，请添加需要展示的模型。未配置或保存空列表时，首页不展示模型卡片。
        </p>

        <datalist :id="vendorListId">
          <option v-for="vendor in vendorSuggestions" :key="vendor" :value="vendor" />
        </datalist>

        <VueDraggable
          v-model="drafts"
          :animation="150"
          :disabled="saving || syncing"
          handle=".home-model-drag-handle"
          ghost-class="home-model-drag-ghost"
          class="space-y-2"
          data-testid="model-list"
          @end="clearFeedback"
        >
          <fieldset
            v-for="(draft, index) in drafts"
            :key="draft.key"
            :disabled="saving || syncing"
            class="min-w-0 rounded-lg border border-gray-200 bg-white transition-shadow hover:shadow-sm dark:border-dark-600 dark:bg-dark-800"
            :class="{ 'ring-1 ring-primary-200 dark:ring-primary-800': isEditing(draft) }"
            data-testid="model-row"
          >
            <legend class="sr-only">第 {{ index + 1 }} 个模型：{{ displayName(draft) }}</legend>
            <div class="flex flex-wrap items-center gap-x-3 gap-y-2 px-3 py-2.5">
              <div
                class="home-model-drag-handle flex min-w-0 flex-1 cursor-grab select-none items-center gap-3 active:cursor-grabbing"
                title="按住拖动调整顺序"
                data-testid="drag-handle"
              >
                <svg class="h-4 w-4 flex-shrink-0 text-gray-300 dark:text-dark-500" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
                  <path d="M7 3a1.5 1.5 0 1 0 0 3 1.5 1.5 0 0 0 0-3zM13 3a1.5 1.5 0 1 0 0 3 1.5 1.5 0 0 0 0-3zM7 8.5a1.5 1.5 0 1 0 0 3 1.5 1.5 0 0 0 0-3zM13 8.5a1.5 1.5 0 1 0 0 3 1.5 1.5 0 0 0 0-3zM7 14a1.5 1.5 0 1 0 0 3 1.5 1.5 0 0 0 0-3zM13 14a1.5 1.5 0 1 0 0 3 1.5 1.5 0 0 0 0-3z" />
                </svg>
                <span class="w-6 flex-shrink-0 text-right text-xs tabular-nums text-gray-400 dark:text-gray-500">{{ index + 1 }}</span>
                <span
                  class="min-w-0 truncate font-mono text-sm font-medium"
                  :class="draft.name.trim() ? 'text-gray-900 dark:text-white' : 'italic text-gray-400 dark:text-gray-500'"
                  :title="draft.name.trim() || undefined"
                  data-testid="model-name"
                >{{ displayName(draft) }}</span>
                <span class="badge badge-gray flex-shrink-0" data-testid="model-vendor">{{ draft.vendor.trim() || '未填写厂商' }}</span>
                <span class="badge flex-shrink-0" :class="draft.type === 'text' ? 'badge-primary' : 'badge-purple'" data-testid="model-type">
                  {{ draft.type === 'text' ? '文本模型' : '图片模型' }}
                </span>
              </div>

              <div class="flex flex-shrink-0 flex-wrap items-center gap-1.5">
                <button
                  type="button"
                  class="btn btn-secondary btn-sm"
                  :aria-expanded="isEditing(draft)"
                  :aria-controls="editorId(draft)"
                  :aria-label="`${isEditing(draft) ? '收起' : '编辑'}第 ${index + 1} 个模型`"
                  data-testid="edit-model"
                  @click="toggleEditing(draft)"
                >{{ isEditing(draft) ? '收起' : '编辑' }}</button>
                <button
                  type="button"
                  class="btn btn-secondary btn-sm"
                  :disabled="saving || syncing || draft.priceLoading || !draft.name.trim()"
                  :title="draft.name.trim() ? '用系统官方报价覆盖该模型当前价格' : '请先填写模型名称'"
                  :aria-label="`同步第 ${index + 1} 个模型的官方价格`"
                  data-testid="sync-model"
                  @click="syncModel(draft)"
                >{{ draft.priceLoading ? '同步中…' : '同步' }}</button>
                <span class="mx-0.5 h-5 w-px bg-gray-200 dark:bg-dark-600" aria-hidden="true"></span>
                <button
                  type="button"
                  class="btn btn-secondary btn-sm px-2"
                  :disabled="index === 0 || saving || syncing"
                  title="置顶"
                  :aria-label="`置顶第 ${index + 1} 个模型`"
                  data-testid="move-top"
                  @click="moveModelToTop(index)"
                >
                  <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M5 4h14M12 20V9m0 0l-5 5m5-5l5 5" />
                  </svg>
                </button>
                <button
                  type="button"
                  class="btn btn-secondary btn-sm px-2"
                  :disabled="index === 0 || saving || syncing"
                  title="上移"
                  :aria-label="`上移第 ${index + 1} 个模型`"
                  data-testid="move-up"
                  @click="moveModel(index, -1)"
                >
                  <Icon name="arrowUp" size="sm" aria-hidden="true" />
                </button>
                <button
                  type="button"
                  class="btn btn-secondary btn-sm px-2"
                  :disabled="index === drafts.length - 1 || saving || syncing"
                  title="下移"
                  :aria-label="`下移第 ${index + 1} 个模型`"
                  data-testid="move-down"
                  @click="moveModel(index, 1)"
                >
                  <Icon name="arrowDown" size="sm" aria-hidden="true" />
                </button>
                <span class="mx-0.5 h-5 w-px bg-gray-200 dark:bg-dark-600" aria-hidden="true"></span>
                <button
                  type="button"
                  class="btn btn-secondary btn-sm text-red-600 dark:text-red-400"
                  :disabled="saving || syncing"
                  :aria-label="`删除第 ${index + 1} 个模型`"
                  data-testid="remove-model"
                  @click="removeModel(index)"
                >删除</button>
              </div>
            </div>

            <div v-if="isEditing(draft)" :id="editorId(draft)" class="border-t border-gray-100 px-4 pb-4 pt-3 dark:border-dark-700" data-testid="model-editor">
              <p class="mb-3 text-xs text-gray-500 dark:text-gray-400">
                {{ draft.type === 'text' ? '价格单位：USD / 百万 tokens；缓存输入和 Flex 输入可留空。' : '价格单位：USD / 张；按输出分辨率配置。' }}
              </p>
              <div class="grid grid-cols-1 gap-4 md:grid-cols-2" @input="successMessage = ''">
                <label class="block text-sm text-gray-700 dark:text-gray-300">
                  <span class="mb-2 block font-medium">模型名称 <span aria-hidden="true">*</span></span>
                  <input v-model="draft.name" type="text" maxlength="200" required class="input font-mono" data-field="name" placeholder="例如 gpt-5.4" @input="invalidatePriceRequest(draft)" @change="fillDefaultPrices(draft)" @keydown.enter.prevent.stop="saveModels" />
                </label>
                <label class="block text-sm text-gray-700 dark:text-gray-300">
                  <span class="mb-2 block font-medium">厂商 <span aria-hidden="true">*</span></span>
                  <input v-model="draft.vendor" type="text" maxlength="40" required :list="vendorListId" class="input" data-field="vendor" placeholder="选择或输入厂商名称" @keydown.enter.prevent.stop="saveModels" />
                </label>
                <label v-for="field in priceFields(draft.type)" :key="field.key" class="block text-sm text-gray-700 dark:text-gray-300">
                  <span class="mb-2 block font-medium">{{ field.label }} <span v-if="field.required" aria-hidden="true">*</span></span>
                  <input
                    v-model="draft.prices[field.key]"
                    type="number"
                    min="0"
                    step="any"
                    :required="field.required"
                    class="input"
                    :data-field="field.key"
                    :placeholder="field.required ? '请输入非负价格' : '留空表示未配置'"
                    @keydown.enter.prevent.stop="saveModels"
                  />
                </label>
              </div>
            </div>

            <p
              v-if="draft.priceLoading || draft.priceStatus"
              class="border-t border-gray-100 px-4 py-2 text-xs leading-5 text-gray-500 dark:border-dark-700 dark:text-gray-400"
              data-testid="price-status"
              aria-live="polite"
            >
              {{ draft.priceLoading ? '正在获取系统价格…' : draft.priceStatus }}
            </p>
          </fieldset>
        </VueDraggable>

        <p v-if="saveError" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ saveError }}</p>
        <p v-if="successMessage" role="status" class="text-sm text-green-600 dark:text-green-400">{{ successMessage }}</p>
      </template>

      <div class="flex flex-wrap items-center justify-between gap-3 border-t border-gray-100 pt-4 dark:border-dark-700">
        <p class="text-xs text-gray-500 dark:text-gray-400">此区域独立保存。调整后点击“保存模型价格”即可生效。</p>
        <button type="button" class="btn btn-primary" :disabled="!loaded || loading || saving || syncing" data-testid="save-models" @click="saveModels">
          {{ saving ? '正在保存…' : '保存模型价格' }}
        </button>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref, useId } from 'vue'
import { VueDraggable } from 'vue-draggable-plus'
import Icon from '@/components/icons/Icon.vue'
import { getHomeModels, getHomeModelSystemPrices, saveHomeModels, type HomeModel, type HomeModelPriceQuery, type HomeModelSystemPrice } from '@/api/admin/homeModels'
import { extractApiErrorMessage } from '@/utils/apiError'
import { normalizeHomeModelPrice } from '@/utils/homeModelPrice'

type PriceKey = 'input' | 'output' | 'cachedInput' | 'flexInput' | '1K' | '2K' | '4K'
interface PriceField {
  key: PriceKey
  label: string
  required: boolean
}
interface HomeModelDraft {
  key: number
  name: string
  vendor: string
  type: HomeModel['type']
  prices: Record<PriceKey, string | number>
  priceLoading: boolean
  priceStatus: string
}

/** 带行号的校验错误，保存失败时据此自动展开出错的模型。 */
class HomeModelValidationError extends Error {
  index: number
  constructor(message: string, index: number) {
    super(message)
    this.index = index
  }
}

const maxModels = 500
const vendorSuggestions = ['OpenAI', 'ANTHROPIC', 'GEMINI', 'GROK']
const textPriceFields: PriceField[] = [
  { key: 'input', label: '输入价格', required: true },
  { key: 'output', label: '输出价格', required: true },
  { key: 'cachedInput', label: '缓存输入价格', required: false },
  { key: 'flexInput', label: 'Flex 输入价格', required: false },
]
const imagePriceFields: PriceField[] = [
  { key: '1K', label: '1K 价格', required: true },
  { key: '2K', label: '2K 价格', required: true },
  { key: '4K', label: '4K 价格', required: true },
]
// 设置页可能同时挂载多个编辑器实例，DOM id 需带实例前缀避免冲突。
const instanceId = useId()
const vendorListId = `${instanceId}-home-model-vendors`
const sectionRef = ref<HTMLElement | null>(null)
const drafts = ref<HomeModelDraft[]>([])
const editingKeys = ref(new Set<number>())
const loading = ref(false)
const loaded = ref(false)
const saving = ref(false)
const syncing = ref(false)
const loadError = ref('')
const saveError = ref('')
const successMessage = ref('')
let nextKey = 0
let disposed = false
const priceRequestVersions = new Map<number, number>()
const pendingPriceRequests = new Map<number, Promise<void>>()

function priceFields(type: HomeModel['type']): PriceField[] {
  return type === 'text' ? textPriceFields : imagePriceFields
}

function displayName(draft: HomeModelDraft): string {
  return draft.name.trim() || '未命名模型'
}

function editorId(draft: HomeModelDraft): string {
  return `${instanceId}-home-model-editor-${draft.key}`
}

function isEditing(draft: HomeModelDraft): boolean {
  return editingKeys.value.has(draft.key)
}

function toggleEditing(draft: HomeModelDraft) {
  if (editingKeys.value.has(draft.key)) editingKeys.value.delete(draft.key)
  else editingKeys.value.add(draft.key)
}

/** 展开指定模型的编辑区，并可选地聚焦某个字段（新增模型或校验失败时使用）。 */
function openEditor(draft: HomeModelDraft, focusField?: string) {
  editingKeys.value.add(draft.key)
  if (!focusField) return
  void nextTick(() => {
    const input = sectionRef.value?.querySelector<HTMLInputElement>(`[id="${editorId(draft)}"] [data-field="${focusField}"]`)
    if (!input) return
    input.scrollIntoView?.({ block: 'center', behavior: 'smooth' })
    input.focus({ preventScroll: true })
  })
}

function emptyDraft(type: HomeModel['type']): HomeModelDraft {
  return {
    key: nextKey++, name: '', vendor: 'OpenAI', type,
    prices: { input: '', output: '', cachedInput: '', flexInput: '', '1K': '', '2K': '', '4K': '' },
    priceLoading: false,
    priceStatus: '',
  }
}

function toDraft(model: HomeModel): HomeModelDraft {
  const draft = emptyDraft(model.type)
  draft.name = model.name
  draft.vendor = model.vendor
  if (model.type === 'text') {
    draft.prices.input = normalizeHomeModelPrice(model.input)
    draft.prices.output = normalizeHomeModelPrice(model.output)
    draft.prices.cachedInput = model.cachedInput == null ? '' : normalizeHomeModelPrice(model.cachedInput)
    draft.prices.flexInput = model.flexInput == null ? '' : normalizeHomeModelPrice(model.flexInput)
  } else {
    for (const size of ['1K', '2K', '4K'] as const) draft.prices[size] = normalizeHomeModelPrice(model.resolutionPrices[size])
  }
  return draft
}

async function loadModels() {
  if (loading.value || saving.value || syncing.value) return
  loading.value = true
  loaded.value = false
  loadError.value = ''
  try {
    const models = await getHomeModels()
    if (!Array.isArray(models)) throw new Error('首页模型数据格式异常，请重试。')
    drafts.value = models.map(toDraft)
    editingKeys.value = new Set()
    loaded.value = true
  } catch (error) {
    loadError.value = extractApiErrorMessage(error, '首页模型加载失败，请重试。')
  } finally {
    loading.value = false
  }
}

function clearFeedback() {
  saveError.value = ''
  successMessage.value = ''
}

function addModel(type: HomeModel['type']) {
  if (!loaded.value || saving.value || syncing.value || drafts.value.length >= maxModels) return
  const draft = emptyDraft(type)
  drafts.value.push(draft)
  // 新增模型直接展开编辑区并聚焦名称，填写后可再置顶或拖动到目标位置。
  openEditor(draft, 'name')
  clearFeedback()
}

function moveModel(index: number, offset: number) {
  const target = index + offset
  if (saving.value || syncing.value || target < 0 || target >= drafts.value.length) return
  const [draft] = drafts.value.splice(index, 1)
  drafts.value.splice(target, 0, draft)
  clearFeedback()
}

function moveModelToTop(index: number) {
  moveModel(index, -index)
}

function removeModel(index: number) {
  if (saving.value || syncing.value) return
  const draft = drafts.value[index]
  if (draft) {
    invalidatePriceRequest(draft)
    editingKeys.value.delete(draft.key)
  }
  drafts.value.splice(index, 1)
  clearFeedback()
}

function invalidatePriceRequest(draft: HomeModelDraft) {
  priceRequestVersions.set(draft.key, (priceRequestVersions.get(draft.key) ?? 0) + 1)
  pendingPriceRequests.delete(draft.key)
  draft.priceLoading = false
  draft.priceStatus = ''
}

function systemPrices(result: HomeModelSystemPrice): Partial<Record<PriceKey, number | null>> {
  return result.type === 'text'
    ? { input: result.input, output: result.output, cachedInput: result.cachedInput, flexInput: result.flexInput }
    : { ...result.resolutionPrices }
}

async function querySystemPrices(queries: HomeModelPriceQuery[]): Promise<HomeModelSystemPrice[]> {
  const results = await getHomeModelSystemPrices(queries)
  if (!Array.isArray(results) || results.length !== queries.length || results.some((result, index) => {
    const query = queries[index]
    if (!result || result.name !== query.name || result.type !== query.type || typeof result.found !== 'boolean') return true
    if (!result.found) return false
    const values = systemPrices(result)
    return priceFields(query.type).some(field => {
      const value = values[field.key]
      return value == null ? field.required : typeof value !== 'number' || !Number.isFinite(value) || value < 0
    })
  })) throw new Error('系统价格响应格式异常，原有价格已保留。')
  return results
}

function applySystemPrices(draft: HomeModelDraft, result: HomeModelSystemPrice, overwrite: boolean) {
  if (!result.found) {
    draft.priceStatus = `${result.reason || '未找到该模型的系统报价'}；原有价格已保留，可手动填写。`
    return
  }
  const values = systemPrices(result)
  const unavailable: string[] = []
  let filled = 0
  for (const field of priceFields(draft.type)) {
    const value = values[field.key]
    if (value == null) {
      unavailable.push(field.label)
    } else if (overwrite || String(draft.prices[field.key]).trim() === '') {
      draft.prices[field.key] = normalizeHomeModelPrice(value)
      filled++
    }
  }
  draft.priceStatus = overwrite ? '已同步系统价格，可继续手动修改。' : filled ? '已补全系统价格，手动填写的价格已保留。' : '已保留手动填写的价格。'
  if (unavailable.length) draft.priceStatus += ` 系统未提供${unavailable.join('、')}，保留手填值。`
}

/**
 * 查询单个模型的系统价格。overwrite=false 只补空价格（名称确认后的自动补全），
 * overwrite=true 覆盖已有价格（行内“同步”按钮）。
 */
function requestSystemPrices(draft: HomeModelDraft, overwrite: boolean): Promise<void> {
  if (!loaded.value || saving.value || syncing.value || disposed) return Promise.resolve()
  const name = draft.name.trim()
  if (!name || Array.from(name).length > 200) return Promise.resolve()
  invalidatePriceRequest(draft)
  const version = priceRequestVersions.get(draft.key)
  draft.priceLoading = true
  const current = () => !disposed && !syncing.value && drafts.value.some(row => row.key === draft.key) && draft.name.trim() === name && priceRequestVersions.get(draft.key) === version
  const request = querySystemPrices([{ name, type: draft.type }]).then(results => {
    // 请求完成时再次检查空值，避免覆盖请求期间输入的手动价格或已改名的模型。
    if (current()) applySystemPrices(draft, results[0], overwrite)
  }).catch(error => {
    if (current()) draft.priceStatus = extractApiErrorMessage(error, '系统价格获取失败，原有价格已保留，可手动填写。')
  }).finally(() => {
    if (current()) draft.priceLoading = false
    if (pendingPriceRequests.get(draft.key) === request) pendingPriceRequests.delete(draft.key)
  })
  pendingPriceRequests.set(draft.key, request)
  return request
}

function fillDefaultPrices(draft: HomeModelDraft): Promise<void> {
  return requestSystemPrices(draft, false)
}

function syncModel(draft: HomeModelDraft): Promise<void> {
  if (!draft.name.trim()) return Promise.resolve()
  clearFeedback()
  return requestSystemPrices(draft, true)
}

async function syncPrices() {
  if (!loaded.value || loading.value || saving.value || syncing.value || disposed) return
  clearFeedback()
  const rows = drafts.value.filter(draft => draft.name.trim() && Array.from(draft.name.trim()).length <= 200)
  if (!rows.length) {
    saveError.value = '请先填写需要同步的模型名称。'
    return
  }
  syncing.value = true
  drafts.value.forEach(invalidatePriceRequest)
  try {
    const results = await querySystemPrices(rows.map(draft => ({ name: draft.name.trim(), type: draft.type })))
    if (disposed) return
    rows.forEach((draft, index) => applySystemPrices(draft, results[index], true))
    const matched = results.filter(result => result.found).length
    const skipped = drafts.value.length - matched
    successMessage.value = `已同步 ${matched} 个模型${skipped ? `，${skipped} 个模型未匹配或名称未填写，原有价格已保留` : ''}。请点击“保存模型价格”后生效。`
  } catch (error) {
    if (!disposed) saveError.value = extractApiErrorMessage(error, '系统价格同步失败，原有价格已保留，请重试。')
  } finally {
    syncing.value = false
  }
}

function serializeModels(): HomeModel[] {
  if (drafts.value.length > maxModels) throw new Error(`最多配置 ${maxModels} 个模型。`)
  const seen = new Set<string>()
  return drafts.value.map((draft, index) => {
    const fail = (message: string): never => {
      throw new HomeModelValidationError(`第 ${index + 1} 个模型：${message}`, index)
    }
    const name = draft.name.trim()
    const vendor = draft.vendor.trim()
    if (!name || Array.from(name).length > 200) fail('模型名称必填，且不能超过 200 个字符。')
    if (!vendor || Array.from(vendor).length > 40) fail('厂商必填，且不能超过 40 个字符。')
    const duplicateKey = JSON.stringify([name, draft.type])
    if (seen.has(duplicateKey)) fail(`同类型中存在重复的模型名称“${name}”。`)
    seen.add(duplicateKey)

    const prices: Partial<Record<PriceKey, number | null>> = {}
    for (const field of priceFields(draft.type)) {
      const raw = String(draft.prices[field.key]).trim()
      if (raw === '') {
        if (field.required) fail(`${field.label}必填。`)
        prices[field.key] = null
      } else {
        const value = Number(raw)
        if (!Number.isFinite(value) || value < 0) fail(`${field.label}必须是大于或等于 0 的有效数字。`)
        prices[field.key] = value
      }
    }
    if (draft.type === 'text') {
      return { name, vendor, type: 'text', input: prices.input!, output: prices.output!, cachedInput: prices.cachedInput ?? null, flexInput: prices.flexInput ?? null }
    }
    return { name, vendor, type: 'image', resolutionPrices: { '1K': prices['1K']!, '2K': prices['2K']!, '4K': prices['4K']! } }
  })
}

async function saveModels() {
  // 初次加载成功前不允许保存，避免请求失败时用空列表覆盖已有配置。
  if (!loaded.value || loading.value || saving.value || syncing.value || disposed) return
  clearFeedback()
  // 点击保存会触发输入框 change；等待自动补全完成后再校验与保存。
  for (const draft of drafts.value) {
    if (!pendingPriceRequests.has(draft.key) && priceFields(draft.type).some(field => field.required && String(draft.prices[field.key]).trim() === '')) {
      void fillDefaultPrices(draft)
    }
  }
  saving.value = true
  await Promise.all([...pendingPriceRequests.values()])
  if (disposed) return
  let models: HomeModel[]
  try {
    models = serializeModels()
  } catch (error) {
    saveError.value = extractApiErrorMessage(error, '请检查模型名称和价格。')
    saving.value = false
    // 折叠状态下看不到出错字段，自动展开对应模型便于修改。
    const invalid = error instanceof HomeModelValidationError ? drafts.value[error.index] : undefined
    if (invalid) openEditor(invalid)
    return
  }
  try {
    const saved = await saveHomeModels(models)
    if (!Array.isArray(saved)) throw new Error('保存响应格式异常，请重新保存。')
    drafts.value = saved.map(toDraft)
    editingKeys.value = new Set()
    successMessage.value = '模型价格已保存，刷新首页即可查看。'
  } catch (error) {
    saveError.value = extractApiErrorMessage(error, '模型价格保存失败，请重试。')
  } finally {
    saving.value = false
  }
}

onMounted(loadModels)
onBeforeUnmount(() => {
  disposed = true
  pendingPriceRequests.clear()
  priceRequestVersions.clear()
})
</script>

<style scoped>
.home-model-drag-ghost {
  opacity: 0.5;
  border-style: dashed;
}
</style>
