<template>
  <div class="h-screen flex flex-col">
    <div class="flex items-center justify-between bg-white border-b px-4 py-2">
      <div class="flex items-center gap-4">
        <router-link :to="`/projects/${projectId}`" class="text-gray-500 hover:text-gray-700">← Back</router-link>
        <span class="font-semibold">Map Editor — {{ project?.name }}</span>
      </div>
      <div class="flex items-center gap-2">
        <TileSources />
        <button @click="importGeoJSON" class="text-sm border px-3 py-1 rounded hover:bg-gray-50">Import GeoJSON</button>
        <button @click="exportGeoJSON" class="text-sm border px-3 py-1 rounded hover:bg-gray-50">Export</button>
      </div>
    </div>
    <div class="flex-1 relative">
      <MapView
        ref="mapViewRef"
        @map-ready="onMapReady"
        @draw-created="onDrawCreated"
      />
      <CompactionHeatmap
        v-if="selectedParcelId"
        :map="mapInstance"
        :project-id="projectId"
        :parcel-id="selectedParcelId"
      />
      <RowLayout
        ref="rowLayoutRef"
        v-if="selectedParcelId"
        :map="mapInstance"
        :project-id="projectId"
        :parcel-id="selectedParcelId"
      />
      <DrawTools
        v-if="mapInstance"
        :map="mapInstance"
        :draw-control="drawControlInstance"
      />
      <ParcelLayer
        v-if="mapInstance"
        :map="mapInstance"
        :parcels="projectStore.parcels"
        :selected-parcel-id="selectedParcelId"
        @parcel-select="onParcelSelect"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute } from 'vue-router'
import L from 'leaflet'
import axios from 'axios'
import { useProjectStore } from '../stores/project'
import { useMapStore } from '../stores/map'
import MapView from '../components/map/MapView.vue'
import DrawTools from '../components/map/DrawTools.vue'
import TileSources from '../components/map/TileSources.vue'
import ParcelLayer from '../components/map/ParcelLayer.vue'
import CompactionHeatmap from '../components/map/CompactionHeatmap.vue'
import RowLayout from '../components/map/RowLayout.vue'

const route = useRoute()
const projectId = route.params.id as string
const projectStore = useProjectStore()
const mapStore = useMapStore()

const mapViewRef = ref<InstanceType<typeof MapView> | null>(null)
const rowLayoutRef = ref<InstanceType<typeof RowLayout> | null>(null)
const project = ref<any>(null)
const mapInstance = ref<L.Map | null>(null)
const drawControlInstance = ref<L.Control.Draw | null>(null)
const selectedParcelId = computed(() => mapStore.selectedParcelId)

onMounted(async () => {
  const { data } = await axios.get(`/api/v1/projects/${projectId}`)
  project.value = data.project
  await projectStore.fetchParcels(projectId)
})

function onMapReady(map: L.Map) {
  mapInstance.value = map
  if (mapViewRef.value) {
    drawControlInstance.value = mapViewRef.value.getDrawControl() || null
  }
}

function onDrawCreated(layer: L.Layer, layerType: string) {
  if (layerType === 'polygon') {
    const geojson = (layer as L.Polygon).toGeoJSON()
    const name = prompt('Parcel name:') || 'Unnamed'
    projectStore.createParcel(projectId, name, geojson.geometry)
  }
}

function onParcelSelect(parcelId: string) {
  mapStore.setSelectedParcel(parcelId)
  const parcel = projectStore.parcels.find(p => p.id === parcelId)
  if (parcel && rowLayoutRef.value) {
    updateParcelCentroid(parcel)
  }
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
  }
  input.click()
}

function exportGeoJSON() {
  const data = {
    type: 'FeatureCollection',
    features: projectStore.parcels
      .filter(p => p.geometry)
      .map(p => ({
        type: 'Feature',
        geometry: p.geometry,
        properties: { name: p.name, id: p.id },
      })),
  }
  const blob = new Blob([JSON.stringify(data)], { type: 'application/json' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = 'parcels.geojson'
  a.click()
}
</script>