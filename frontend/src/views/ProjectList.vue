<template>
  <div class="max-w-7xl mx-auto px-4 py-8">
    <div class="flex justify-between items-center mb-8">
      <h1 class="text-3xl font-bold text-gray-900">Projects</h1>
      <button @click="showCreateModal = true" class="bg-emerald-600 text-white px-4 py-2 rounded hover:bg-emerald-700">+ New Project</button>
    </div>
    <div v-if="projectStore.projects.length === 0" class="text-center py-16 bg-white rounded-lg shadow">
      <p class="text-gray-500">No projects yet. Create your first one!</p>
    </div>
    <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
      <router-link v-for="project in projectStore.projects" :key="project.id" :to="`/projects/${project.id}`"
        class="bg-white rounded-lg shadow p-6 hover:shadow-md transition">
        <h3 class="text-lg font-semibold text-gray-900">{{ project.name }}</h3>
        <p class="text-gray-500 text-sm mt-1">{{ project.description || 'No description' }}</p>
        <div class="mt-4 text-xs text-gray-400">{{ formatDate(project.updated_at) }}</div>
      </router-link>
    </div>
    <div v-if="showCreateModal" class="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
      <div class="bg-white rounded-lg p-6 w-full max-w-md">
        <h2 class="text-xl font-bold mb-4">New Project</h2>
        <form @submit.prevent="createProject">
          <input v-model="newProject.name" placeholder="Project name" class="w-full border rounded px-3 py-2 mb-3" required />
          <input v-model="newProject.description" placeholder="Description" class="w-full border rounded px-3 py-2 mb-3" />
          <input v-model="newProject.climateZone" placeholder="Climate zone" class="w-full border rounded px-3 py-2 mb-4" />
          <div class="flex gap-2 justify-end">
            <button type="button" @click="showCreateModal = false" class="px-4 py-2 text-gray-500">Cancel</button>
            <button type="submit" class="bg-emerald-600 text-white px-4 py-2 rounded">Create</button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useAuthStore } from '../stores/auth'
import { useProjectStore } from '../stores/project'

const authStore = useAuthStore()
const projectStore = useProjectStore()
const showCreateModal = ref(false)
const newProject = ref({ name: '', description: '', climateZone: '' })

onMounted(async () => {
  if (!authStore.workspaceId) await authStore.fetchWorkspaces()
  if (authStore.workspaceId) await projectStore.fetchProjects(authStore.workspaceId)
})

async function createProject() {
  if (!authStore.workspaceId) return
  await projectStore.createProject(authStore.workspaceId, newProject.value.name, newProject.value.description, newProject.value.climateZone)
  showCreateModal.value = false
  newProject.value = { name: '', description: '', climateZone: '' }
}

function formatDate(dateStr: string) {
  return new Date(dateStr).toLocaleDateString()
}
</script>
