<template>
  <div class="model-mapping-editor">
    <div class="editor-header">
      <label class="editor-label">
        <span>{{ $t('components.provider.modelMapping.label') }}</span>
        <button
          type="button"
          class="help-icon"
          :data-tooltip="$t('components.provider.modelMapping.tooltip')"
          :aria-label="$t('components.provider.modelMapping.tooltip')"
        >
          <svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true">
            <path
              d="M8 1a7 7 0 100 14A7 7 0 008 1zm0 13A6 6 0 118 2a6 6 0 010 12zm0-9.5a.75.75 0 01.75.75v4a.75.75 0 01-1.5 0v-4A.75.75 0 018 4.5zm0 7.5a1 1 0 100-2 1 1 0 000 2z"
              fill="currentColor"
            />
          </svg>
        </button>
      </label>
    </div>

    <!-- 已添加的映射规则列表 -->
    <div v-if="mappingList.length > 0" class="mapping-list">
      <div
        v-for="(mapping, index) in mappingList"
        :key="index"
        class="mapping-row"
      >
        <div class="mapping-content">
          <template v-if="editingIndex === index">
            <BaseInput
              ref="editKeyInputRef"
              v-model="editKey"
              type="text"
              class="mapping-edit-input"
              @keydown.enter.prevent="focusEditValueInput"
              @keydown.escape.prevent="cancelEdit"
            />
            <svg class="mapping-arrow" viewBox="0 0 16 16" width="14" height="14" aria-hidden="true">
              <path
                d="M6 4l4 4-4 4"
                fill="none"
                stroke="currentColor"
                stroke-width="1.5"
                stroke-linecap="round"
                stroke-linejoin="round"
              />
            </svg>
            <BaseInput
              ref="editValueInputRef"
              v-model="editValue"
              type="text"
              class="mapping-edit-input"
              @keydown.enter.prevent="saveEdit"
              @keydown.escape.prevent="cancelEdit"
            />
          </template>
          <template v-else>
            <code class="mapping-key" :class="{ wildcard: isWildcard(mapping.key) }">
              {{ mapping.key }}
            </code>
            <svg class="mapping-arrow" viewBox="0 0 16 16" width="14" height="14" aria-hidden="true">
              <path
                d="M6 4l4 4-4 4"
                fill="none"
                stroke="currentColor"
                stroke-width="1.5"
                stroke-linecap="round"
                stroke-linejoin="round"
              />
            </svg>
            <code class="mapping-value" :class="{ wildcard: isWildcard(mapping.value), missing: !isInWhitelist(mapping.value) }">
              {{ mapping.value }}
            </code>
            <button
              v-if="!isInWhitelist(mapping.value)"
              type="button"
              class="missing-whitelist-btn"
              :title="$t('components.provider.modelMapping.notInWhitelistHint')"
              @click="addTargetToWhitelist(mapping.value)"
            >
              + {{ $t('components.provider.modelMapping.addToWhitelist') }}
            </button>
          </template>
        </div>
        <template v-if="editingIndex === index">
          <button
            type="button"
            class="mapping-action mapping-save"
            :aria-label="$t('components.provider.modelMapping.save')"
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
            class="mapping-action mapping-cancel"
            :aria-label="$t('components.provider.modelMapping.cancel')"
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
          <button
            type="button"
            class="mapping-action mapping-edit"
            :aria-label="$t('components.provider.modelMapping.edit')"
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
            class="mapping-action mapping-remove"
            :aria-label="$t('components.provider.modelMapping.remove')"
            @click="removeMapping(index)"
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

    <!-- 添加新映射规则输入框 -->
    <div class="mapping-input-row">
      <BaseInput
        v-model="newKey"
        type="text"
        :placeholder="$t('components.provider.modelMapping.keyPlaceholder')"
        @keydown.enter.prevent="focusValueInput"
      />
      <svg class="input-arrow" viewBox="0 0 16 16" width="14" height="14" aria-hidden="true">
        <path
          d="M6 4l4 4-4 4"
          fill="none"
          stroke="currentColor"
          stroke-width="1.5"
          stroke-linecap="round"
          stroke-linejoin="round"
        />
      </svg>
      <BaseInput
        ref="valueInputRef"
        v-model="newValue"
        type="text"
        :placeholder="$t('components.provider.modelMapping.valuePlaceholder')"
        @keydown.enter.prevent="addMapping"
      />
      <BaseButton
        size="sm"
        type="button"
        variant="outline"
        @click="addMapping"
      >
        {{ $t('components.provider.modelMapping.add') }}
      </BaseButton>
    </div>

    <!-- 从白名单快选内部模型 -->
    <div v-if="whitelistModels.length > 0" class="whitelist-quick-pick">
      <div class="quick-pick-header">
        <span class="quick-pick-label">
          {{ $t('components.provider.modelMapping.quickPickLabel') }}
        </span>
        <select
          v-if="whitelistModels.length > 6"
          class="quick-pick-select"
          :value="currentTargetValue"
          @change="handleQuickPickSelect"
        >
          <option value="" disabled>
            {{ $t('components.provider.modelMapping.quickPickPlaceholder') }}
          </option>
          <option v-for="model in whitelistModels" :key="model" :value="model">
            {{ model }}
          </option>
        </select>
      </div>
      <div class="quick-pick-chips">
        <button
          v-for="model in whitelistModels"
          :key="model"
          type="button"
          class="quick-pick-chip"
          :class="{ active: currentTargetValue === model }"
          @click="pickWhitelistModel(model)"
        >
          {{ model }}
        </button>
      </div>
    </div>

    <!-- 映射示例和说明 -->
    <div class="help-text">
      <p class="help-example">
        <strong>{{ $t('components.provider.modelMapping.examples.title') }}</strong>
      </p>
      <ul class="help-list">
        <li>
          <code>claude-sonnet-4</code> → <code>anthropic/claude-sonnet-4</code><br />
          <span class="help-desc">{{ $t('components.provider.modelMapping.examples.exact') }}</span>
        </li>
        <li>
          <code>claude-*</code> → <code>anthropic/claude-*</code><br />
          <span class="help-desc">{{ $t('components.provider.modelMapping.examples.wildcard') }}</span>
        </li>
        <li>
          <code>gpt-*</code> → <code>openai/gpt-*</code><br />
          <span class="help-desc">{{ $t('components.provider.modelMapping.examples.prefix') }}</span>
        </li>
      </ul>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, nextTick } from 'vue'
