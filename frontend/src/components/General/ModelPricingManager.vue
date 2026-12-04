<template>
  <div class="pricing-manager">
    <!-- 未配置价格的可用渠道模型清单 -->
    <div class="manager-block">
      <div class="block-header">
        <div class="block-title-wrap">
          <span class="block-title">
            {{ $t('components.general.pricing.manager.unpricedTitle') }}
          </span>
          <span class="count-badge" :class="{ warn: unpricedModels.length > 0 }">
            {{ unpricedModels.length }}
          </span>
        </div>
        <div class="block-actions">
          <BaseButton
            size="sm"
            variant="outline"
            type="button"
            :disabled="loadingLists"
            @click="refresh"
          >
            {{ $t('components.general.pricing.manager.refresh') }}
          </BaseButton>
          <BaseButton
            size="sm"
            variant="outline"
            type="button"
            @click="openCreateModal"
          >
            {{ $t('components.general.pricing.manager.addCustom') }}
          </BaseButton>
        </div>
      </div>

      <div v-if="loadingLists && unpricedModels.length === 0" class="empty-hint">
        {{ $t('components.general.pricing.manager.loading') }}
      </div>
      <div v-else-if="unpricedModels.length === 0" class="empty-hint success-hint">
        {{ $t('components.general.pricing.manager.allPriced') }}
      </div>
      <div v-else class="item-list">
        <div v-for="item in unpricedModels" :key="item.model" class="item-row">
          <div class="item-main">
            <code class="model-code">{{ item.model }}</code>
            <div class="meta-badges">
              <span v-for="platform in item.platforms" :key="platform" class="meta-badge platform">
                {{ platform }}
              </span>
              <span v-for="provider in item.providers" :key="provider" class="meta-badge">
                {{ provider }}
              </span>
            </div>
          </div>
          <BaseButton
            size="sm"
            variant="outline"
            type="button"
            @click="openConfigureModal(item.model)"
          >
            {{ $t('components.general.pricing.manager.configure') }}
          </BaseButton>
        </div>
      </div>
    </div>

    <!-- 已自定义价格的模型清单 -->
    <div v-if="customPricings.length > 0" class="manager-block custom-block">
      <div class="block-header">
        <div class="block-title-wrap">
          <span class="block-title">
            {{ $t('components.general.pricing.manager.customTitle') }}
          </span>
          <span class="count-badge">{{ customPricings.length }}</span>
        </div>
      </div>
      <div class="item-list">
        <div v-for="item in customPricings" :key="item.model" class="item-row">
          <div class="item-main">
            <code class="model-code">{{ item.model }}</code>
            <span class="price-summary">
              {{ formatPriceSummary(item) }}
            </span>
          </div>
          <div class="row-actions">
            <BaseButton
              size="sm"
              variant="outline"
              type="button"
              @click="openEditCustomModal(item)"
            >
              {{ $t('components.general.pricing.manager.edit') }}
            </BaseButton>
            <BaseButton
              size="sm"
              variant="outline"
              type="button"
              :disabled="deletingModel === item.model"
              @click="handleDeleteCustom(item.model)"
            >
              {{ $t('components.general.pricing.manager.delete') }}
            </BaseButton>
          </div>
        </div>
      </div>
    </div>

    <!-- 配置/编辑模型价格弹窗 -->
    <BaseModal
      :open="modalOpen"
      :title="modalTitle"
      @close="closeModal"
    >
      <div class="pricing-modal-body">
        <form class="pricing-form" @submit.prevent="handleSave">
          <div class="form-row">
            <label class="field-label">
              {{ $t('components.general.pricing.modal.modelName') }}
            </label>
            <BaseInput
              v-model="form.model"
              type="text"
              :disabled="modelLocked"
              :placeholder="$t('components.general.pricing.modal.modelPlaceholder')"
            />
          </div>

          <p class="unit-note">
            {{ $t('components.general.pricing.modal.unitHint') }}
          </p>

          <div class="price-grid">
            <div class="form-row">
              <label class="field-label">
                {{ $t('components.general.pricing.modal.inputPrice') }}
              </label>
              <BaseInput
                v-model="form.inputPerMillion"
                type="text"
                inputmode="decimal"
                placeholder="3.0"
              />
            </div>
            <div class="form-row">
              <label class="field-label">
                {{ $t('components.general.pricing.modal.outputPrice') }}
              </label>
              <BaseInput
                v-model="form.outputPerMillion"
                type="text"
                inputmode="decimal"
                placeholder="15.0"
              />
            </div>
            <div class="form-row">
              <label class="field-label">
                {{ $t('components.general.pricing.modal.cacheWritePrice') }}
              </label>
              <BaseInput
                v-model="form.cacheWritePerMillion"
                type="text"
                inputmode="decimal"
                :placeholder="$t('components.general.pricing.modal.autoPlaceholder')"
              />
            </div>
            <div class="form-row">
              <label class="field-label">
                {{ $t('components.general.pricing.modal.cacheReadPrice') }}
              </label>
              <BaseInput
                v-model="form.cacheReadPerMillion"
                type="text"
                inputmode="decimal"
                :placeholder="$t('components.general.pricing.modal.autoPlaceholder')"
              />
            </div>
          </div>

          <div class="form-actions">
            <BaseButton size="sm" variant="outline" type="button" @click="closeModal">
              {{ $t('components.general.pricing.modal.cancel') }}
            </BaseButton>
            <BaseButton size="sm" type="submit" :disabled="saving">
              {{ saving ? $t('components.general.pricing.modal.saving') : $t('components.general.pricing.modal.save') }}
            </BaseButton>
          </div>
        </form>

        <!-- 参考配置抓取区域 -->
        <div class="reference-section">
          <div class="ref-tabs">
            <button
              type="button"
              class="ref-tab"
              :class="{ active: refTab === 'openrouter' }"
              @click="switchRefTab('openrouter')"
            >
              {{ $t('components.general.pricing.modal.tabOpenRouter') }}
            </button>
            <button
              type="button"
              class="ref-tab"
              :class="{ active: refTab === 'existing' }"
              @click="switchRefTab('existing')"
            >
              {{ $t('components.general.pricing.modal.tabExisting') }}
            </button>
          </div>

          <!-- OpenRouter 参考 -->
          <div v-if="refTab === 'openrouter'" class="ref-pane">
            <div class="ref-toolbar">
              <BaseInput
                v-model="openRouterQuery"
                type="text"
                class="ref-search"
                :placeholder="$t('components.general.pricing.modal.searchOpenRouter')"
              />
              <BaseButton
                size="sm"
                variant="outline"
                type="button"
                :disabled="loadingOpenRouter"
                @click="loadOpenRouter(true)"
              >
                {{
                  loadingOpenRouter
                    ? $t('components.general.pricing.modal.fetching')
                    : openRouterModels.length > 0
                      ? $t('components.general.pricing.modal.refreshOpenRouter')
                      : $t('components.general.pricing.modal.fetchOpenRouter')
                }}
              </BaseButton>
            </div>

            <div v-if="openRouterError" class="ref-empty error-text">
              {{ openRouterError }}
            </div>
            <div v-else-if="loadingOpenRouter && openRouterModels.length === 0" class="ref-empty">
              {{ $t('components.general.pricing.modal.fetching') }}
            </div>
            <div v-else-if="openRouterModels.length === 0" class="ref-empty">
              {{ $t('components.general.pricing.modal.openRouterHint') }}
            </div>
            <div v-else-if="filteredOpenRouterModels.length === 0" class="ref-empty">
              {{ $t('components.general.pricing.modal.noMatch') }}
            </div>
            <div v-else class="ref-list">
              <div v-for="item in filteredOpenRouterModels" :key="item.id" class="ref-item">
                <div class="ref-item-main">
                  <code class="ref-model-id">{{ item.id }}</code>
                  <span class="ref-price">{{ formatPriceSummary(item) }}</span>
                </div>
                <BaseButton
                  size="sm"
                  variant="outline"
                  type="button"
                  @click="fillFromReference(item)"
                >
                  {{ $t('components.general.pricing.modal.fillForm') }}
                </BaseButton>
              </div>
            </div>
          </div>

          <!-- 已有模型参考 -->
          <div v-else class="ref-pane">
            <div class="ref-toolbar">
              <BaseInput
                v-model="existingQuery"
                type="text"
                class="ref-search"
                :placeholder="$t('components.general.pricing.modal.searchExisting')"
              />
            </div>

            <div v-if="loadingExisting" class="ref-empty">
              {{ $t('components.general.pricing.manager.loading') }}
            </div>
            <div v-else-if="existingOptions.length === 0" class="ref-empty">
              {{ $t('components.general.pricing.modal.noMatch') }}
            </div>
            <div v-else class="ref-list">
              <div v-for="item in existingOptions" :key="item.model" class="ref-item">
                <div class="ref-item-main">
                  <div class="ref-id-row">
                    <code class="ref-model-id">{{ item.model }}</code>
                    <span v-if="item.is_custom" class="meta-badge platform">
                      {{ $t('components.general.pricing.source.custom') }}
                    </span>
                  </div>
                  <span class="ref-price">{{ formatPriceSummary(item) }}</span>
                </div>
                <div class="row-actions">
                  <BaseButton
                    size="sm"
                    variant="outline"
                    type="button"
                    @click="fillFromReference(item)"
                  >
                    {{ $t('components.general.pricing.modal.fillForm') }}
                  </BaseButton>
                  <BaseButton
                    size="sm"
                    type="button"
                    :disabled="saving || !form.model.trim()"
                    @click="handleCopyFromExisting(item.model)"
                  >
                    {{ $t('components.general.pricing.modal.syncDirectly') }}
                  </BaseButton>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </BaseModal>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseButton from '../common/BaseButton.vue'
