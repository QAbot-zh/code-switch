<template>
  <div class="model-whitelist-editor">
    <div class="editor-header">
      <label class="editor-label">
        <span>{{ $t('components.provider.modelWhitelist.label') }}</span>
        <button
          type="button"
          class="help-icon"
          :data-tooltip="$t('components.provider.modelWhitelist.tooltip')"
          :aria-label="$t('components.provider.modelWhitelist.tooltip')"
        >
          <svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true">
            <path
              d="M8 1a7 7 0 100 14A7 7 0 008 1zm0 13A6 6 0 118 2a6 6 0 010 12zm0-9.5a.75.75 0 01.75.75v4a.75.75 0 01-1.5 0v-4A.75.75 0 018 4.5zm0 7.5a1 1 0 100-2 1 1 0 000 2z"
              fill="currentColor"
            />
          </svg>
        </button>
      </label>
      <BaseButton
        v-if="platform"
        size="sm"
        type="button"
        variant="outline"
        :disabled="fetching"
        @click="handleFetchModels"
      >
        {{ fetching ? $t('components.provider.modelWhitelist.fetching') : $t('components.provider.modelWhitelist.fetchModels') }}
      </BaseButton>
    </div>

    <!-- 上游可用模型选择面板 -->
    <div v-if="pickerOpen" class="upstream-picker">
      <div class="picker-header">
        <span class="picker-title">
          {{ $t('components.provider.modelWhitelist.pickerTitle', { count: upstreamModels.length }) }}
        </span>
        <button
          type="button"
          class="picker-close"
          :aria-label="$t('components.provider.modelWhitelist.close')"
          @click="closePicker"
        >
          <svg viewBox="0 0 12 12" width="12" height="12" aria-hidden="true">
            <path
              d="M3 3l6 6M9 3l-6 6"
              stroke="currentColor"
              stroke-width="1.5"
              stroke-linecap="round"
            />
          </svg>
        </button>
      </div>

      <div class="picker-toolbar">
        <BaseInput
          v-model="searchQuery"
          type="text"
          class="picker-search"
          :placeholder="$t('components.provider.modelWhitelist.searchPlaceholder')"
        />
        <BaseButton
          size="sm"
          type="button"
          variant="outline"
          :disabled="selectableFilteredModels.length === 0"
          @click="toggleSelectAllFiltered"
        >
          {{ allFilteredSelected ? $t('components.provider.modelWhitelist.deselectAll') : $t('components.provider.modelWhitelist.selectAll') }}
        </BaseButton>
        <BaseButton
          size="sm"
          type="button"
          :disabled="selectedModels.length === 0"
          @click="applySelectedModels"
        >
          {{ $t('components.provider.modelWhitelist.addSelected', { count: selectedModels.length }) }}
        </BaseButton>
      </div>

      <div v-if="filteredUpstreamModels.length > 0" class="picker-list">
        <label
          v-for="model in filteredUpstreamModels"
          :key="model"
          class="picker-item"
          :class="{ added: isAlreadyAdded(model) }"
        >
          <input
            type="checkbox"
            :checked="isAlreadyAdded(model) || selectedSet.has(model)"
            :disabled="isAlreadyAdded(model)"
            @change="toggleModelSelection(model)"
          />
          <span class="picker-model-name">{{ model }}</span>
          <span v-if="isAlreadyAdded(model)" class="picker-added-badge">
            {{ $t('components.provider.modelWhitelist.addedBadge') }}
          </span>
        </label>
      </div>
      <div v-else class="picker-empty">
        {{ $t('components.provider.modelWhitelist.noMatch') }}
      </div>
    </div>

    <!-- 已添加的模型列表 -->
    <div v-if="modelList.length > 0" class="model-tags">
      <div
        v-for="(model, index) in modelList"
        :key="index"
        class="model-tag"
      >
        <template v-if="editingIndex === index">
          <BaseInput
            ref="editInputRef"
            v-model="editValue"
            type="text"
            class="tag-edit-input"
            @keydown.enter.prevent="saveEdit"
            @keydown.escape.prevent="cancelEdit"
          />
          <button
            type="button"
            class="tag-action tag-save"
            :aria-label="$t('components.provider.modelWhitelist.save')"
            @click="saveEdit"
          >
            <svg viewBox="0 0 12 12" width="10" height="10" aria-hidden="true">
              <path
                d="M2 6l3 3 5-6"
                fill="none"
                stroke="currentColor"
                stroke-width="1.5"
                stroke-linecap="round"
                stroke-linejoin="round"
              />
            </svg>
          </button>
          <button
            type="button"
            class="tag-action tag-cancel"
            :aria-label="$t('components.provider.modelWhitelist.cancel')"
            @click="cancelEdit"
          >
            <svg viewBox="0 0 12 12" width="10" height="10" aria-hidden="true">
              <path
                d="M3 3l6 6M9 3l-6 6"
                stroke="currentColor"
                stroke-width="1.5"
                stroke-linecap="round"
              />
            </svg>
          </button>
        </template>
        <template v-else>
          <span class="model-name" :class="{ wildcard: isWildcard(model) }">{{ model }}</span>
          <button
            type="button"
            class="tag-action tag-edit"
            :aria-label="$t('components.provider.modelWhitelist.edit')"
            @click="startEdit(index)"
          >
            <svg viewBox="0 0 16 16" width="10" height="10" aria-hidden="true">
              <path
                d="M11.013 1.427a1.75 1.75 0 012.474 0l1.086 1.086a1.75 1.75 0 010 2.474l-8.61 8.61c-.21.21-.47.364-.756.445l-3.251.93a.75.75 0 01-.927-.928l.929-3.25c.081-.286.235-.547.445-.758l8.61-8.61zM11.72 2.84l-8.61 8.61a.25.25 0 00-.064.108l-.558 1.953 1.953-.558a.25.25 0 00.108-.064l8.61-8.61a.25.25 0 000-.354L12.073 2.84a.25.25 0 00-.354 0z"
                fill="currentColor"
              />
            </svg>
          </button>
          <button
            type="button"
            class="tag-action tag-remove"
            :aria-label="$t('components.provider.modelWhitelist.remove')"
            @click="removeModel(index)"
          >
            <svg viewBox="0 0 12 12" width="10" height="10" aria-hidden="true">
              <path
                d="M3 3l6 6M9 3l-6 6"
                stroke="currentColor"
                stroke-width="1.5"
                stroke-linecap="round"
              />
            </svg>
          </button>
        </template>
      </div>
    </div>

    <!-- 添加新模型输入框 -->
    <div class="model-input-row">
      <BaseInput
        v-model="newModel"
        type="text"
        :placeholder="$t('components.provider.modelWhitelist.placeholder')"
        @keydown.enter.prevent="addModel"
      />
      <BaseButton
        size="sm"
        type="button"
        variant="outline"
        @click="addModel"
      >
        {{ $t('components.provider.modelWhitelist.add') }}
      </BaseButton>
    </div>

    <!-- 通配符示例和说明 -->
    <div class="help-text">
      <p class="help-example">
        <strong>{{ $t('components.provider.modelWhitelist.examples.title') }}</strong>
      </p>
      <ul class="help-list">
        <li>
          <code>claude-sonnet-4</code> - {{ $t('components.provider.modelWhitelist.examples.exact') }}
        </li>
        <li>
          <code>claude-*</code> - {{ $t('components.provider.modelWhitelist.examples.prefix') }}
        </li>
        <li>
          <code>anthropic/claude-*</code> - {{ $t('components.provider.modelWhitelist.examples.vendor') }}
        </li>
      </ul>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, nextTick } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseInput from './BaseInput.vue'
