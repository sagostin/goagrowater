<template>
  <div class="max-w-4xl mx-auto px-4 py-8">
    <h1 class="text-3xl font-bold mb-8">Settings</h1>
    <div class="space-y-6">
      <div class="bg-white rounded-lg shadow p-6">
        <h2 class="text-lg font-semibold mb-4">Workspace</h2>
        <dl class="space-y-3">
          <div class="flex justify-between">
            <dt class="text-gray-500">Name</dt>
            <dd class="font-medium">{{ workspace?.name || '—' }}</dd>
          </div>
          <div class="flex justify-between">
            <dt class="text-gray-500">Plan</dt>
            <dd class="font-medium">{{ workspace?.plan || 'free' }}</dd>
          </div>
          <RoleGate :requires="['admin']">
            <div class="flex justify-between">
              <dt class="text-gray-500">Role</dt>
              <dd class="font-medium capitalize">{{ authStore.role || '—' }}</dd>
            </div>
          </RoleGate>
        </dl>
      </div>

      <RoleGate :requires="['admin']">
        <div class="bg-white rounded-lg shadow p-6">
          <h2 class="text-lg font-semibold mb-4">Members</h2>
          <p class="text-gray-400 text-sm">No members yet. Invite someone to your workspace.</p>
        </div>
      </RoleGate>

      <div class="bg-white rounded-lg shadow p-6">
        <h2 class="text-lg font-semibold mb-4">Preferences</h2>
        <div class="space-y-3">
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">Language</label>
            <select v-model="locale" class="border rounded px-3 py-2">
              <option value="en">English</option>
              <option value="zh">中文</option>
              <option value="es">Español</option>
            </select>
          </div>
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">Units</label>
            <select v-model="units" class="border rounded px-3 py-2">
              <option value="metric">Metric</option>
              <option value="imperial">Imperial</option>
            </select>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useAuthStore } from '../stores/auth'
import RoleGate from '../components/shared/RoleGate.vue'
import axios from 'axios'
import { useI18n } from 'vue-i18n'

const authStore = useAuthStore()
const { locale } = useI18n()
const units = ref('metric')
const workspace = ref<any>(null)

onMounted(async () => {
  if (authStore.workspaceId) {
    const { data } = await axios.get(`/api/v1/workspaces/${authStore.workspaceId}`)
    workspace.value = data.workspace
  }
})
</script>
