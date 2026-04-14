<template>
  <div ref="containerRef" class="w-full h-full"></div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, watch } from 'vue'
import L from 'leaflet'
import 'leaflet-draw'
import { useMapStore, TILE_SOURCES } from '../../stores/map'

const props = defineProps<{
  center?: [number, number]
  zoom?: number
}>()

const emit = defineEmits<{
  (e: 'map-ready', map: L.Map): void
  (e: 'draw-created', layer: L.Layer, layerType: string): void
  (e: 'parcel-click', parcelId: string): void
}>()

const mapStore = useMapStore()
const containerRef = ref<HTMLElement | null>(null)
let map: L.Map | null = null
let drawnItems: L.FeatureGroup | null = null
let drawControl: L.Control.Draw | null = null

onMounted(() => {
  if (!containerRef.value) return

  const center = props.center || mapStore.viewportCenter
  const zoom = props.zoom || mapStore.viewportZoom

  map = L.map(containerRef.value).setView(center, zoom)
  mapStore.setMapInstance(map)

  const tileUrl = TILE_SOURCES[mapStore.tileSource] || TILE_SOURCES.osm
  L.tileLayer(tileUrl, {
    attribution: '© OpenStreetMap contributors',
    maxZoom: 19,
  }).addTo(map)

  drawnItems = new L.FeatureGroup()
  map.addLayer(drawnItems)

  drawControl = new L.Control.Draw({
    draw: {
      polygon: true,
      polyline: true,
      marker: true,
      circlemarker: false,
      circle: false,
      rectangle: false,
    },
    edit: { featureGroup: drawnItems },
  })
  map.addControl(drawControl)

  map.on(L.Draw.Event.CREATED, (e: any) => {
    const layer = e.layer
    drawnItems?.addLayer(layer)
    emit('draw-created', layer, e.layerType)
  })

  map.on('moveend', () => {
    mapStore.saveViewport()
  })

  emit('map-ready', map)
})

onUnmounted(() => {
  map?.remove()
  map = null
  drawnItems = null
  drawControl = null
})

watch(() => mapStore.tileSource, (source) => {
  if (!map) return
  const tileUrl = source === 'custom' && mapStore.customTileUrl
    ? mapStore.customTileUrl
    : TILE_SOURCES[source] || TILE_SOURCES.osm
  
  L.tileLayer(tileUrl, { maxZoom: 19 }).addTo(map)
})

defineExpose({
  getMap: () => map,
  getDrawnItems: () => drawnItems,
  getDrawControl: () => drawControl,
  addToDrawnItems: (layer: L.Layer) => drawnItems?.addLayer(layer),
  removeFromDrawnItems: (layer: L.Layer) => drawnItems?.removeLayer(layer),
})
</script>