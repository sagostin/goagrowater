<template>
  <div class="bg-white rounded-lg shadow p-6">
    <h2 class="text-lg font-semibold mb-4">Irrigation System</h2>
    <div class="grid grid-cols-2 md:grid-cols-4 gap-3">
      <button
        v-for="sys in systemTypes"
        :key="sys.value"
        @click="selectSystem(sys.value)"
        :class="selectedType === sys.value ? 'bg-emerald-100 border-emerald-600' : ''"
        class="border rounded-lg p-3 text-center hover:bg-gray-50"
      >
        <div class="text-2xl mb-1">{{ sys.icon }}</div>
        <div class="text-xs font-medium">{{ sys.label }}</div>
      </button>
    </div>
    <div class="mt-4 grid grid-cols-2 gap-4">
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">Emitter Flow (L/h)</label>
        <input v-model="emitterFlow" type="number" step="0.1" class="w-full border rounded px-3 py-2" />
      </div>
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">Emitter Spacing (m)</label>
        <input v-model="emitterSpacing" type="number" step="0.1" class="w-full border rounded px-3 py-2" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'

export interface IrrigationParams {
  systemType: string
  emitterFlowLH: number
  emitterSpacingM: number
}

const emit = defineEmits<{
  (e: 'update', params: IrrigationParams): void
}>()

const systemTypes = [
  { value: 'drip', label: 'Drip', icon: '💧' },
  { value: 'micro_sprinkler', label: 'Micro-Sprinkler', icon: '🌧' },
  { value: 'impact_sprinkler', label: 'Impact', icon: '⛲' },
  { value: 'center_pivot', label: 'Center Pivot', icon: '🔄' },
]

const selectedType = ref('drip')
const emitterFlow = ref(2.0)
const emitterSpacing = ref(0.5)

watch([selectedType, emitterFlow, emitterSpacing], () => {
  emit('update', {
    systemType: selectedType.value,
    emitterFlowLH: emitterFlow.value,
    emitterSpacingM: emitterSpacing.value,
  })
})

function selectSystem(type: string) {
  selectedType.value = type
}

defineExpose({
  setValues: (params: IrrigationParams) => {
    selectedType.value = params.systemType
    emitterFlow.value = params.emitterFlowLH
    emitterSpacing.value = params.emitterSpacingM
  },
  getValues: (): IrrigationParams => ({
    systemType: selectedType.value,
    emitterFlowLH: emitterFlow.value,
    emitterSpacingM: emitterSpacing.value,
  }),
})
</script>