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
  const token = ref<string | null>(localStorage.getItem('token'))
  const workspaceId = ref<string | null>(localStorage.getItem('workspace_id'))
  const role = ref<Role | null>(localStorage.getItem('role') as Role | null)

  const isAuthenticated = computed(() => !!token.value)

  const isOwner = computed(() => role.value === 'owner')
  const isAdmin = computed(() => role.value === 'owner' || role.value === 'admin')
  const isEngineer = computed(() => ['owner', 'admin', 'engineer'].includes(role.value || ''))
  const isViewer = computed(() => ['owner', 'admin', 'engineer', 'viewer'].includes(role.value || ''))

  function hasMinRole(minRole: Role): boolean {
    const userLevel = ROLE_HIERARCHY[role.value || 'client']
    return userLevel >= ROLE_HIERARCHY[minRole]
  }

  axios.defaults.headers.common['Authorization'] = token.value ? `Bearer ${token.value}` : ''

  async function login(email: string, password: string) {
    const { data } = await axios.post(`${API}/auth/login`, { email, password })
    setAuth(data.token, data.user, data.workspace_id, data.role)
  }

  async function register(email: string, password: string, name: string) {
    const { data } = await axios.post(`${API}/auth/register`, { email, password, name })
    setAuth(data.token, data.user, data.workspace_id, data.role)
  }

  function setAuth(newToken: string, newUser: { id: string; email: string; name: string }, newWorkspaceId?: string, newRole?: string) {
    token.value = newToken
    user.value = newUser
    if (newWorkspaceId) {
      workspaceId.value = newWorkspaceId
      localStorage.setItem('workspace_id', newWorkspaceId)
    }
    if (newRole) {
      role.value = newRole as Role
      localStorage.setItem('role', newRole)
    }
    localStorage.setItem('token', newToken)
    axios.defaults.headers.common['Authorization'] = `Bearer ${newToken}`
  }

  function logout() {
    token.value = null
    user.value = null
    workspaceId.value = null
    role.value = null
    localStorage.removeItem('token')
    localStorage.removeItem('workspace_id')
    localStorage.removeItem('role')
    delete axios.defaults.headers.common['Authorization']
  }

  async function fetchWorkspaces() {
    const { data } = await axios.get(`${API}/workspaces`)
    if (data.workspaces?.length > 0) {
      workspaceId.value = data.workspaces[0].id
      localStorage.setItem('workspace_id', data.workspaces[0].id)
    }
    return data.workspaces
  }

  return { 
    user, token, workspaceId, role, 
    isAuthenticated, isOwner, isAdmin, isEngineer, isViewer, hasMinRole,
    login, register, logout, fetchWorkspaces 
  }
})
