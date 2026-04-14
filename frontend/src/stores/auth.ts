import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import axios from 'axios'

const API = '/api/v1'

export type Role = 'owner' | 'admin' | 'engineer' | 'viewer' | 'client'

const ROLE_HIERARCHY: Record<Role, number> = {
  owner: 5,
  admin: 4,
  engineer: 3,
  viewer: 2,
  client: 1,
}

export const useAuthStore = defineStore('auth', () => {
  const user = ref<{ id: string; email: string; name: string } | null>(null)
  const token = ref<string | null>(null)
  const workspaceId = ref<string | null>(localStorage.getItem('workspace_id'))
  const role = ref<Role | null>(localStorage.getItem('role') as Role | null)

  const isAuthenticated = computed(() => !!user.value)

  const isOwner = computed(() => role.value === 'owner')
  const isAdmin = computed(() => role.value === 'owner' || role.value === 'admin')
  const isEngineer = computed(() => ['owner', 'admin', 'engineer'].includes(role.value || ''))
  const isViewer = computed(() => ['owner', 'admin', 'engineer', 'viewer'].includes(role.value || ''))

  function hasMinRole(minRole: Role): boolean {
    const userLevel = ROLE_HIERARCHY[role.value || 'client']
    return userLevel >= ROLE_HIERARCHY[minRole]
  }

  async function login(email: string, password: string) {
    const { data } = await axios.post(`${API}/auth/login`, { email, password }, {
      withCredentials: true,
    })
    user.value = data.user
    token.value = data.token
    if (data.workspace_id) {
      workspaceId.value = data.workspace_id
      localStorage.setItem('workspace_id', data.workspace_id)
    }
    if (data.role) {
      role.value = data.role as Role
      localStorage.setItem('role', data.role)
    }
  }

  async function register(email: string, password: string, name: string) {
    const { data } = await axios.post(`${API}/auth/register`, { email, password, name }, {
      withCredentials: true,
    })
    user.value = data.user
    token.value = data.token
  }

  function logout() {
    user.value = null
    token.value = null
    workspaceId.value = null
    role.value = null
    localStorage.removeItem('workspace_id')
    localStorage.removeItem('role')
  }

  async function fetchWorkspaces() {
    const { data } = await axios.get(`${API}/workspaces`, {
      withCredentials: true,
    })
    if (data.workspaces?.length > 0) {
      workspaceId.value = data.workspaces[0].id
      localStorage.setItem('workspace_id', data.workspaces[0].id)
    }
    return data.workspaces
  }

  async function checkAuth() {
    try {
      const { data } = await axios.get(`${API}/auth/me`, {
        withCredentials: true,
      })
      user.value = data.user
      role.value = data.role as Role
      return true
    } catch {
      user.value = null
      role.value = null
      return false
    }
  }

  return { 
    user, token, workspaceId, role, 
    isAuthenticated, isOwner, isAdmin, isEngineer, isViewer, hasMinRole,
    login, register, logout, fetchWorkspaces, checkAuth
  }
})
