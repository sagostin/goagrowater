<template>
  <div class="max-w-7xl mx-auto px-4 py-8">
    <div class="flex items-center gap-4 mb-6">
      <router-link :to="`/projects/${projectId}`" class="text-gray-500">← Back</router-link>
      <h1 class="text-3xl font-bold">Irrigation Design — {{ parcel?.name }}</h1>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
      <div class="lg:col-span-2 space-y-6">
        <div class="bg-white rounded-lg shadow p-6">
          <h2 class="text-lg font-semibold mb-4">Crop & Soil</h2>
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">Crop</label>
              <select v-model="selectedCrop" class="w-full border rounded px-3 py-2" @change="loadCropData">
                <option value="">Select crop</option>
                <option v-for="crop in irrigationStore.crops" :key="crop.id" :value="crop.id">{{ crop.name }}</option>
              </select>
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">Soil Type</label>
              <select v-model="selectedSoil" class="w-full border rounded px-3 py-2">
                <option value="">Select soil</option>
                <option v-for="soil in irrigationStore.soils" :key="soil.id" :value="soil.id">{{ soil.name }}</option>
              </select>
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">Row Spacing (m)</label>
              <input v-model="params.rowSpacingM" type="number" step="0.1" class="w-full border rounded px-3 py-2" />
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">Plant Spacing (m)</label>
              <input v-model="params.plantSpacingM" type="number" step="0.1" class="w-full border rounded px-3 py-2" />
            </div>
          </div>
        </div>

        <div class="bg-white rounded-lg shadow p-6">
          <h2 class="text-lg font-semibold mb-4">Irrigation System</h2>
          <div class="grid grid-cols-2 md:grid-cols-4 gap-3">
            <button v-for="sys in systemTypes" :key="sys.value" @click="params.systemType = sys.value"
              :class="params.systemType === sys.value ? 'bg-emerald-100 border-emerald-600' : ''"
              class="border rounded-lg p-3 text-center hover:bg-gray-50">
              <div class="text-2xl mb-1">{{ sys.icon }}</div>
              <div class="text-xs font-medium">{{ sys.label }}</div>
            </button>
          </div>
          <div class="mt-4 grid grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">Emitter Flow (L/h)</label>
              <input v-model="params.emitterFlowLH" type="number" step="0.1" class="w-full border rounded px-3 py-2" />
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">Emitter Spacing (m)</label>
              <input v-model="params.emitterSpacingM" type="number" step="0.1" class="w-full border rounded px-3 py-2" />
            </div>
          </div>
        </div>

        <div class="bg-white rounded-lg shadow p-6">
          <div class="flex justify-between items-center mb-4">
            <h2 class="text-lg font-semibold">Hydraulic Design</h2>
            <div class="flex gap-2">
              <select v-model="activeStandard" class="text-sm border rounded px-2 py-1">
                <option value="FAO">FAO</option>
                <option value="ASABE">ASABE</option>
                <option value="ISO">ISO</option>
              </select>
              <button @click="runDesign" class="bg-emerald-600 text-white px-4 py-1 rounded text-sm hover:bg-emerald-700">
                Run Design
              </button>
            </div>
          </div>
          <div v-if="irrigationStore.designResult" class="space-y-4">
            <div class="grid grid-cols-3 gap-4 text-center">
              <div class="bg-gray-50 rounded p-3">
                <div class="text-2xl font-bold text-emerald-600">{{ irrigationStore.designResult.peak_daily_demand_lpd?.toFixed(0) }}</div>
                <div class="text-xs text-gray-500">Peak Demand (L/day)</div>
              </div>
              <div class="bg-gray-50 rounded p-3">
                <div class="text-2xl font-bold text-emerald-600">{{ irrigationStore.designResult.design_flow_rate_lh?.toFixed(0) }}</div>
                <div class="text-xs text-gray-500">Design Flow (L/h)</div>
              </div>
              <div class="bg-gray-50 rounded p-3">
                <div class="text-2xl font-bold text-emerald-600">{{ irrigationStore.designResult.total_dynamic_head_m?.toFixed(1) }}</div>
                <div class="text-xs text-gray-500">TDH (m)</div>
              </div>
            </div>
            <div v-if="irrigationStore.designResult.pipe_segments?.length" class="overflow-x-auto">
              <table class="w-full text-sm">
                <thead class="bg-gray-50">
                  <tr>
                    <th class="px-2 py-1 text-left">Segment</th>
                    <th class="px-2 py-1 text-right">Diameter</th>
                    <th class="px-2 py-1 text-right">Length</th>
                    <th class="px-2 py-1 text-right">Flow</th>
                    <th class="px-2 py-1 text-right">Velocity</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="(seg, i) in irrigationStore.designResult.pipe_segments" :key="i" class="border-b">
                    <td class="px-2 py-1">{{ seg.type || 'Lateral' }}</td>
                    <td class="px-2 py-1 text-right">{{ seg.diameter_mm }} mm</td>
                    <td class="px-2 py-1 text-right">{{ seg.length_m?.toFixed(1) }} m</td>
                    <td class="px-2 py-1 text-right">{{ seg.flow_lps?.toFixed(2) }} L/s</td>
                    <td class="px-2 py-1 text-right" :class="seg.velocity_ms > 1.5 ? 'text-yellow-600' : 'text-green-600'">
                      {{ seg.velocity_ms?.toFixed(2) }} m/s
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
            <div v-if="irrigationStore.designResult.warnings?.length" class="bg-yellow-50 border border-yellow-200 rounded p-3">
              <p class="text-sm text-yellow-800" v-for="w in irrigationStore.designResult.warnings" :key="w">{{ w }}</p>
            </div>
          </div>
          <div v-else class="text-center py-8 text-gray-400">
            Run the design engine to see results
          </div>
        </div>

        <AdvancedSliders :visible="true" @update="onExpertUpdate" />

        <div class="bg-white rounded-lg shadow p-6">
          <div class="flex justify-between items-center mb-4">
            <h2 class="text-lg font-semibold">Weather & Water Budget</h2>
            <button @click="loadWeather" :disabled="loadingWeather" class="bg-blue-600 text-white px-4 py-1 rounded text-sm hover:bg-blue-700 disabled:opacity-50">
              {{ loadingWeather ? 'Loading...' : 'Fetch Weather' }}
            </button>
          </div>
          <div v-if="irrigationStore.weatherData" class="space-y-4">
            <div class="grid grid-cols-4 gap-4 text-center">
              <div class="bg-blue-50 rounded p-3">
                <div class="text-lg font-bold text-blue-600">{{ irrigationStore.weatherData.latitude?.toFixed(2) }}°, {{ irrigationStore.weatherData.longitude?.toFixed(2) }}°</div>
                <div class="text-xs text-gray-500">Location</div>
              </div>
              <div v-if="irrigationStore.weatherData.climate" class="bg-blue-50 rounded p-3">
                <div class="text-lg font-bold text-blue-600">{{ irrigationStore.weatherData.climate.annual_rainfall_mm?.toFixed(0) }} mm</div>
                <div class="text-xs text-gray-500">Annual Rainfall</div>
              </div>
              <div v-if="irrigationStore.weatherData.climate" class="bg-blue-50 rounded p-3">
                <div class="text-lg font-bold text-blue-600">{{ irrigationStore.weatherData.climate.et0_mm_year?.toFixed(0) }} mm</div>
                <div class="text-xs text-gray-500">Annual ET₀</div>
              </div>
              <div v-if="irrigationStore.weatherData.climate" class="bg-blue-50 rounded p-3">
                <div class="text-lg font-bold text-blue-600">{{ irrigationStore.weatherData.climate.frost_days }}</div>
                <div class="text-xs text-gray-500">Frost Days/Year</div>
              </div>
            </div>
            <div v-if="irrigationStore.dailyBalance.length > 0" class="max-h-60 overflow-y-auto">
              <table class="w-full text-sm">
                <thead class="bg-gray-50 sticky top-0">
                  <tr>
                    <th class="px-2 py-1 text-left">Date</th>
                    <th class="px-2 py-1 text-right">ET₀ (mm)</th>
                    <th class="px-2 py-1 text-right">Rain (mm)</th>
                    <th class="px-2 py-1 text-right">Balance (mm)</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="day in irrigationStore.dailyBalance.slice(0, 30)" :key="day.date" class="border-b">
                    <td class="px-2 py-1">{{ day.date }}</td>
                    <td class="px-2 py-1 text-right">{{ day.crop_et_mm?.toFixed(1) }}</td>
                    <td class="px-2 py-1 text-right">{{ day.rainfall_mm?.toFixed(1) }}</td>
                    <td class="px-2 py-1 text-right" :class="day.deficit_mm > 0 ? 'text-red-600' : 'text-green-600'">{{ (day.deficit_mm >= 0 ? '+' : '') + (day.deficit_mm?.toFixed(1) || '0') }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
          <div v-else class="text-center py-8 text-gray-400">
            Click "Fetch Weather" to load climate data
          </div>
        </div>
      </div>

      <div class="space-y-6">
        <div class="bg-white rounded-lg shadow p-6">
          <h2 class="text-lg font-semibold mb-4">Equipment</h2>
          <button class="w-full border border-dashed border-gray-300 rounded p-3 text-sm text-gray-500 hover:border-emerald-500 hover:text-emerald-600">
            + Add Equipment
          </button>
        </div>

        <div class="bg-white rounded-lg shadow p-6">
          <h2 class="text-lg font-semibold mb-4">Export</h2>
          <div class="space-y-2">
            <button @click="exportPDF" class="w-full border rounded px-4 py-2 text-sm hover:bg-gray-50">Export PDF Report</button>
            <button @click="exportCSV" class="w-full border rounded px-4 py-2 text-sm hover:bg-gray-50">Export Material List (CSV)</button>
            <button class="w-full border rounded px-4 py-2 text-sm hover:bg-gray-50">Export GeoJSON</button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useIrrigationStore } from '../stores/irrigation'