import BaseInput from './BaseInput.vue'
import BaseButton from './BaseButton.vue'

interface Props {
  modelValue?: Record<string, string>
  supportedModels?: Record<string, boolean>
}

interface Emits {
  (e: 'update:modelValue', value: Record<string, string>): void
  (e: 'addToWhitelist', model: string): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

// 将 Record<string, string> 转换为数组便于展示
const mappingList = computed(() => {
  if (!props.modelValue) return []
  return Object.entries(props.modelValue).map(([key, value]) => ({ key, value }))
})

// 提取当前渠道已配置的白名单模型（按字典序排序）
const whitelistModels = computed(() => {
  if (!props.supportedModels) return []
  return Object.keys(props.supportedModels)
    .filter((key) => props.supportedModels![key])
    .sort((a, b) => a.localeCompare(b))
})

const newKey = ref('')
const newValue = ref('')
const valueInputRef = ref<InstanceType<typeof BaseInput> | null>(null)
const editingIndex = ref<number | null>(null)
const editKey = ref('')
const editValue = ref('')
const editKeyInputRef = ref<InstanceType<typeof BaseInput> | null>(null)
const editValueInputRef = ref<InstanceType<typeof BaseInput> | null>(null)

const currentTargetValue = computed(() =>
  editingIndex.value !== null ? editValue.value : newValue.value
)

const isWildcard = (text: string) => text.includes('*')

const matchWildcard = (pattern: string, text: string): boolean => {
  if (pattern === text) return true
  if (!pattern.includes('*')) return false
  const escaped = pattern.replace(/[.+?^${}()|[\]\\]/g, '\\$&').replace(/\*/g, '.*')
  return new RegExp(`^${escaped}$`).test(text)
}

const isInWhitelist = (model: string): boolean => {
  if (!model || isWildcard(model)) return true
  if (!props.supportedModels) return false
  if (props.supportedModels[model]) return true
  return whitelistModels.value.some((pattern) => matchWildcard(pattern, model))
}

const pickWhitelistModel = (model: string) => {
  if (editingIndex.value !== null) {
    editValue.value = model
    focusEditValueInput()
  } else {
    newValue.value = model
    focusValueInput()
  }
}

const handleQuickPickSelect = (event: Event) => {
  const target = event.target as HTMLSelectElement | null
  if (!target?.value) return
  pickWhitelistModel(target.value)
}

const addTargetToWhitelist = (model: string) => {
  const trimmed = model.trim()
  if (!trimmed) return
  emit('addToWhitelist', trimmed)
}

const focusValueInput = () => {
  // 当在 key 输入框按 Enter 时，聚焦到 value 输入框
  if (valueInputRef.value) {
    const inputElement = (valueInputRef.value as any).$el?.querySelector('input')
    if (inputElement) {
      inputElement.focus()
    }
  }
}

const focusEditValueInput = () => {
  if (editValueInputRef.value) {
    const inputElement = (editValueInputRef.value as any).$el?.querySelector('input')
    if (inputElement) {
      inputElement.focus()
    }
  }
}

const addMapping = () => {
  const key = newKey.value.trim()
  const value = newValue.value.trim()

  if (!key || !value) return

  // 检查是否已存在相同的 key
  if (props.modelValue && props.modelValue[key]) {
    // 可以选择覆盖或提示用户
    // 这里选择覆盖
  }

  // 添加到映射列表
  const updated = { ...props.modelValue }
  updated[key] = value
  emit('update:modelValue', updated)

  // 清空输入框
  newKey.value = ''
  newValue.value = ''
}

const removeMapping = (index: number) => {
  const mapping = mappingList.value[index]
  if (!mapping) return

  const updated = { ...props.modelValue }
  delete updated[mapping.key]
  emit('update:modelValue', updated)
}

const startEdit = (index: number) => {
  const mapping = mappingList.value[index]
  if (!mapping) return
  editingIndex.value = index
  editKey.value = mapping.key
  editValue.value = mapping.value
  nextTick(() => {
    if (editKeyInputRef.value) {
      const inputElement = (editKeyInputRef.value as any).$el?.querySelector('input')
      if (inputElement) {
        inputElement.focus()
        inputElement.select()
      }
    }
  })
}

const saveEdit = () => {
  if (editingIndex.value === null) return
  const oldMapping = mappingList.value[editingIndex.value]
  const newKeyName = editKey.value.trim()
  const newValueName = editValue.value.trim()
  if (!newKeyName || !newValueName || !oldMapping) {
    cancelEdit()
    return
  }
  const keyChanged = newKeyName !== oldMapping.key
  const valueChanged = newValueName !== oldMapping.value
  // 无变化，直接退出
  if (!keyChanged && !valueChanged) {
    editingIndex.value = null
    return
  }
  // key 变更时检查重复
  if (keyChanged && props.modelValue && props.modelValue[newKeyName]) {
    cancelEdit()
    return
  }
  const updated = { ...props.modelValue }
  if (keyChanged) {
    delete updated[oldMapping.key]
  }
  updated[newKeyName] = newValueName
  emit('update:modelValue', updated)
  editingIndex.value = null
}

const cancelEdit = () => {
  editingIndex.value = null
}
</script>

<style scoped>
.model-mapping-editor {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.editor-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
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

.mapping-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 10px;
  background-color: var(--mac-surface-strong);
  border: 1px solid var(--mac-border);
  border-radius: 10px;
}

.mapping-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 8px 10px;
  background-color: var(--mac-surface);
  border: 1px solid var(--mac-border);
  border-radius: 8px;
  transition: border-color 0.2s ease;
}

