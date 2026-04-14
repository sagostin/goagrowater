import { defineStore } from 'pinia'
import { ref } from 'vue'
import axios from 'axios'
import { useAuthStore } from './auth'

const API = '/api/v1'

export interface Project {
  id: string
  workspace_id: string
  name: string
  description: string
  climate_zone: string
  created_at: string
  updated_at: string
}

export interface Parcel {
  id: string
  project_id: string
  name: string
  geometry: any
  area_sqm: number
  perimeter_m: number
  slope_degrees: number
  slope_aspect_degrees: number
}

export const useProjectStore = defineStore('project', () => {
  const projects = ref<Project[]>([])
  const activeProject = ref<Project | null>(null)
  const parcels = ref<Parcel[]>([])

  async function fetchProjects(workspaceId: string) {
    const { data } = await axios.get(`${API}/projects?workspace_id=${workspaceId}`, { withCredentials: true })
    projects.value = data.projects || []
  }

  async function createProject(workspaceId: string, name: string, description: string, climateZone: string) {
    const { data } = await axios.post(`${API}/projects`, {
      workspace_id: workspaceId,
      name,
      description,
      climate_zone: climateZone,
    }, { withCredentials: true })
    projects.value.unshift(data.project)
    return data.project
  }

  async function fetchParcels(projectId: string) {
    const { data } = await axios.get(`${API}/projects/${projectId}/parcels`, { withCredentials: true })
    parcels.value = data.parcels || []
  }

  async function createParcel(projectId: string, name: string, geometry: any) {
    const { data } = await axios.post(`${API}/projects/${projectId}/parcels`, { name, geometry }, { withCredentials: true })
    parcels.value.push(data.parcel)
    return data.parcel
  }

  return { projects, activeProject, parcels, fetchProjects, createProject, fetchParcels, createParcel }
})
