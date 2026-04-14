<template>
  <select v-model="selected" @change="onChange" class="text-sm border rounded px-2 py-1">
    <option value="FAO">FAO</option>
    <option value="ASABE">ASABE</option>
    <option value="ISO">ISO</option>
  </select>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'

export type Standard = 'FAO' | 'ASABE' | 'ISO'

const props = defineProps<{
  modelValue: Standard
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: Standard): void
}>()

const selected = ref<Standard>(props.modelValue)

watch(() => props.modelValue, (val) => {
  selected.value = val
})

function onChange() {
  emit('update:modelValue', selected.value)
}
</script>