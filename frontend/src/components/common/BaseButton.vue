<template>
  <button :type="type" :class="['btn', variantClass, sizeClass]" v-bind="$attrs">
    <slot />
  </button>
</template>

<script setup lang="ts">
import { computed, useAttrs } from 'vue'

const props = withDefaults(
  defineProps<{
    variant?: 'primary' | 'outline' | 'danger' | 'ghost'
    size?: 'md' | 'sm'
    type?: 'button' | 'submit' | 'reset'
  }>(),
  {
    variant: 'primary',
    size: 'md',
    type: 'button',
  },
)

useAttrs()

const variantClass = computed(() => `btn-${props.variant}`)
const sizeClass = computed(() => (props.size === 'sm' ? 'btn-sm' : ''))
</script>
