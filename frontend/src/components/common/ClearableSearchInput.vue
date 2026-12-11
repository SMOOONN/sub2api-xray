<template>
  <div class="relative w-full">
    <div class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3">
      <Icon name="search" size="sm" class="text-gray-400" />
    </div>
    <input
      v-model="searchValue"
      type="text"
      class="input pl-9"
      :class="modelValue ? 'pr-8' : ''"
      :placeholder="placeholder"
      :aria-label="ariaLabel || placeholder"
      :disabled="disabled"
      @keyup.enter="emitImmediateSearch"
    />
    <button
      v-if="modelValue && !disabled"
      type="button"
      class="absolute inset-y-0 right-1.5 my-auto flex h-6 w-6 items-center justify-center rounded-full text-gray-400 transition-colors hover:bg-gray-100 hover:text-gray-600 dark:hover:bg-dark-700 dark:hover:text-gray-200"
      :aria-label="clearLabel"
      @click="handleClear"
    >
      <Icon name="x" size="xs" />
    </button>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useDebounceFn } from '@vueuse/core'
import Icon from '@/components/icons/Icon.vue'

const props = withDefaults(defineProps<{
  modelValue: string
  placeholder?: string
  ariaLabel?: string
  clearLabel?: string
  debounceMs?: number
  disabled?: boolean
}>(), {
  placeholder: '',
  ariaLabel: '',
  clearLabel: 'Clear',
  debounceMs: 300,
  disabled: false
})

const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void
  (e: 'search', value: string): void
}>()

const debouncedEmitSearch = useDebounceFn((value: string) => {
  emit('search', value)
}, props.debounceMs)

const searchValue = computed({
  get: () => props.modelValue,
  set: (value: string) => {
    emit('update:modelValue', value)
    if (props.debounceMs <= 0) {
      emit('search', value)
    } else {
      debouncedEmitSearch(value)
    }
  }
})

function emitImmediateSearch() {
  emit('search', props.modelValue)
}

function handleClear() {
  emit('update:modelValue', '')
  emit('search', '')
}
</script>