import BaseInput from '../common/BaseInput.vue'
import BaseModal from '../common/BaseModal.vue'
import {
  copyPricingFromModel,
  deleteCustomPricing,
  fetchOpenRouterModels,
  listAvailablePricingModels,
  listCustomPricings,
  listUnpricedProviderModels,
  upsertCustomPricing,
  type CustomPricingItem,
  type ModelPricingOption,
  type OpenRouterModelPricing,
  type PricingStatus,
  type UnpricedModelInfo,
} from '../../services/modelPricing'
import { showToast } from '../../utils/toast'

type PriceFields = {
  input_cost_per_token: number
  output_cost_per_token: number
  cache_creation_input_token_cost: number
  cache_read_input_token_cost: number
}

const emit = defineEmits<{
  (e: 'updated', status: PricingStatus): void
}>()

const { t } = useI18n()

const loadingLists = ref(false)
const unpricedModels = ref<UnpricedModelInfo[]>([])
const customPricings = ref<CustomPricingItem[]>([])
const deletingModel = ref<string | null>(null)

const modalOpen = ref(false)
const modelLocked = ref(false)
const saving = ref(false)
const form = reactive({
  model: '',
  inputPerMillion: '',
  outputPerMillion: '',
  cacheWritePerMillion: '',
  cacheReadPerMillion: '',
})

