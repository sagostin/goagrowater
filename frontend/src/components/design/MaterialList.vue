<template>
  <div class="bg-white rounded-lg shadow p-6">
    <h2 class="text-lg font-semibold mb-4">Material List</h2>

    <div v-if="materials.length > 0" class="space-y-4">
      <div class="overflow-x-auto">
        <table class="w-full text-sm">
          <thead class="bg-gray-50">
            <tr>
              <th class="px-2 py-1 text-left">Item</th>
              <th class="px-2 py-1 text-right">Quantity</th>
              <th class="px-2 py-1 text-right">Unit</th>
              <th class="px-2 py-1 text-right">Est. Cost</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(item, i) in materials" :key="i" class="border-b">
              <td class="px-2 py-1">{{ item.name }}</td>
              <td class="px-2 py-1 text-right">{{ item.quantity?.toFixed(1) }}</td>
              <td class="px-2 py-1 text-right">{{ item.unit }}</td>
              <td class="px-2 py-1 text-right">${{ item.cost?.toFixed(2) || '0.00' }}</td>
            </tr>
          </tbody>
          <tfoot class="bg-gray-50 font-semibold">
            <tr>
              <td class="px-2 py-1" colspan="3">Estimated Total</td>
              <td class="px-2 py-1 text-right">${{ totalCost.toFixed(2) }}</td>
            </tr>
          </tfoot>
        </table>
      </div>
    </div>

    <div v-else class="text-center py-8 text-gray-400">
      No materials estimated yet
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

export interface MaterialItem {
  name: string
  quantity: number
  unit: string
  cost?: number
}

const props = defineProps<{
  materials: MaterialItem[]
}>()

const totalCost = computed(() => {
  return props.materials.reduce((sum, item) => sum + (item.cost || 0), 0)
})
</script>