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
import BaseInput from './BaseInput.vue'
import BaseButton from './BaseButton.vue'

interface Props {
  modelValue?: Record<string, boolean>
}

interface Emits {
  (e: 'update:modelValue', value: Record<string, boolean>): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

// 将 Record<string, boolean> 转换为数组便于展示
const modelList = computed(() => {
  if (!props.modelValue) return []
  return Object.keys(props.modelValue).filter((key) => props.modelValue![key])
})

const newModel = ref('')
const editingIndex = ref<number | null>(null)
const editValue = ref('')
const editInputRef = ref<InstanceType<typeof BaseInput> | null>(null)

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
  gap: 12px;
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
  font-weight: 500;
  font-size: 0.875rem;
  color: var(--foreground);
}

.help-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 2px;
  border: none;
  background: none;
  color: var(--foreground-muted);
  cursor: help;
  border-radius: 4px;
  transition: all 0.2s;
}

.help-icon:hover {
  color: var(--foreground);
  background-color: var(--background-hover);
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
  background: rgba(15, 23, 42, 0.9);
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
  background: rgba(15, 23, 42, 0.95);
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
  background-color: var(--background-secondary);
  border-radius: 8px;
  min-height: 44px;
}

.model-tag {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 8px 4px 10px;
  background-color: var(--background);
  border: 1px solid var(--border);
  border-radius: 6px;
  font-size: 0.8125rem;
  line-height: 1.4;
  transition: all 0.2s;
}

.model-tag:hover {
  background-color: var(--background-hover);
}

.model-name {
  color: var(--foreground);
  font-family: 'SF Mono', 'Menlo', 'Monaco', 'Courier New', monospace;
}

.model-name.wildcard {
  color: var(--accent-primary);
  font-weight: 500;
}

.tag-action {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 2px;
  border: none;
  background: none;
  color: var(--foreground-muted);
  cursor: pointer;
  border-radius: 3px;
  transition: all 0.2s;
}

.tag-edit:hover {
  color: var(--accent-primary);
  background-color: var(--accent-bg, var(--background-hover));
}

.tag-save:hover {
  color: var(--success, #22c55e);
  background-color: var(--success-bg, rgba(34, 197, 94, 0.1));
}

.tag-cancel:hover {
  color: var(--foreground-muted);
  background-color: var(--background-hover);
}

.tag-remove:hover {
  color: var(--error);
  background-color: var(--error-bg);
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
  font-family: 'SF Mono', 'Menlo', 'Monaco', 'Courier New', monospace;
}

.help-text {
  padding: 12px;
  background-color: var(--background-secondary);
  border-radius: 8px;
  font-size: 0.8125rem;
  color: var(--foreground-muted);
}

.help-example {
  margin-bottom: 8px;
  color: var(--foreground);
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
  background-color: var(--background);
  border: 1px solid var(--border);
  border-radius: 4px;
  font-family: 'SF Mono', 'Menlo', 'Monaco', 'Courier New', monospace;
  font-size: 0.75rem;
  color: var(--accent-primary);
}
</style>