import BaseButton from './BaseButton.vue'
import { fetchUpstreamModels, type ProviderPlatform } from '../../services/provider'
import { showToast } from '../../utils/toast'

interface Props {
  modelValue?: Record<string, boolean>
  platform?: ProviderPlatform
  apiUrl?: string
  apiKey?: string
}

interface Emits {
  (e: 'update:modelValue', value: Record<string, boolean>): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()
const { t } = useI18n()

// 将 Record<string, boolean> 转换为数组便于展示
const modelList = computed(() => {
  if (!props.modelValue) return []
  return Object.keys(props.modelValue).filter((key) => props.modelValue![key])
})

const newModel = ref('')
const editingIndex = ref<number | null>(null)
const editValue = ref('')
const editInputRef = ref<InstanceType<typeof BaseInput> | null>(null)

// 上游模型拉取与选择状态
const fetching = ref(false)
const pickerOpen = ref(false)
const upstreamModels = ref<string[]>([])
const searchQuery = ref('')
const selectedSet = ref<Set<string>>(new Set())

const isAlreadyAdded = (model: string) => Boolean(props.modelValue && props.modelValue[model])

const filteredUpstreamModels = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  if (!q) return upstreamModels.value
  return upstreamModels.value.filter((model) => model.toLowerCase().includes(q))
})

