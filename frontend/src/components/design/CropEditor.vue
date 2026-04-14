<template>
  <div class="bg-white rounded-lg shadow p-6">
    <h2 class="text-lg font-semibold mb-4">Crop & Soil</h2>
    <div class="grid grid-cols-2 gap-4">
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">Crop</label>
        <select v-model="selectedCrop" @change="onCropChange" class="w-full border rounded px-3 py-2">
          <option value="">Select crop</option>
          <option v-for="crop in crops" :key="crop.id" :value="crop.id">
            {{ crop.name }}
          </option>
        </select>
      </div>
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">Soil Type</label>
        <select v-model="selectedSoil" class="w-full border rounded px-3 py-2">
          <option value="">Select soil</option>
          <option v-for="soil in soils" :key="soil.id" :value="soil.id">
            {{ soil.name }}
          </option>
        </select>
      </div>
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">Row Spacing (m)</label>
        <input v-model="rowSpacing" type="number" step="0.1" class="w-full border rounded px-3 py-2" />
      </div>
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">Plant Spacing (m)</label>
        <input v-model="plantSpacing" type="number" step="0.1" class="w-full border rounded px-3 py-2" />
      </div>
    </div>
    <div v-if="selectedCropData" class="mt-4 text-sm text-gray-600 grid grid-cols-3 gap-2">
      <div>
        <span class="font-medium">Root Depth:</span> {{ selectedCropData.root_depth_cm }} cm
      </div>
      <div>
        <span class="font-medium">Peak ET:</span> {{ selectedCropData.peak_et_mm_day }} mm/day
      </div>
      <div>
        <span class="font-medium">Allowable Deficit:</span> {{ selectedCropData.allowable_deficit }}%
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useIrrigationStore, Crop, SoilType } from '../../stores/irrigation'

const emit = defineEmits<{
  (e: 'update', params: { cropId: string; soilId: string; rowSpacingM: number; plantSpacingM: number }): void
}>()

const irrigationStore = useIrrigationStore()

const selectedCrop = ref('')
const selectedSoil = ref('')
const rowSpacing = ref(3.0)
const plantSpacing = ref(1.5)

const crops = computed(() => irrigationStore.crops)
const soils = computed(() => irrigationStore.soils)
const selectedCropData = computed(() => crops.value.find(c => c.id === selectedCrop.value))

watch([selectedCrop, selectedSoil, rowSpacing, plantSpacing], () => {
  emit('update', {
    cropId: selectedCrop.value,
    soilId: selectedSoil.value,
    rowSpacingM: rowSpacing.value,
    plantSpacingM: plantSpacing.value,
  })
})

function onCropChange() {
  const crop = selectedCropData.value
  if (crop) {
    rowSpacing.value = (crop.row_spacing_min_m + crop.row_spacing_max_m) / 2
    plantSpacing.value = (crop.plant_spacing_min_m + crop.plant_spacing_max_m) / 2
  }
}

function setValues(cropId: string, soilId: string, rowSpM: number, plantSpM: number) {
  selectedCrop.value = cropId
  selectedSoil.value = soilId
  rowSpacing.value = rowSpM
  plantSpacing.value = plantSpM
}

defineExpose({
  setValues,
  getValues: () => ({
    cropId: selectedCrop.value,
    soilId: selectedSoil.value,
    rowSpacingM: rowSpacing.value,
    plantSpacingM: plantSpacing.value,
  }),
})
</script>