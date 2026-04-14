<template>
  <div class="max-w-7xl mx-auto px-4 py-8">
    <div class="flex justify-between items-center mb-8">
      <div>
        <h1 class="text-3xl font-bold text-gray-900">Dashboard</h1>
        <p class="text-gray-500 mt-1">Welcome back, {{ authStore.user?.name }}</p>
      </div>
      <RoleGate :requires="['engineer']">
        <button @click="showCreateModal = true" class="bg-emerald-600 text-white px-4 py-2 rounded hover:bg-emerald-700">
          + New Project
        </button>
      </RoleGate>
    </div>

    <div v-if="workspaces.length === 0" class="text-center py-16 bg-white rounded-lg shadow">
      <p class="text-gray-500 mb-4">Create your first workspace to get started</p>
      <RoleGate :requires="['admin']">
        <button @click="showCreateWorkspace = true" class="bg-emerald-600 text-white px-4 py-2 rounded">Create Workspace</button>
      </RoleGate>
    </div>

    <div v-else>
      <div class="mb-4 flex gap-2">
        <RoleGate :requires="['admin']">
          <template #default>
            <select v-model="authStore.workspaceId" class="border rounded px-3 py-2">
              <option v-for="ws in workspaces" :key="ws.id" :value="ws.id">{{ ws.name }}</option>
            </select>
            <button v-if="!authStore.workspaceId" @click="showCreateWorkspace = true" class="border border-emerald-600 text-emerald-600 px-4 py-2 rounded">+ New Workspace</button>
          </template>
          <template #fallback>
            <span class="text-gray-500 px-3 py-2">{{ workspaces.find(w => w.id === authStore.workspaceId)?.name }}</span>
          </template>
        </RoleGate>
      </div>

      <div v-if="projectStore.projects.length === 0" class="text-center py-16 bg-white rounded-lg shadow">
        <p class="text-gray-500 mb-4">No projects yet</p>
        <RoleGate :requires="['engineer']">
          <button @click="showCreateModal = true" class="bg-emerald-600 text-white px-4 py-2 rounded">Create First Project</button>
        </RoleGate>
      </div>

      <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        <router-link v-for="project in projectStore.projects" :key="project.id" :to="`/projects/${project.id}`"
          class="bg-white rounded-lg shadow p-6 hover:shadow-md transition">
          <h3 class="text-lg font-semibold text-gray-900">{{ project.name }}</h3>
          <p class="text-gray-500 text-sm mt-1">{{ project.description || 'No description' }}</p>
          <div class="mt-4 flex justify-between text-xs text-gray-400">
            <span>{{ project.climate_zone || 'No climate zone' }}</span>
            <span>{{ formatDate(project.updated_at) }}</span>
          </div>
        </router-link>
      </div>
    </div>

    <div v-if="showCreateModal" class="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
      <div class="bg-white rounded-lg p-6 w-full max-w-md">
        <h2 class="text-xl font-bold mb-4">New Project</h2>
        <form @submit.prevent="createProject">
          <input v-model="newProject.name" placeholder="Project name" class="w-full border rounded px-3 py-2 mb-3" required />
          <input v-model="newProject.description" placeholder="Description" class="w-full border rounded px-3 py-2 mb-3" />
          <input v-model="newProject.climateZone" placeholder="Climate zone (e.g. Csa)" class="w-full border rounded px-3 py-2 mb-4" />
          <div class="flex gap-2 justify-end">
            <button type="button" @click="showCreateModal = false" class="px-4 py-2 text-gray-500">Cancel</button>
            <button type="submit" class="bg-emerald-600 text-white px-4 py-2 rounded">Create</button>
          </div>
        </form>
      </div>
    </div>

    <div v-if="showCreateWorkspace" class="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
      <div class="bg-white rounded-lg p-6 w-full max-w-md">
        <h2 class="text-xl font-bold mb-4">New Workspace</h2>
        <form @submit.prevent="createWorkspace">
          <input v-model="newWorkspace.name" placeholder="Workspace name" class="w-full border rounded px-3 py-2 mb-3" required />
          <input v-model="newWorkspace.slug" placeholder="URL slug" class="w-full border rounded px-3 py-2 mb-4" required />
          <div class="flex gap-2 justify-end">
            <button type="button" @click="showCreateWorkspace = false" class="px-4 py-2 text-gray-500">Cancel</button>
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
import RoleGate from '../components/shared/RoleGate.vue'

const authStore = useAuthStore()
const projectStore = useProjectStore()

const workspaces = ref<any[]>([])
const showCreateModal = ref(false)
const showCreateWorkspace = ref(false)
const newProject = ref({ name: '', description: '', climateZone: '' })
const newWorkspace = ref({ name: '', slug: '' })

onMounted(async () => {
  workspaces.value = await authStore.fetchWorkspaces()
  if (authStore.workspaceId) {
    await projectStore.fetchProjects(authStore.workspaceId)
  }
})

async function createProject() {
  if (!authStore.workspaceId) return
  await projectStore.createProject(authStore.workspaceId, newProject.value.name, newProject.value.description, newProject.value.climateZone)
  showCreateModal.value = false
  newProject.value = { name: '', description: '', climateZone: '' }
}

async function createWorkspace() {
  const { data } = await axios.post('/api/v1/workspaces', {
    name: newWorkspace.value.name,
    slug: newWorkspace.value.slug,
  })
  workspaces.value.push(data.workspace)
  authStore.workspaceId = data.workspace.id
  showCreateWorkspace.value = false
  newWorkspace.value = { name: '', slug: '' }
}

function formatDate(dateStr: string) {
  return new Date(dateStr).toLocaleDateString()
}
</script>