const selectableFilteredModels = computed(() =>
  filteredUpstreamModels.value.filter((model) => !isAlreadyAdded(model))
)

const selectedModels = computed(() =>
  Array.from(selectedSet.value).filter((model) => !isAlreadyAdded(model))
)

const allFilteredSelected = computed(() => {
  if (selectableFilteredModels.value.length === 0) return false
  return selectableFilteredModels.value.every((model) => selectedSet.value.has(model))
})

const closePicker = () => {
  pickerOpen.value = false
  searchQuery.value = ''
  selectedSet.value = new Set()
}

const handleFetchModels = async () => {
  if (!props.platform || fetching.value) return
  const url = (props.apiUrl ?? '').trim()
  if (!url) {
    showToast(t('components.provider.modelWhitelist.fetchMissingUrl'), 'error')
    return
  }

  fetching.value = true
  try {
    const models = await fetchUpstreamModels(props.platform, url, (props.apiKey ?? '').trim())
    if (models.length === 0) {
      showToast(t('components.provider.modelWhitelist.fetchEmpty'), 'error')
      closePicker()
      return
    }
    upstreamModels.value = models
    selectedSet.value = new Set()
    searchQuery.value = ''
    pickerOpen.value = true
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error)
    showToast(t('components.provider.modelWhitelist.fetchFailed', { error: message }), 'error')
  } finally {
    fetching.value = false
  }
}

const toggleModelSelection = (model: string) => {
  if (isAlreadyAdded(model)) return
  const next = new Set(selectedSet.value)
  if (next.has(model)) {
    next.delete(model)
  } else {
    next.add(model)
  }
  selectedSet.value = next
}

const toggleSelectAllFiltered = () => {
  const next = new Set(selectedSet.value)
  if (allFilteredSelected.value) {
    for (const model of selectableFilteredModels.value) {
      next.delete(model)
    }
  } else {
    for (const model of selectableFilteredModels.value) {
      next.add(model)
    }
  }
  selectedSet.value = next
}

const applySelectedModels = () => {
  const toAdd = selectedModels.value
  if (toAdd.length === 0) return
  const updated = { ...props.modelValue }
  for (const model of toAdd) {
    updated[model] = true
  }
  emit('update:modelValue', updated)
  showToast(t('components.provider.modelWhitelist.addedSuccess', { count: toAdd.length }), 'success')
  closePicker()
}

// 切换渠道或修改 API URL 时重置上游模型选择面板
watch(
  () => [props.platform, props.apiUrl],
  () => {
    if (pickerOpen.value) {
      closePicker()
    }
    upstreamModels.value = []
  }
)

const isWildcard = (model: string) => model.includes('*')

const addModel = () => {
  const trimmed = newModel.value.trim()
  if (!trimmed) return

  // 检查是否已存在
  if (props.modelValue && props.modelValue[trimmed]) {
    newModel.value = ''
    return
  }

  // 添加到模型列表
  const updated = { ...props.modelValue }
  updated[trimmed] = true
  emit('update:modelValue', updated)
  newModel.value = ''
}

const removeModel = (index: number) => {
  const modelName = modelList.value[index]
  if (!modelName) return

  const updated = { ...props.modelValue }
  delete updated[modelName]
  emit('update:modelValue', updated)
}

