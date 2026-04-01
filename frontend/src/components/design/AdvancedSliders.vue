<template>
  <div v-if="visible" class="bg-white rounded-lg shadow p-6">
    <div class="flex justify-between items-center mb-4">
      <h2 class="text-lg font-semibold">Expert Mode</h2>
      <label class="flex items-center gap-2 text-sm">
        <input type="checkbox" v-model="enabled" class="rounded" />
        Enable
      </label>
    </div>
    
    <div v-if="enabled" class="space-y-4">
      <div class="grid grid-cols-2 gap-4">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            Max Velocity (m/s)
            <span class="text-gray-400 font-normal text-xs ml-1">{{ maxVelocityMs }}</span>
          </label>
          <input 
            v-model.number="maxVelocityMs" 
            type="range" 
            min="0.5" 
            max="3.0" 
            step="0.1"
            class="w-full"
          />
          <div class="flex justify-between text-xs text-gray-400 mt-1">
            <span>0.5</span>
            <span>3.0</span>
          </div>
        </div>

        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            Min Pressure (kPa)
            <span class="text-gray-400 font-normal text-xs ml-1">{{ minPressureKpa }}</span>
          </label>
          <input 
            v-model.number="minPressureKpa" 
            type="range" 
            min="30" 
            max="150" 
            step="5"
            class="w-full"
          />
          <div class="flex justify-between text-xs text-gray-400 mt-1">
            <span>30</span>
            <span>150</span>
          </div>
        </div>

        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            Max Lateral Length (m)
            <span class="text-gray-400 font-normal text-xs ml-1">{{ maxLateralLengthM }}</span>
          </label>
          <input 
            v-model.number="maxLateralLengthM" 
            type="range" 
            min="50" 
            max="300" 
            step="10"
            class="w-full"
          />
          <div class="flex justify-between text-xs text-gray-400 mt-1">
            <span>50</span>
            <span>300</span>
          </div>
        </div>

        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            Application Efficiency
            <span class="text-gray-400 font-normal text-xs ml-1">{{ (applicationEfficiency * 100).toFixed(0) }}%</span>
          </label>
          <input 
            v-model.number="applicationEfficiency" 
            type="range" 
            min="0.5" 
            max="0.95" 
            step="0.05"
            class="w-full"
          />
          <div class="flex justify-between text-xs text-gray-400 mt-1">
            <span>50%</span>
            <span>95%</span>
          </div>
        </div>

        <div class="col-span-2">
          <label class="block text-sm font-medium text-gray-700 mb-1">
            Fitting Loss Factor
            <span class="text-gray-400 font-normal text-xs ml-1">{{ fittingLossFactor.toFixed(2) }}</span>
          </label>
          <input 
            v-model.number="fittingLossFactor" 
            type="range" 
            min="1.0" 
            max="1.5" 
            step="0.05"
            class="w-full"
          />
          <div class="flex justify-between text-xs text-gray-400 mt-1">
            <span>1.0 (min)</span>
            <span>1.5 (max)</span>
          </div>
        </div>
      </div>

      <div class="bg-yellow-50 border border-yellow-200 rounded p-3">
        <p class="text-sm text-yellow-800">
          Expert mode adjusts hydraulic parameters. Changes may significantly affect pipe sizing and pump requirements.
        </p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, computed } from 'vue'

const props = defineProps<{
  visible: boolean
}>()

const emit = defineEmits<{
  (e: 'update', params: ExpertParams): void
}>()

const enabled = ref(false)
const maxVelocityMs = ref(1.5)
const minPressureKpa = ref(70)
const maxLateralLengthM = ref(150)
const applicationEfficiency = ref(0.9)
const fittingLossFactor = ref(1.15)

const expertParams = computed<ExpertParams>(() => ({
  maxVelocityMs: maxVelocityMs.value,
  minPressureKpa: minPressureKpa.value,
  maxLateralLengthM: maxLateralLengthM.value,
  applicationEfficiency: applicationEfficiency.value,
  fittingLossFactor: fittingLossFactor.value,
}))

watch([enabled, maxVelocityMs, minPressureKpa, maxLateralLengthM, applicationEfficiency, fittingLossFactor], () => {
  if (enabled.value) {
    emit('update', expertParams.value)
  }
})

watch(enabled, (val) => {
  if (!val) {
    emit('update', {
      maxVelocityMs: 1.5,
      minPressureKpa: 70,
      maxLateralLengthM: 150,
      applicationEfficiency: 0.9,
      fittingLossFactor: 1.15,
    })
  }
})

export interface ExpertParams {
  maxVelocityMs: number
  minPressureKpa: number
  maxLateralLengthM: number
  applicationEfficiency: number
  fittingLossFactor: number
}
</script>