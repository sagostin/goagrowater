<template>
  <div class="bg-white rounded-lg shadow p-6">
    <div class="flex justify-between items-center mb-4">
      <h2 class="text-lg font-semibold">Weather & Water Budget</h2>
      <button
        @click="$emit('fetch-weather')"
        :disabled="loading"
        class="bg-blue-600 text-white px-4 py-1 rounded text-sm hover:bg-blue-700 disabled:opacity-50"
      >
        {{ loading ? 'Loading...' : 'Fetch Weather' }}
      </button>
    </div>

    <div v-if="weatherData" class="space-y-4">
      <div class="grid grid-cols-4 gap-4 text-center">
        <div class="bg-blue-50 rounded p-3">
          <div class="text-lg font-bold text-blue-600">
            {{ weatherData.latitude?.toFixed(2) }}°, {{ weatherData.longitude?.toFixed(2) }}°
          </div>
          <div class="text-xs text-gray-500">Location</div>
        </div>
        <div v-if="weatherData.climate" class="bg-blue-50 rounded p-3">
          <div class="text-lg font-bold text-blue-600">
            {{ weatherData.climate.annual_rainfall_mm?.toFixed(0) }} mm
          </div>
          <div class="text-xs text-gray-500">Annual Rainfall</div>
        </div>
        <div v-if="weatherData.climate" class="bg-blue-50 rounded p-3">
          <div class="text-lg font-bold text-blue-600">
            {{ weatherData.climate.et0_mm_year?.toFixed(0) }} mm
          </div>
          <div class="text-xs text-gray-500">Annual ET₀</div>
        </div>
        <div v-if="weatherData.climate" class="bg-blue-50 rounded p-3">
          <div class="text-lg font-bold text-blue-600">
            {{ weatherData.climate.frost_days }}
          </div>
          <div class="text-xs text-gray-500">Frost Days/Year</div>
        </div>
      </div>

      <div v-if="dailyBalance.length > 0" class="max-h-60 overflow-y-auto">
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
            <tr v-for="day in displayedDays" :key="day.date" class="border-b">
              <td class="px-2 py-1">{{ day.date }}</td>
              <td class="px-2 py-1 text-right">{{ day.crop_et_mm?.toFixed(1) }}</td>
              <td class="px-2 py-1 text-right">{{ day.rainfall_mm?.toFixed(1) }}</td>
              <td class="px-2 py-1 text-right" :class="day.deficit_mm > 0 ? 'text-red-600' : 'text-green-600'">
                {{ (day.deficit_mm >= 0 ? '+' : '') + (day.deficit_mm?.toFixed(1) || '0') }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <div v-else class="text-center py-8 text-gray-400">
      Click "Fetch Weather" to load climate data
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { WeatherData, DailyWaterBalance } from '../../stores/irrigation'

const props = defineProps<{
  weatherData: WeatherData | null
  dailyBalance: DailyWaterBalance[]
  loading?: boolean
}>()

defineEmits<{
  (e: 'fetch-weather'): void
}>()

const displayedDays = computed(() => props.dailyBalance.slice(0, 30))
</script>