const startEdit = (index: number) => {
  const modelName = modelList.value[index]
  if (!modelName) return
  editingIndex.value = index
  editValue.value = modelName
  nextTick(() => {
    if (editInputRef.value) {
      const inputElement = (editInputRef.value as any).$el?.querySelector('input')
      if (inputElement) {
        inputElement.focus()
        inputElement.select()
      }
    }
  })
}

const saveEdit = () => {
  if (editingIndex.value === null) return
  const oldName = modelList.value[editingIndex.value]
  const newName = editValue.value.trim()
  if (!newName || !oldName) {
    cancelEdit()
    return
  }
  // 名称未变化，直接退出编辑
  if (newName === oldName) {
    editingIndex.value = null
    return
  }
  // 检查重复（排除自身）
  if (props.modelValue && props.modelValue[newName] && newName !== oldName) {
    cancelEdit()
    return
  }
  const updated = { ...props.modelValue }
  delete updated[oldName]
  updated[newName] = true
  emit('update:modelValue', updated)
  editingIndex.value = null
}

const cancelEdit = () => {
  editingIndex.value = null
}

// 初始化空对象
watch(
  () => props.modelValue,
  (value) => {
    if (value === undefined) {
      emit('update:modelValue', {})
    }
  },
  { immediate: true }
)
</script>

<style scoped>
.model-whitelist-editor {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.editor-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.editor-label {
  display: flex;
  align-items: center;
  gap: 6px;
  font-weight: 600;
  font-size: 0.875rem;
  color: var(--mac-text);
}

.help-icon {
  width: auto;
  height: auto;
  margin: 0;
  line-height: 1;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 2px;
  border: none;
  background: none;
  color: var(--mac-text-secondary);
  cursor: help;
  border-radius: 4px;
  transition: all 0.2s;
}

.help-icon:hover {
  color: var(--mac-text);
  background-color: var(--mac-surface-strong);
}

.help-icon[data-tooltip] {
  position: relative;
}

.help-icon[data-tooltip]::after {
  content: attr(data-tooltip);
  position: absolute;
  top: calc(100% + 6px);
  left: 50%;
  transform: translate(-50%, 0);
  background: rgba(15, 23, 42, 0.92);
  color: #fff;
  font-size: 11px;
  padding: 4px 8px;
  border-radius: 8px;
  display: inline-block;
  white-space: normal;
  min-width: 180px;
  max-width: min(360px, calc(100vw - 64px));
  overflow-wrap: break-word;
  word-break: normal;
  text-align: left;
  opacity: 0;
  pointer-events: none;
  transition: opacity 0.15s ease, transform 0.15s ease;
  z-index: 10;
}

:global(.dark) .help-icon[data-tooltip]::after {
  background: rgba(15, 23, 42, 0.96);
}

.help-icon[data-tooltip]:hover::after,
.help-icon[data-tooltip]:focus-visible::after {
  opacity: 1;
  transform: translate(-50%, -2px);
}

.model-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  padding: 10px;
  background-color: var(--mac-surface-strong);
  border: 1px solid var(--mac-border);
  border-radius: 10px;
  min-height: 44px;
}

.model-tag {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 8px 4px 10px;
  background-color: var(--mac-surface);
  border: 1px solid var(--mac-border);
  border-radius: 7px;
  font-size: 0.8125rem;
  line-height: 1.4;
  transition: all 0.2s;
}

.model-tag:hover {
  border-color: color-mix(in srgb, var(--mac-accent) 40%, var(--mac-border));
}

.model-name {
  color: var(--mac-text);
  font-family: 'SF Mono', 'Menlo', 'Monaco', 'Courier New', monospace;
}

.model-name.wildcard {
  color: var(--mac-accent);
  font-weight: 500;
}

.tag-action {
  width: auto;
  height: auto;
  margin: 0;
  line-height: 1;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 2px;
  border: none;
  background: none;
  color: var(--mac-text-secondary);
  cursor: pointer;
  border-radius: 4px;
  transition: all 0.2s;
}

.tag-edit:hover {
  color: var(--mac-accent);
  background-color: color-mix(in srgb, var(--mac-accent) 12%, transparent);
}

