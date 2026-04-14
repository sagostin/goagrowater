<template>
  <div class="flex items-center gap-2">
    <select
      v-model="selectedSource"
      @change="onSourceChange"
      class="text-sm border rounded px-2 py-1"
    >
      <option value="osm">OpenStreetMap</option>
      <option value="satellite">Satellite</option>
      <option value="custom">Custom WMS</option>
    </select>
    <input
      v-if="selectedSource === 'custom'"
      v-model="customUrl"
      @change="onSourceChange"
      type="text"
      placeholder="WMS URL..."
      class="text-sm border rounded px-2 py-1 w-48"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { useMapStore, TileSourceKey } from '../../stores/map'

const mapStore = useMapStore()
const selectedSource = ref<TileSourceKey>(mapStore.tileSource)
const customUrl = ref(mapStore.customTileUrl)

watch(() => mapStore.tileSource, (source) => {
  selectedSource.value = source
})

function onSourceChange() {
  mapStore.setTileSource(selectedSource.value, customUrl.value)
}
</script>