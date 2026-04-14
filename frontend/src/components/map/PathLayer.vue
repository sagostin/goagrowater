<template>
  <div></div>
</template>

<script setup lang="ts">
import { watch } from 'vue'
import L from 'leaflet'

export interface FieldPathData {
  id: string
  path_type: 'row' | 'headland' | 'access_road' | 'service_path' | 'fire_break' | 'drainage'
  geometry: GeoJSON.Geometry
  width_m: number
  purpose?: string
}

const props = defineProps<{
  map: L.Map | null
  paths: FieldPathData[]
  visible: boolean
}>()

const pathColors: Record<string, string> = {
  row: '#6366f1',
  headland: '#8b5cf6',
  access_road: '#78716c',
  service_path: '#a8a29e',
  fire_break: '#ef4444',
  drainage: '#0ea5e9',
}

const pathLayers = new Map<string, L.GeoJSON>()

watch([() => props.paths, () => props.visible], () => {
  renderPaths()
}, { immediate: true })

function renderPaths() {
  if (!props.map) return

  pathLayers.forEach(layer => layer.remove())
  pathLayers.clear()

  if (!props.visible) return

  props.paths.forEach(path => {
    if (!props.map || !path.geometry) return

    const color = pathColors[path.path_type] || '#6b7280'
    const layer = L.geoJSON(path.geometry, {
      style: {
        color,
        weight: 2,
        opacity: 0.8,
      },
    })

    layer.bindTooltip(`${path.path_type}${path.purpose ? ` - ${path.purpose}` : ''}`)
    layer.addTo(props.map!)
    pathLayers.set(path.id, layer)
  })
}

defineExpose({
  setVisibility: (visible: boolean) => {
    const action = visible ? 'addTo' : 'remove'
    pathLayers.forEach(layer => {
      if (props.map) {
        layer[action](props.map)
      }
    })
  },
})
</script>