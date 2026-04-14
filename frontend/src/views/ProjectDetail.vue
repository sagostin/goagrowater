<template>
  <div class="max-w-7xl mx-auto px-4 py-8">
    <div class="flex justify-between items-center mb-6">
      <div>
        <h1 class="text-3xl font-bold text-gray-900">{{ project?.name }}</h1>
        <p class="text-gray-500">{{ project?.description }}</p>
      </div>
      <router-link :to="`/projects/${projectId}/map`" class="bg-emerald-600 text-white px-4 py-2 rounded hover:bg-emerald-700">
        Open Map Editor
      </router-link>
    </div>
    <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
      <div class="lg:col-span-2">
        <div class="bg-white rounded-lg shadow p-6 mb-6">
          <h2 class="text-lg font-semibold mb-4">Parcels</h2>
          <div v-if="projectStore.parcels.length === 0" class="text-center py-8 text-gray-400">
            No parcels yet. Open the map editor to draw parcels.
          </div>
          <div v-else class="space-y-3">
            <router-link v-for="parcel in projectStore.parcels" :key="parcel.id"
              :to="`/projects/${projectId}/design/${parcel.id}`"
              class="block border rounded-lg p-4 hover:bg-gray-50">
              <div class="flex justify-between">
                <span class="font-medium">{{ parcel.name || 'Unnamed Parcel' }}</span>
                <span class="text-sm text-gray-500">{{ parcel.area_sqm?.toFixed(1) || 0 }} m²</span>
              </div>
              <div class="mt-1 text-xs text-gray-400">
                Slope: {{ parcel.slope_degrees?.toFixed(1) || 0 }}° | Aspect: {{ parcel.slope_aspect_degrees?.toFixed(0) || 0 }}°
              </div>
            </router-link>
          </div>
        </div>
      </div>
      <div>
        <div class="bg-white rounded-lg shadow p-6 mb-6">
          <h2 class="text-lg font-semibold mb-4">Project Info</h2>
          <dl class="space-y-2 text-sm">
            <div class="flex justify-between">
              <dt class="text-gray-500">Climate Zone</dt>
              <dd class="font-medium">{{ project?.climate_zone || '—' }}</dd>
            </div>
            <div class="flex justify-between">
              <dt class="text-gray-500">Parcels</dt>
              <dd class="font-medium">{{ projectStore.parcels.length }}</dd>
            </div>
            <div class="flex justify-between">
              <dt class="text-gray-500">Total Area</dt>
              <dd class="font-medium">{{ totalArea.toFixed(2) }} ha</dd>
            </div>
          </dl>
        </div>
        <div class="bg-white rounded-lg shadow p-6">
          <h2 class="text-lg font-semibold mb-4">Collaboration</h2>
          <RoleGate :requires="['engineer']">
            <template #default>
              <button class="w-full border border-emerald-600 text-emerald-600 px-4 py-2 rounded hover:bg-emerald-50">
                Invite Collaborator
              </button>
              <button class="w-full mt-2 border border-gray-300 text-gray-600 px-4 py-2 rounded hover:bg-gray-50">
                Share Link
              </button>
            </template>
            <template #fallback>
              <p class="text-sm text-gray-400">Contact a project editor to invite collaborators.</p>
            </template>
          </RoleGate>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useProjectStore } from '../stores/project'
import RoleGate from '../components/shared/RoleGate.vue'
import axios from 'axios'

const route = useRoute()
const projectStore = useProjectStore()
const projectId = route.params.id as string

const project = computed(() => projectStore.activeProject)
const totalArea = computed(() => {
  return projectStore.parcels.reduce((sum, p) => sum + (p.area_sqm || 0), 0) / 10000
})

onMounted(async () => {
  const { data } = await axios.get(`/api/v1/projects/${projectId}`)
  projectStore.activeProject = data.project
  await projectStore.fetchParcels(projectId)
})
</script>
