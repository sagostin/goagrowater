import { defineStore } from 'pinia'
import { ref } from 'vue'
import L from 'leaflet'

export type TileSourceKey = 'osm' | 'satellite' | 'custom'

export interface DrawnFeature {
  id: string
  type: 'polygon' | 'polyline' | 'marker'
  geometry: GeoJSON.Geometry
  properties: Record<string, any>
}

export const TILE_SOURCES: Record<TileSourceKey, string> = {
  osm: 'https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png',
  satellite: 'https://server.arcgisonline.com/ArcGIS/rest/services/World_Imagery/MapServer/tile/{z}/{y}/{x}',
  custom: '',
}

export const useMapStore = defineStore('map', () => {
  const map = ref<L.Map | null>(null)
  const tileSource = ref<TileSourceKey>('osm')
  const customTileUrl = ref('')
  const viewportCenter = ref<[number, number]>([49.28, -119.5])
  const viewportZoom = ref(12)
  const drawnFeatures = ref<DrawnFeature[]>([])
  const selectedParcelId = ref<string | null>(null)
  const drawMode = ref<string | null>(null)
  const isDrawing = ref(false)

  function setMapInstance(instance: L.Map) {
    map.value = instance
  }

  function setTileSource(source: TileSourceKey, customUrl?: string) {
    tileSource.value = source
    if (source === 'custom' && customUrl) {
      customTileUrl.value = customUrl
    }
  }

  function setViewport(center: [number, number], zoom: number) {
    viewportCenter.value = center
    viewportZoom.value = zoom
    if (map.value) {
      map.value.setView(center, zoom)
    }
  }

  function saveViewport() {
    if (map.value) {
      const center = map.value.getCenter()
      viewportCenter.value = [center.lat, center.lng]
      viewportZoom.value = map.value.getZoom()
    }
  }

  function addDrawnFeature(feature: DrawnFeature) {
    drawnFeatures.value.push(feature)
  }

  function removeDrawnFeature(id: string) {
    drawnFeatures.value = drawnFeatures.value.filter(f => f.id !== id)
  }

  function clearDrawnFeatures() {
    drawnFeatures.value = []
  }

  function setSelectedParcel(parcelId: string | null) {
    selectedParcelId.value = parcelId
  }

  function setDrawMode(mode: string | null) {
    drawMode.value = mode
    isDrawing.value = mode !== null
  }

  return {
    map,
    tileSource,
    customTileUrl,
    viewportCenter,
    viewportZoom,
    drawnFeatures,
    selectedParcelId,
    drawMode,
    isDrawing,
    setMapInstance,
    setTileSource,
    setViewport,
    saveViewport,
    addDrawnFeature,
    removeDrawnFeature,
    clearDrawnFeatures,
    setSelectedParcel,
    setDrawMode,
  }
})