import { useProjectStore } from '../stores/project'
import AdvancedSliders from '../components/design/AdvancedSliders.vue'
import type { ExpertParams } from '../components/design/AdvancedSliders.vue'
import axios from 'axios'

const route = useRoute()
const irrigationStore = useIrrigationStore()
const projectStore = useProjectStore()

const projectId = route.params.id as string
const parcelId = route.params.pid as string

const parcel = ref<any>(null)
const selectedCrop = ref('')
const selectedSoil = ref('')
const activeStandard = ref('FAO')
const loadingWeather = ref(false)
const expertParams = ref<ExpertParams | null>(null)

const params = ref({
  systemType: 'drip',
  emitterFlowLH: 2.0,
  emitterSpacingM: 0.5,
  rowSpacingM: 3.0,
  plantSpacingM: 1.5,
})

const systemTypes = [
  { value: 'drip', label: 'Drip', icon: '💧' },
  { value: 'micro_sprinkler', label: 'Micro-Sprinkler', icon: '🌧' },
  { value: 'impact_sprinkler', label: 'Impact', icon: '⛲' },
  { value: 'center_pivot', label: 'Center Pivot', icon: '🔄' },
]

onMounted(async () => {
  await irrigationStore.fetchCrops()
  await irrigationStore.fetchSoils()

  const { data } = await axios.get(`/api/v1/projects/${projectId}/parcels/${parcelId}`)
  parcel.value = data.parcel

  await irrigationStore.fetchDailyWaterBalance(projectId)
})

function onExpertUpdate(params: ExpertParams) {
  expertParams.value = params
}

async function loadCropData() {
  if (!selectedCrop.value) return
  const crop = irrigationStore.crops.find(c => c.id === selectedCrop.value)
  if (crop) {
    params.value.rowSpacingM = (crop.row_spacing_min_m + crop.row_spacing_max_m) / 2
    params.value.plantSpacingM = (crop.plant_spacing_min_m + crop.plant_spacing_max_m) / 2
  }
}

async function runDesign() {
  const payload: any = {
    ...params.value,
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

async function exportPDF() {
  window.open(`/api/v1/projects/${projectId}/design/${parcelId}/export-pdf`, '_blank')
}

async function exportCSV() {
  window.open(`/api/v1/projects/${projectId}/design/${parcelId}/export-csv`, '_blank')
}
</script>
