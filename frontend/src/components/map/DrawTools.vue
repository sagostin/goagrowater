<template>
  <RoleGate :requires="['engineer']">
    <div class="bg-white rounded-lg shadow p-3 z-[1000]">
      <p class="text-xs text-gray-500 mb-2">Draw Tools</p>
      <div class="flex flex-col gap-1">
        <button
          @click="setMode('polygon')"
          :class="activeMode === 'polygon' ? 'bg-emerald-100' : ''"
          class="text-sm px-3 py-1 border rounded hover:bg-gray-50"
        >
          Parcel
        </button>
        <button
          @click="setMode('polyline')"
          :class="activeMode === 'polyline' ? 'bg-emerald-100' : ''"
          class="text-sm px-3 py-1 border rounded hover:bg-gray-50"
        >
          Row/Path
        </button>
        <button
          @click="setMode('marker')"
          :class="activeMode === 'marker' ? 'bg-emerald-100' : ''"
          class="text-sm px-3 py-1 border rounded hover:bg-gray-50"
        >
          Marker
        </button>
        <button
          @click="setMode(null)"
          class="text-sm px-3 py-1 border rounded hover:bg-gray-50"
        >
          Select
        </button>
      </div>
    </div>
  </RoleGate>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import L from 'leaflet'
import RoleGate from '../shared/RoleGate.vue'
import { useMapStore } from '../../stores/map'

const props = defineProps<{
  map: L.Map | null
  drawControl: L.Control.Draw | null
}>()

const emit = defineEmits<{
  (e: 'mode-change', mode: string | null): void
}>()

const mapStore = useMapStore()
const activeMode = ref<string | null>(null)

watch(() => mapStore.drawMode, (mode) => {
  activeMode.value = mode
})

function setMode(mode: string | null) {
  activeMode.value = mode
  mapStore.setDrawMode(mode)
  emit('mode-change', mode)

  if (!props.map || !props.drawControl) return

  const toolbar = (props.drawControl as any)._toolbars?.draw
  if (!toolbar) return

  if (mode === null) {
    toolbar.polygon?.handler?.disable()
    toolbar.polyline?.handler?.disable()
    toolbar.marker?.handler?.disable()
    return
  }

  toolbar.polygon?.handler?.disable()
  toolbar.polyline?.handler?.disable()
  toolbar.marker?.handler?.disable()

  if (mode === 'polygon') {
    toolbar.polygon?.handler?.enable()
  } else if (mode === 'polyline') {
    toolbar.polyline?.handler?.enable()
  } else if (mode === 'marker') {
    toolbar.marker?.handler?.enable()
  }
}
</script>