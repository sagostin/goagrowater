<template>
  <div class="bg-white rounded-lg shadow p-6">
    <div class="flex justify-between items-center mb-4">
      <h2 class="text-lg font-semibold">Hydraulic Design</h2>
      <slot name="actions"></slot>
    </div>

    <div v-if="design" class="space-y-4">
      <div class="grid grid-cols-3 gap-4 text-center">
        <div class="bg-gray-50 rounded p-3">
          <div class="text-2xl font-bold text-emerald-600">{{ design.peak_daily_demand_lpd?.toFixed(0) }}</div>
          <div class="text-xs text-gray-500">Peak Demand (L/day)</div>
        </div>
        <div class="bg-gray-50 rounded p-3">
          <div class="text-2xl font-bold text-emerald-600">{{ design.design_flow_rate_lh?.toFixed(0) }}</div>
          <div class="text-xs text-gray-500">Design Flow (L/h)</div>
        </div>
        <div class="bg-gray-50 rounded p-3">
          <div class="text-2xl font-bold text-emerald-600">{{ design.total_dynamic_head_m?.toFixed(1) }}</div>
          <div class="text-xs text-gray-500">TDH (m)</div>
        </div>
      </div>

      <div v-if="design.pipe_segments?.length" class="overflow-x-auto">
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
            <tr v-for="(seg, i) in design.pipe_segments" :key="i" class="border-b">
              <td class="px-2 py-1">{{ seg.type || 'Lateral' }}</td>
              <td class="px-2 py-1 text-right">{{ seg.diameter_mm }} mm</td>
              <td class="px-2 py-1 text-right">{{ seg.length_m?.toFixed(1) }} m</td>
              <td class="px-2 py-1 text-right">{{ seg.flow_lps?.toFixed(2) }} L/s</td>
              <td class="px-2 py-1 text-right" :class="velocityClass(seg.velocity_ms)">
                {{ seg.velocity_ms?.toFixed(2) }} m/s
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div v-if="design.warnings?.length" class="bg-yellow-50 border border-yellow-200 rounded p-3">
        <p class="text-sm text-yellow-800" v-for="(w, i) in design.warnings" :key="i">{{ w }}</p>
      </div>
    </div>

    <div v-else class="text-center py-8 text-gray-400">
      Run the design engine to see results
    </div>
  </div>
</template>

<script setup lang="ts">
import type { IrrigationDesign } from '../../stores/irrigation'

defineProps<{
  design: IrrigationDesign | null
}>()

function velocityClass(velocity: number | undefined): string {
  if (velocity === undefined) return ''
  return velocity > 1.5 ? 'text-yellow-600' : 'text-green-600'
}
</script>