const refTab = ref<'openrouter' | 'existing'>('openrouter')
const openRouterModels = ref<OpenRouterModelPricing[]>([])
const loadingOpenRouter = ref(false)
const openRouterError = ref('')
const openRouterQuery = ref('')

const existingQuery = ref('')
const existingOptions = ref<ModelPricingOption[]>([])
const loadingExisting = ref(false)
let existingTimer: ReturnType<typeof setTimeout> | null = null

const modalTitle = computed(() =>
  modelLocked.value
    ? t('components.general.pricing.modal.titleConfigure', { model: form.model })
    : t('components.general.pricing.modal.titleAdd')
)

const toPerMillionStr = (perToken: number): string => {
  if (!Number.isFinite(perToken) || perToken <= 0) return ''
  return Number((perToken * 1_000_000).toFixed(6)).toString()
}

const formatPerMillion = (perToken: number): string => {
  if (!Number.isFinite(perToken) || perToken <= 0) return '$0'
  return `$${Number((perToken * 1_000_000).toFixed(4))}`
}

const formatPriceSummary = (item: PriceFields): string => {
  const parts = [
    `${t('components.general.pricing.manager.inShort')} ${formatPerMillion(item.input_cost_per_token)}`,
    `${t('components.general.pricing.manager.outShort')} ${formatPerMillion(item.output_cost_per_token)}`,
  ]
  if (item.cache_read_input_token_cost > 0) {
    parts.push(`${t('components.general.pricing.manager.cacheReadShort')} ${formatPerMillion(item.cache_read_input_token_cost)}`)
  }
  return `${parts.join(' · ')} / 1M`
}