.mapping-row:hover {
  border-color: color-mix(in srgb, var(--mac-accent) 40%, var(--mac-border));
}

.mapping-content {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  flex: 1;
  min-width: 0;
}

.mapping-key,
.mapping-value {
  padding: 3px 7px;
  background-color: var(--mac-surface-strong);
  border: 1px solid var(--mac-border);
  border-radius: 5px;
  font-family: 'SF Mono', 'Menlo', 'Monaco', 'Courier New', monospace;
  font-size: 0.75rem;
  color: var(--mac-text);
  word-break: break-all;
}

.mapping-key.wildcard,
.mapping-value.wildcard {
  color: var(--mac-accent);
  font-weight: 500;
}

.mapping-arrow {
  flex-shrink: 0;
  color: var(--mac-text-secondary);
}

.mapping-action {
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
  border-radius: 4px;
  flex-shrink: 0;
  transition: all 0.2s;
}

.mapping-edit:hover {
  color: var(--mac-accent);
  background-color: color-mix(in srgb, var(--mac-accent) 12%, transparent);
}

.mapping-save:hover {
  color: #22c55e;
  background-color: rgba(34, 197, 94, 0.12);
}

.mapping-cancel:hover {
  color: var(--mac-text);
  background-color: var(--mac-surface-strong);
}