.tag-save:hover {
  color: #22c55e;
  background-color: rgba(34, 197, 94, 0.12);
}

.tag-cancel:hover {
  color: var(--mac-text);
  background-color: var(--mac-surface-strong);
}

.tag-remove:hover {
  color: #ef4444;
  background-color: rgba(239, 68, 68, 0.12);
}

.tag-edit-input {
  min-width: 0;
  flex: 1;
}

.tag-edit-input :deep(input) {
  font-family: 'SF Mono', 'Menlo', 'Monaco', 'Courier New', monospace;
  font-size: 0.8125rem;
  padding: 2px 6px;
  height: 24px;
}

.model-input-row {
  display: flex;
  gap: 8px;
  align-items: center;
}

.model-input-row :deep(input) {
  flex: 1;
  min-width: 0;
  padding: 8px 11px;
  font-size: 0.84rem;
  border-radius: 9px;
  font-family: 'SF Mono', 'Menlo', 'Monaco', 'Courier New', monospace;
}

.help-text {
  padding: 10px 12px;
  background-color: var(--mac-surface-strong);
  border: 1px solid var(--mac-border);
  border-radius: 10px;
  font-size: 0.8rem;
  color: var(--mac-text-secondary);
}

.help-example {
  margin: 0 0 6px;
  color: var(--mac-text);
}

.help-list {
  margin: 0;
  padding-left: 20px;
  list-style: disc;
}

.help-list li {
  margin-bottom: 4px;
  line-height: 1.5;
}

.help-list code {
  padding: 2px 6px;
  background-color: var(--mac-surface);
  border: 1px solid var(--mac-border);
  border-radius: 5px;
  font-family: 'SF Mono', 'Menlo', 'Monaco', 'Courier New', monospace;
  font-size: 0.75rem;
  color: var(--mac-accent);
}

.upstream-picker {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 12px;
  background-color: var(--mac-surface-strong);
  border: 1px solid color-mix(in srgb, var(--mac-accent) 30%, var(--mac-border));
  border-radius: 10px;
}

.picker-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.picker-title {
  font-size: 0.8125rem;
  font-weight: 600;
  color: var(--mac-text);
}

.picker-close {
  width: auto;
  height: auto;
  margin: 0;
  line-height: 1;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 4px;
  border: none;
  background: none;
  color: var(--mac-text-secondary);
  cursor: pointer;
  border-radius: 5px;
  transition: all 0.2s;
}

.picker-close:hover {
  color: var(--mac-text);
  background-color: var(--mac-surface);
}

.picker-toolbar {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.picker-search {
  flex: 1;
  min-width: 160px;
}

.picker-search :deep(input) {
  font-size: 0.8125rem;
  padding: 6px 10px;
  border-radius: 8px;
  background-color: var(--mac-surface);
}

.picker-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
  max-height: 220px;
  overflow-y: auto;
  padding-right: 2px;
}

.picker-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 10px;
  background-color: var(--mac-surface);
  border: 1px solid var(--mac-border);
  border-radius: 7px;
  font-size: 0.8125rem;
  cursor: pointer;
  transition: border-color 0.15s ease;
}

.picker-item:hover:not(.added) {
  border-color: color-mix(in srgb, var(--mac-accent) 45%, var(--mac-border));
}

.picker-item.added {
  opacity: 0.65;
  cursor: default;
}

.picker-model-name {
  flex: 1;
  min-width: 0;
  font-family: 'SF Mono', 'Menlo', 'Monaco', 'Courier New', monospace;
  color: var(--mac-text);
  word-break: break-all;
}

.picker-added-badge {
  flex-shrink: 0;
  padding: 2px 7px;
  font-size: 0.6875rem;
  color: var(--mac-text-secondary);
  background-color: var(--mac-surface-strong);
  border: 1px solid var(--mac-border);
  border-radius: 5px;
}

.picker-empty {
  padding: 12px;
  text-align: center;
  font-size: 0.8125rem;
  color: var(--mac-text-secondary);
  background-color: var(--mac-surface);
  border: 1px dashed var(--mac-border);
  border-radius: 8px;
}
</style>