const normalizeForMatch = (value: string): string =>
  value.toLowerCase().replace(/[-_.:/\s]+/g, '')

const scoreOpenRouterMatch = (target: string, candidateId: string): number => {
  const normTarget = normalizeForMatch(target)
  if (!normTarget) return 0
  const lowerId = candidateId.toLowerCase()
  const withoutVendor = lowerId.includes('/') ? lowerId.slice(lowerId.indexOf('/') + 1) : lowerId
  const normCandidate = normalizeForMatch(withoutVendor)
  const normFull = normalizeForMatch(lowerId)
  if (normCandidate === normTarget || normFull === normTarget) return 100
  if (normCandidate.includes(normTarget) || normTarget.includes(normCandidate)) return 60
  const targetTokens = target.toLowerCase().split(/[-_.:/\s]+/).filter(Boolean)
  const matched = targetTokens.filter((token) => lowerId.includes(token)).length
  return targetTokens.length > 0 ? Math.round((matched / targetTokens.length) * 40) : 0
}

const filteredOpenRouterModels = computed(() => {
  const q = openRouterQuery.value.trim().toLowerCase()
  const target = form.model.trim()
  const filtered = q
    ? openRouterModels.value.filter(
        (item) => item.id.toLowerCase().includes(q) || item.name.toLowerCase().includes(q)
      )
    : openRouterModels.value

  if (!target) {
    return filtered.slice(0, 60)
  }
  return [...filtered]
    .sort((a, b) => {
      const diff = scoreOpenRouterMatch(target, b.id) - scoreOpenRouterMatch(target, a.id)
      if (diff !== 0) return diff
      return a.id.localeCompare(b.id)
    })
    .slice(0, 60)
})

const refresh = async () => {
  loadingLists.value = true
  try {
    const [unpriced, custom] = await Promise.all([
      listUnpricedProviderModels(),
      listCustomPricings(),
    ])
    unpricedModels.value = unpriced
    customPricings.value = custom
  } catch (error) {
    console.error('failed to load model pricing lists', error)
  } finally {
    loadingLists.value = false
  }
}

const resetForm = (model = '', entry?: PriceFields) => {
  form.model = model
  form.inputPerMillion = entry ? toPerMillionStr(entry.input_cost_per_token) : ''
  form.outputPerMillion = entry ? toPerMillionStr(entry.output_cost_per_token) : ''
  form.cacheWritePerMillion = entry ? toPerMillionStr(entry.cache_creation_input_token_cost) : ''
  form.cacheReadPerMillion = entry ? toPerMillionStr(entry.cache_read_input_token_cost) : ''
}

const openConfigureModal = (model: string) => {
  modelLocked.value = true
  resetForm(model)
  openRouterQuery.value = ''
  existingQuery.value = ''
  refTab.value = 'openrouter'
  modalOpen.value = true
  if (openRouterModels.value.length === 0) {
    void loadOpenRouter(false)
  }
}

