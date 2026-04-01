<template>
  <div class="h-screen flex flex-col">
    <div class="flex items-center justify-between bg-white border-b px-4 py-2">
      <div class="flex items-center gap-4">
        <router-link :to="`/projects/${projectId}`" class="text-gray-500 hover:text-gray-700">← Back</router-link>
        <span class="font-semibold">Map Editor — {{ project?.name }}</span>
      </div>
      <div class="flex items-center gap-2">
        <select v-model="activeTileSource" class="text-sm border rounded px-2 py-1">
          <option value="osm">OpenStreetMap</option>
          <option value="satellite">Satellite</option>
          <option value="custom">Custom WMS</option>
        </select>
        <button @click="importGeoJSON" class="text-sm border px-3 py-1 rounded hover:bg-gray-50">Import GeoJSON</button>
        <button @click="exportGeoJSON" class="text-sm border px-3 py-1 rounded hover:bg-gray-50">Export</button>
      </div>
    </div>
    <div class="flex-1 relative">
      <div ref="mapContainer" class="absolute inset-0"></div>
      <CompactionHeatmap v-if="selectedParcelId" :map="map" :project-id="projectId" :parcel-id="selectedParcelId" />
      <RowLayout ref="rowLayoutRef" v-if="selectedParcelId" :map="map" :project-id="projectId" :parcel-id="selectedParcelId" />
      <RoleGate :requires="['engineer']">
        <div class="absolute top-4 right-4 bg-white rounded-lg shadow p-3 z-[1000]">
          <p class="text-xs text-gray-500 mb-2">Draw Tools</p>
          <div class="flex flex-col gap-1">
            <button @click="setDrawMode('polygon')" :class="drawMode === 'polygon' ? 'bg-emerald-100' : ''"
              class="text-sm px-3 py-1 border rounded hover:bg-gray-50">Parcel</button>
            <button @click="setDrawMode('polyline')" :class="drawMode === 'polyline' ? 'bg-emerald-100' : ''"
              class="text-sm px-3 py-1 border rounded hover:bg-gray-50">Row/Path</button>
            <button @click="setDrawMode('marker')" :class="drawMode === 'marker' ? 'bg-emerald-100' : ''"
              class="text-sm px-3 py-1 border rounded hover:bg-gray-50">Marker</button>
            <button @click="setDrawMode(null)" class="text-sm px-3 py-1 border rounded hover:bg-gray-50">Select</button>
          </div>
        </div>
      </RoleGate>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import L from 'leaflet'
import 'leaflet-draw'
import { useProjectStore } from '../stores/project'
import CompactionHeatmap from '../components/map/CompactionHeatmap.vue'
import RowLayout from '../components/map/RowLayout.vue'
import RoleGate from '../components/shared/RoleGate.vue'
import axios from 'axios'

const route = useRoute()
const projectId = route.params.id as string
const projectStore = useProjectStore()

const mapContainer = ref<HTMLElement | null>(null)
let map: L.Map | null = null
const selectedParcelId = ref<string | null>(null)
const rowLayoutRef = ref<InstanceType<typeof RowLayout> | null>(null)
let drawnItems: L.FeatureGroup | null = null
let drawControl: L.Control.Draw | null = null
const drawMode = ref<string | null>(null)
const activeTileSource = ref('osm')

const project = ref<any>(null)

const tileSources: Record<string, string> = {
  osm: 'https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png',
  satellite: 'https://server.arcgisonline.com/ArcGIS/rest/services/World_Imagery/MapServer/tile/{z}/{y}/{x}',
}

onMounted(async () => {
  const { data } = await axios.get(`/api/v1/projects/${projectId}`)
  project.value = data.project

  if (!mapContainer.value) return

  map = L.map(mapContainer.value).setView([49.28, -119.5], 12)

  L.tileLayer(tileSources[activeTileSource.value] || tileSources.osm, {
    attribution: '© OpenStreetMap contributors',
    maxZoom: 19,
  }).addTo(map)

  drawnItems = new L.FeatureGroup()
  map.addLayer(drawnItems)

  drawControl = new L.Control.Draw({
    draw: { polygon: true, polyline: true, marker: true, circlemarker: false, circle: false, rectangle: false },
    edit: { featureGroup: drawnItems },
  })
  map.addControl(drawControl)

  map.on(L.Draw.Event.CREATED, async (e: any) => {
    const layer = e.layer
    drawnItems?.addLayer(layer)
    if (e.layerType === 'polygon') {
      const geojson = layer.toGeoJSON()
      const name = prompt('Parcel name:') || 'Unnamed'
      await projectStore.createParcel(projectId, name, geojson.geometry)
    }
  })

  await projectStore.fetchParcels(projectId)
  loadParcelLayers()
})

watch(activeTileSource, (src) => {
  if (!map) return
  L.tileLayer(tileSources[src] || tileSources.osm, { maxZoom: 19 }).addTo(map)
})

function loadParcelLayers() {
  projectStore.parcels.forEach((parcel) => {
    if (!map || !parcel.geometry) return
    try {
      const isSelected = selectedParcelId.value === parcel.id
      const layer = L.geoJSON(parcel.geometry, {
        style: {
          color: isSelected ? '#f59e0b' : '#10b981',
          weight: isSelected ? 3 : 2,
          fillOpacity: isSelected ? 0.3 : 0.2,
        },
      })
      layer.bindTooltip(parcel.name || 'Parcel')
      layer.on('click', () => {
        selectedParcelId.value = parcel.id
        loadParcelLayers()
        updateParcelCentroid(parcel)
      })
      layer.addTo(map!)
    } catch (e) {
      console.error('Failed to render parcel geometry', e)
    }
  })
}

function updateParcelCentroid(parcel: any) {
  if (!parcel.geometry || !rowLayoutRef.value) return
  try {
    const geoJson = parcel.geometry
    if (geoJson.type === 'Polygon' && geoJson.coordinates && geoJson.coordinates[0]) {
      const coords = geoJson.coordinates[0]
      let sumLat = 0, sumLng = 0
      coords.forEach((c: number[]) => {
        sumLng += c[0]
        sumLat += c[1]
      })
      const centroid: [number, number] = [sumLng / coords.length, sumLat / coords.length]
      rowLayoutRef.value.setParcelCentroid(centroid)
    }
  } catch (e) {
    console.error('Failed to compute centroid', e)
  }
}

function setDrawMode(mode: string | null) {
  drawMode.value = mode
  if (!map || !drawControl) return

  const toolbar = (drawControl as any)._toolbars?.draw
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

async function importGeoJSON() {
  const input = document.createElement('input')
  input.type = 'file'
  input.accept = '.geojson,.json'
  input.onchange = async (e: any) => {
    const file = e.target.files[0]
    if (!file) return
    const text = await file.text()
    const geojson = JSON.parse(text)
    await axios.post(`/api/v1/projects/${projectId}/parcels/import-geojson`, { geojson })
    await projectStore.fetchParcels(projectId)
    loadParcelLayers()
  }
  input.click()
}

function exportGeoJSON() {
  if (!drawnItems) return
  const data = drawnItems.toGeoJSON()
  const blob = new Blob([JSON.stringify(data)], { type: 'application/json' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = 'parcels.geojson'
  a.click()
}

onUnmounted(() => {
  map?.remove()
})
</script>
