<template>
  <div class="max-w-7xl mx-auto px-4 py-8">
    <div class="flex items-center gap-4 mb-6">
      <router-link :to="`/projects/${projectId}`" class="text-gray-500">← Back</router-link>
      <h1 class="text-3xl font-bold">Irrigation Design — {{ parcel?.name }}</h1>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
      <div class="lg:col-span-2 space-y-6">
        <CropEditor
          ref="cropEditorRef"
          @update="onCropUpdate"
        />

        <IrrigationTypeSelector
          ref="irrigationTypeRef"
          @update="onIrrigationUpdate"
        />

        <PipeSizer :design="irrigationStore.designResult">
          <template #actions>
            <StandardPicker v-model="activeStandard" />
            <button @click="runDesign" class="bg-emerald-600 text-white px-4 py-1 rounded text-sm hover:bg-emerald-700">
              Run Design
            </button>
          </template>
        </PipeSizer>

        <AdvancedSliders :visible="true" @update="onExpertUpdate" />

        <WaterBudget
          :weather-data="irrigationStore.weatherData"
          :daily-balance="irrigationStore.dailyBalance"
          :loading="loadingWeather"
          @fetch-weather="loadWeather"
        />
      </div>

      <div class="space-y-6">
        <EquipmentSelector
          :project-id="projectId"
          :selected-equipment="selectedEquipment"
          @add="onAddEquipment"
          @remove="onRemoveEquipment"
        />

        <DataExport
          :project-id="projectId"
          :parcel-id="parcelId"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useIrrigationStore } from '../stores/irrigation'
import { useEquipmentStore } from '../stores/equipment'
import CropEditor from '../components/design/CropEditor.vue'
import IrrigationTypeSelector from '../components/design/IrrigationTypeSelector.vue'
import PipeSizer from '../components/design/PipeSizer.vue'
import WaterBudget from '../components/design/WaterBudget.vue'
import EquipmentSelector from '../components/design/EquipmentSelector.vue'
import DataExport from '../components/shared/DataExport.vue'
import StandardPicker from '../components/shared/StandardPicker.vue'
import AdvancedSliders from '../components/design/AdvancedSliders.vue'
import type { ExpertParams } from '../components/design/AdvancedSliders.vue'
import axios from 'axios'

const route = useRoute()
const irrigationStore = useIrrigationStore()
const equipmentStore = useEquipmentStore()

const projectId = route.params.id as string
const parcelId = route.params.pid as string

const parcel = ref<any>(null)
const activeStandard = ref<'FAO' | 'ASABE' | 'ISO'>('FAO')
const loadingWeather = ref(false)
const expertParams = ref<ExpertParams | null>(null)
const selectedEquipment = ref<any[]>([])

const cropEditorRef = ref<InstanceType<typeof CropEditor> | null>(null)
const irrigationTypeRef = ref<InstanceType<typeof IrrigationTypeSelector> | null>(null)

const designParams = ref({
  systemType: 'drip',
  emitterFlowLH: 2.0,
  emitterSpacingM: 0.5,
  rowSpacingM: 3.0,
  plantSpacingM: 1.5,
  cropId: '',
  soilId: '',
})

onMounted(async () => {
  await irrigationStore.fetchCrops()
  await irrigationStore.fetchSoils()
  await equipmentStore.fetchProjectEquipment(projectId)

  const { data } = await axios.get(`/api/v1/projects/${projectId}/parcels/${parcelId}`)
  parcel.value = data.parcel

  await irrigationStore.fetchDailyWaterBalance(projectId)
  selectedEquipment.value = equipmentStore.selectedProfiles
})

function onCropUpdate(params: { cropId: string; soilId: string; rowSpacingM: number; plantSpacingM: number }) {
  designParams.value.cropId = params.cropId
  designParams.value.soilId = params.soilId
  designParams.value.rowSpacingM = params.rowSpacingM
  designParams.value.plantSpacingM = params.plantSpacingM
}

function onIrrigationUpdate(params: { systemType: string; emitterFlowLH: number; emitterSpacingM: number }) {
  designParams.value.systemType = params.systemType
  designParams.value.emitterFlowLH = params.emitterFlowLH
  designParams.value.emitterSpacingM = params.emitterSpacingM
}

function onExpertUpdate(params: ExpertParams) {
  expertParams.value = params
}

async function runDesign() {
  const payload: any = {
    system_type: designParams.value.systemType,
    emitter_flow_lh: designParams.value.emitterFlowLH,
    emitter_spacing_m: designParams.value.emitterSpacingM,
    row_spacing_m: designParams.value.rowSpacingM,
    plant_spacing_m: designParams.value.plantSpacingM,
    crop_id: designParams.value.cropId,
    soil_id: designParams.value.soilId,
    standard: activeStandard.value,
  }
  if (expertParams.value) {
    payload.maxVelocityMs = expertParams.value.maxVelocityMs
    payload.minPressureKpa = expertParams.value.minPressureKpa
    payload.maxLateralLengthM = expertParams.value.maxLateralLengthM
    payload.applicationEfficiency = expertParams.value.applicationEfficiency
    payload.fittingLossFactor = expertParams.value.fittingLossFactor
  }
  await irrigationStore.runDesign(projectId, parcelId, payload)
}

async function loadWeather() {
  loadingWeather.value = true
  try {
    await irrigationStore.fetchWeather(projectId)
    await irrigationStore.fetchDailyWaterBalance(projectId)
  } finally {
    loadingWeather.value = false
  }
}

async function onAddEquipment(profileId: string) {
  await equipmentStore.addEquipment(projectId, profileId)
  selectedEquipment.value = equipmentStore.selectedProfiles
}

async function onRemoveEquipment(equipmentId: string) {
  await equipmentStore.removeEquipment(projectId, equipmentId)
  selectedEquipment.value = equipmentStore.selectedProfiles
}
</script>