const openEditCustomModal = (item: CustomPricingItem) => {
  modelLocked.value = true
  resetForm(item.model, item)
  openRouterQuery.value = ''
  existingQuery.value = ''
  refTab.value = 'existing'
  modalOpen.value = true
  void loadExistingOptions('')
}

const openCreateModal = () => {
  modelLocked.value = false
  resetForm('')
  openRouterQuery.value = ''
  existingQuery.value = ''
  refTab.value = 'openrouter'
  modalOpen.value = true
}

const closeModal = () => {
  modalOpen.value = false
}

const switchRefTab = (tab: 'openrouter' | 'existing') => {
  refTab.value = tab
  if (tab === 'existing' && existingOptions.value.length === 0) {
    void loadExistingOptions(existingQuery.value)
  } else if (tab === 'openrouter' && openRouterModels.value.length === 0) {
    void loadOpenRouter(false)
  }
}

const loadOpenRouter = async (forceRefresh: boolean) => {
  if (loadingOpenRouter.value) return
  loadingOpenRouter.value = true
  openRouterError.value = ''
  try {
    openRouterModels.value = await fetchOpenRouterModels(forceRefresh)
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error)
    openRouterError.value = t('components.general.pricing.toast.openRouterError', { error: message })
  } finally {
    loadingOpenRouter.value = false
  }
}

const loadExistingOptions = async (query: string) => {
  loadingExisting.value = true
  try {
    existingOptions.value = await listAvailablePricingModels(query.trim(), 50)
  } catch (error) {
    console.error('failed to load existing pricing models', error)
    existingOptions.value = []
  } finally {
    loadingExisting.value = false
  }
}

watch(existingQuery, (val) => {
  if (!modalOpen.value || refTab.value !== 'existing') return
  if (existingTimer) clearTimeout(existingTimer)
  existingTimer = setTimeout(() => {
    void loadExistingOptions(val)
  }, 200)
})

const fillFromReference = (item: PriceFields) => {
  form.inputPerMillion = toPerMillionStr(item.input_cost_per_token)
  form.outputPerMillion = toPerMillionStr(item.output_cost_per_token)
  form.cacheWritePerMillion = toPerMillionStr(item.cache_creation_input_token_cost)
  form.cacheReadPerMillion = toPerMillionStr(item.cache_read_input_token_cost)
  showToast(t('components.general.pricing.toast.filledFromRef'), 'success')
}

const parsePerMillionField = (raw: string): number | null => {
  const trimmed = raw.trim()
  if (!trimmed) return 0
  const parsed = Number(trimmed)
  if (!Number.isFinite(parsed) || parsed < 0) return null
  return parsed / 1_000_000
}

const handleSave = async () => {
  if (saving.value) return
  const model = form.model.trim()
  if (!model) {
    showToast(t('components.general.pricing.toast.modelRequired'), 'error')
    return
  }
  const input = parsePerMillionField(form.inputPerMillion)
  const output = parsePerMillionField(form.outputPerMillion)
  const cacheWrite = parsePerMillionField(form.cacheWritePerMillion)
  const cacheRead = parsePerMillionField(form.cacheReadPerMillion)
  if (input === null || output === null || cacheWrite === null || cacheRead === null) {
    showToast(t('components.general.pricing.toast.invalidNumber'), 'error')
    return
  }

  saving.value = true
  try {
    const status = await upsertCustomPricing(model, {
      input_cost_per_token: input,
      output_cost_per_token: output,
      cache_creation_input_token_cost: cacheWrite,
      cache_read_input_token_cost: cacheRead,
    })
    emit('updated', status)
    await refresh()
    showToast(t('components.general.pricing.toast.saveCustomSuccess', { model }), 'success')
    closeModal()
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error)
    showToast(`${t('components.general.pricing.toast.saveCustomError')}: ${message}`, 'error')
  } finally {
    saving.value = false
  }
}

