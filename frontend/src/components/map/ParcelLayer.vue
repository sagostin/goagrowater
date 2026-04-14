<template>
  <div></div>
</template>

<script setup lang="ts">
import { watch } from 'vue'
import L from 'leaflet'
import { useMapStore } from '../../stores/map'
import { useProjectStore, Parcel } from '../../stores/project'

const props = defineProps<{
  map: L.Map | null
  parcels: Parcel[]
  selectedParcelId: string | null
}>()

const emit = defineEmits<{
  (e: 'parcel-select', parcelId: string): void
  (e: 'parcel-created', geometry: GeoJSON.Geometry, name: string): void
}>()

const mapStore = useMapStore()
const projectStore = useProjectStore()
const parcelLayers = new Map<string, L.GeoJSON>()

watch([() => props.parcels, () => props.selectedParcelId], () => {
  renderParcels()
}, { immediate: true })

function renderParcels() {
  if (!props.map) return

  parcelLayers.forEach(layer => layer.remove())
  parcelLayers.clear()

  props.parcels.forEach(parcel => {
    if (!props.map || !parcel.geometry) return

    const isSelected = props.selectedParcelId === parcel.id
    const layer = L.geoJSON(parcel.geometry, {
      style: {
        color: isSelected ? '#f59e0b' : '#10b981',
        weight: isSelected ? 3 : 2,
        fillOpacity: isSelected ? 0.3 : 0.2,
      },
    })

    layer.bindTooltip(parcel.name || 'Parcel')
    layer.on('click', () => {
      mapStore.setSelectedParcel(parcel.id)
      emit('parcel-select', parcel.id)
    })

    layer.addTo(props.map!)
    parcelLayers.set(parcel.id, layer)
  })
}

defineExpose({
  updateParcelStyles: (parcelId: string) => {
    const layer = parcelLayers.get(parcelId)
    if (!layer) return

    const isSelected = props.selectedParcelId === parcelId
    layer.setStyle({
      color: isSelected ? '#f59e0b' : '#10b981',
      weight: isSelected ? 3 : 2,
      fillOpacity: isSelected ? 0.3 : 0.2,
    })
  },
})
</script>