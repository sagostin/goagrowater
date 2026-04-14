<template>
  <div class="bg-white rounded-lg shadow p-6">
    <h2 class="text-lg font-semibold mb-4">Share Project</h2>

    <div class="space-y-4">
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">Invite by email</label>
        <div class="flex gap-2">
          <input
            v-model="email"
            type="email"
            placeholder="colleague@example.com"
            class="flex-1 border rounded px-3 py-2"
          />
          <select v-model="role" class="border rounded px-2 py-2">
            <option value="viewer">Viewer</option>
            <option value="engineer">Engineer</option>
            <option value="admin">Admin</option>
          </select>
          <button @click="invite" class="bg-emerald-600 text-white px-4 py-2 rounded text-sm hover:bg-emerald-700">
            Invite
          </button>
        </div>
      </div>

      <div v-if="shareLinks.length > 0">
        <label class="block text-sm font-medium text-gray-700 mb-1">Active share links</label>
        <div class="space-y-2">
          <div v-for="link in shareLinks" :key="link.id" class="flex items-center justify-between p-2 border rounded">
            <div class="text-sm">
              <span v-if="link.expires_at" class="text-gray-500">Expires: {{ link.expires_at }}</span>
              <span v-else class="text-gray-500">No expiry</span>
            </div>
            <div class="flex items-center gap-2">
              <button @click="copyLink(link.token)" class="text-sm text-blue-600 hover:text-blue-800">Copy</button>
              <button @click="revokeLink(link.id)" class="text-sm text-red-600 hover:text-red-800">Revoke</button>
            </div>
          </div>
        </div>
      </div>

      <div class="border-t pt-4">
        <button @click="generateLink" class="text-sm text-blue-600 hover:text-blue-800">
          + Generate share link
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import axios from 'axios'
import { useUiStore } from '../../stores/ui'

const props = defineProps<{
  projectId: string
  shareLinks: Array<{
    id: string
    token: string
    expires_at?: string
  }>
}>()

const emit = defineEmits<{
  (e: 'invite', email: string, role: string): void
  (e: 'generate-link'): void
  (e: 'revoke-link', linkId: string): void
}>()

const uiStore = useUiStore()
const email = ref('')
const role = ref('viewer')

async function invite() {
  if (!email.value) return
  emit('invite', email.value, role.value)
  email.value = ''
}

function generateLink() {
  emit('generate-link')
}

function revokeLink(linkId: string) {
  emit('revoke-link', linkId)
}

async function copyLink(token: string) {
  const url = `${window.location.origin}/share/${token}`
  await navigator.clipboard.writeText(url)
  uiStore.showSuccess('Link copied to clipboard')
}
</script>