const handleCopyFromExisting = async (sourceModel: string) => {
  if (saving.value) return
  const targetModel = form.model.trim()
  if (!targetModel) {
    showToast(t('components.general.pricing.toast.modelRequired'), 'error')
    return
  }
  saving.value = true
  try {
    const status = await copyPricingFromModel(sourceModel, targetModel)
    emit('updated', status)
    await refresh()
    showToast(
      t('components.general.pricing.toast.copySuccess', { source: sourceModel, target: targetModel }),
      'success'
    )
    closeModal()
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error)
    showToast(`${t('components.general.pricing.toast.saveCustomError')}: ${message}`, 'error')
  } finally {
    saving.value = false
  }
}

const handleDeleteCustom = async (model: string) => {
  if (deletingModel.value) return
  deletingModel.value = model
  try {
    const status = await deleteCustomPricing(model)
    emit('updated', status)
    await refresh()
    showToast(t('components.general.pricing.toast.deleteCustomSuccess', { model }), 'success')
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error)
    showToast(`${t('components.general.pricing.toast.deleteCustomError')}: ${message}`, 'error')
  } finally {
    deletingModel.value = null
  }
}

onMounted(() => {
  void refresh()
})

defineExpose({ refresh })
</script>

<style scoped>
.pricing-manager {
  border-top: 1px solid var(--mac-divider);
  padding: 14px 16px 16px;
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.manager-block {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 12px 14px;
  background-color: var(--mac-surface-strong);
  border: 1px solid var(--mac-border);
  border-radius: 12px;
}

.block-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
}

.block-title-wrap {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.block-title {
  font-size: 0.85rem;
  font-weight: 600;
  color: var(--mac-text);
}

.count-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 22px;
  height: 20px;
  padding: 0 7px;
  font-size: 0.72rem;
  font-weight: 600;
  border-radius: 999px;
  background-color: var(--mac-surface);
  color: var(--mac-text-secondary);
  border: 1px solid var(--mac-border);
}

.count-badge.warn {
  background-color: rgba(245, 158, 11, 0.14);
  color: #d97706;
  border-color: rgba(245, 158, 11, 0.45);
}

.block-actions,
.row-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  flex-shrink: 0;
}

.empty-hint {
  font-size: 0.8rem;
  color: var(--mac-text-secondary);
  padding: 8px 10px;
  background-color: var(--mac-surface);
  border: 1px dashed var(--mac-border);
  border-radius: 8px;
}

.success-hint {
  color: #16a34a;
  border-color: rgba(22, 163, 74, 0.35);
  background-color: rgba(22, 163, 74, 0.06);
}

.item-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-height: 240px;
  overflow-y: auto;
  padding-right: 2px;
}

.item-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 12px;
  background-color: var(--mac-surface);
  border: 1px solid var(--mac-border);
  border-radius: 10px;
  transition: border-color 0.15s ease, box-shadow 0.15s ease;
}

.item-row:hover {
  border-color: color-mix(in srgb, var(--mac-accent) 40%, var(--mac-border));
}

.item-main {
  display: flex;
  flex-direction: column;
  gap: 5px;
  min-width: 0;
  flex: 1;
}

.model-code {
  font-family: 'SF Mono', 'Menlo', 'Monaco', 'Courier New', monospace;
  font-size: 0.8125rem;
  font-weight: 500;
  color: var(--mac-text);
  word-break: break-all;
}

.meta-badges {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
}

.meta-badge {
  font-size: 0.7rem;
  line-height: 1.3;
  padding: 2px 7px;
  border-radius: 5px;
  background-color: var(--mac-surface-strong);
  border: 1px solid var(--mac-border);
  color: var(--mac-text-secondary);
}

.meta-badge.platform {
  color: var(--mac-accent);
  background-color: color-mix(in srgb, var(--mac-accent) 10%, transparent);
  border-color: color-mix(in srgb, var(--mac-accent) 32%, transparent);
  font-weight: 500;
}