.mapping-remove:hover {
  color: #ef4444;
  background-color: rgba(239, 68, 68, 0.12);
}

.mapping-edit-input {
  flex: 1;
  min-width: 0;
}

.mapping-edit-input :deep(input) {
  font-family: 'SF Mono', 'Menlo', 'Monaco', 'Courier New', monospace;
  font-size: 0.75rem;
  padding: 2px 6px;
  height: 26px;
}

.mapping-input-row {
  display: flex;
  gap: 8px;
  align-items: center;
}

.mapping-input-row :deep(input) {
  flex: 1;
  min-width: 0;
  padding: 8px 11px;
  font-size: 0.84rem;
  border-radius: 9px;
  font-family: 'SF Mono', 'Menlo', 'Monaco', 'Courier New', monospace;
}

.input-arrow {
  flex-shrink: 0;
  color: var(--mac-text-secondary);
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
  margin-bottom: 6px;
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

.help-desc {
  font-size: 0.75rem;
  color: var(--mac-text-secondary);
  font-style: italic;
}

.mapping-value.missing {
  border-color: #f59e0b;
  color: #d97706;
}

.missing-whitelist-btn {
  width: auto;
  height: auto;
  margin: 0;
  line-height: 1.3;
  flex-shrink: 0;
  padding: 3px 8px;
  font-size: 0.7rem;
  font-weight: 500;
  border-radius: 5px;
  border: 1px solid rgba(245, 158, 11, 0.5);
  background-color: rgba(245, 158, 11, 0.12);
  color: #d97706;
  cursor: pointer;
  white-space: nowrap;
  transition: all 0.15s;
}

.missing-whitelist-btn:hover {
  background-color: rgba(245, 158, 11, 0.22);
}

.whitelist-quick-pick {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 10px 12px;
  background-color: var(--mac-surface-strong);
  border: 1px solid var(--mac-border);
  border-radius: 10px;
}

.quick-pick-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}

.quick-pick-label {
  font-size: 0.76rem;
  font-weight: 500;
  color: var(--mac-text-secondary);
}

.quick-pick-select {
  max-width: 240px;
  padding: 4px 8px;
  font-size: 0.75rem;
  font-family: 'SF Mono', 'Menlo', 'Monaco', 'Courier New', monospace;
  color: var(--mac-text);
  background-color: var(--mac-surface);
  border: 1px solid var(--mac-border);
  border-radius: 6px;
}

.quick-pick-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  max-height: 104px;
  overflow-y: auto;
}

.quick-pick-chip {
  width: auto;
  height: auto;
  margin: 0;
  line-height: 1.35;
  white-space: nowrap;
  padding: 4px 10px;
  font-size: 0.75rem;
  font-family: 'SF Mono', 'Menlo', 'Monaco', 'Courier New', monospace;
  color: var(--mac-text);
  background-color: var(--mac-surface);
  border: 1px solid var(--mac-border);
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.15s ease;
}

.quick-pick-chip:hover {
  border-color: var(--mac-accent);
  color: var(--mac-accent);
}

.quick-pick-chip.active {
  border-color: var(--mac-accent);
  background-color: color-mix(in srgb, var(--mac-accent) 14%, transparent);
  color: var(--mac-accent);
  font-weight: 500;
}
</style>