.price-summary {
  font-size: 0.75rem;
  color: var(--mac-text-secondary);
  font-family: 'SF Mono', 'Menlo', 'Monaco', 'Courier New', monospace;
}

.pricing-modal-body {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.pricing-form {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 14px;
  background-color: var(--mac-surface-strong);
  border: 1px solid var(--mac-border);
  border-radius: 12px;
}

.pricing-form :deep(.base-input) {
  padding: 8px 11px;
  font-size: 0.85rem;
  border-radius: 9px;
  background-color: var(--mac-surface);
}

.form-row {
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.field-label {
  font-size: 0.78rem;
  font-weight: 500;
  color: var(--mac-text);
}

.unit-note {
  margin: 0;
  padding: 6px 10px;
  font-size: 0.75rem;
  color: var(--mac-text-secondary);
  background-color: var(--mac-surface);
  border: 1px solid var(--mac-border);
  border-radius: 8px;
}

.price-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

.form-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 4px;
  padding-top: 10px;
  border-top: 1px solid var(--mac-divider);
}

.reference-section {
  padding: 14px;
  background-color: var(--mac-surface-strong);
  border: 1px solid var(--mac-border);
  border-radius: 12px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.ref-tabs {
  display: inline-flex;
  align-self: flex-start;
  gap: 4px;
  padding: 3px;
  background-color: var(--mac-surface);
  border: 1px solid var(--mac-border);
  border-radius: 10px;
}

.ref-tab {
  width: auto;
  height: auto;
  margin: 0;
  line-height: 1.3;
  padding: 6px 14px;
  font-size: 0.8rem;
  font-weight: 500;
  border-radius: 7px;
  border: 1px solid transparent;
  background-color: transparent;
  color: var(--mac-text-secondary);
  cursor: pointer;
  white-space: nowrap;
  flex-shrink: 0;
  transition: all 0.15s ease;
}

.ref-tab:hover {
  color: var(--mac-text);
}

.ref-tab.active {
  color: var(--mac-accent);
  border-color: color-mix(in srgb, var(--mac-accent) 35%, transparent);
  background-color: color-mix(in srgb, var(--mac-accent) 12%, transparent);
}

.ref-pane {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.ref-toolbar {
  display: flex;
  align-items: center;
  gap: 8px;
}

.ref-search {
  flex: 1;
  min-width: 0;
}

.ref-search :deep(.base-input) {
  padding: 7px 10px;
  font-size: 0.8125rem;
  border-radius: 9px;
  background-color: var(--mac-surface);
}

.ref-list {
  display: flex;
  flex-direction: column;
  gap: 7px;
  max-height: 230px;
  overflow-y: auto;
  padding-right: 2px;
}

.ref-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 9px 11px;
  border: 1px solid var(--mac-border);
  border-radius: 9px;
  background-color: var(--mac-surface);
  transition: border-color 0.15s ease;
}

.ref-item:hover {
  border-color: color-mix(in srgb, var(--mac-accent) 40%, var(--mac-border));
}

.ref-item-main {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
  flex: 1;
}

.ref-id-row {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.ref-model-id {
  font-family: 'SF Mono', 'Menlo', 'Monaco', 'Courier New', monospace;
  font-size: 0.78rem;
  font-weight: 500;
  color: var(--mac-text);
  word-break: break-all;
}

.ref-price {
  font-size: 0.72rem;
  color: var(--mac-text-secondary);
  font-family: 'SF Mono', 'Menlo', 'Monaco', 'Courier New', monospace;
}

.ref-empty {
  font-size: 0.8rem;
  color: var(--mac-text-secondary);
  text-align: center;
  padding: 16px 10px;
  background-color: var(--mac-surface);
  border: 1px dashed var(--mac-border);
  border-radius: 9px;
}

.error-text {
  color: #ef4444;
  border-color: rgba(239, 68, 68, 0.35);
}
</style>
