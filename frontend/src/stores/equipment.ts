import { defineStore } from 'pinia'
import { ref } from 'vue'
import axios from 'axios'

const API = '/api/v1'

export interface EquipmentProfile {
  id: string
  workspace_id?: string
  name: string
  equipment_type: 'tractor' | 'sprayer' | 'harvester' | 'platform' | 'wind_machine' | 'custom'
  width_m: number
  length_m: number
  height_m: number
  min_turn_radius_m: number
  wheel_track_m: number
  ground_pressure_kpa: number
  attachment_width_m: number
  is_custom: boolean
}

export interface ProjectEquipment {
  id: string
  project_id: string
  equipment_profile_id: string
  parcel_id?: string
  notes?: string
  profile?: EquipmentProfile
}

export interface CompactionModel {
  equipmentId: string
  usageCount: number
  groundPressureKpa: number
  soilCompactionRisk: 'low' | 'medium' | 'high' | 'very_high'
}

export const useEquipmentStore = defineStore('equipment', () => {
  const profiles = ref<EquipmentProfile[]>([])
  const selectedProfiles = ref<ProjectEquipment[]>([])
  const compactionModel = ref<CompactionModel | null>(null)
  const loading = ref(false)

  async function fetchProfiles(workspaceId?: string) {
    loading.value = true
    try {
      const url = workspaceId ? `${API}/equipment?workspace_id=${workspaceId}` : `${API}/equipment`
      const { data } = await axios.get(url, { withCredentials: true })
      profiles.value = data.equipment || []
    } finally {
      loading.value = false
    }
  }

  async function fetchProjectEquipment(projectId: string) {
    const { data } = await axios.get(`${API}/projects/${projectId}/equipment`, { withCredentials: true })
    selectedProfiles.value = data.equipment || []
  }

  async function addEquipment(projectId: string, profileId: string, parcelId?: string, notes?: string) {
    const { data } = await axios.post(`${API}/projects/${projectId}/equipment`, {
      equipment_profile_id: profileId,
      parcel_id: parcelId,
      notes,
    }, { withCredentials: true })
    selectedProfiles.value.push(data)
    return data
  }

  async function removeEquipment(projectId: string, equipmentId: string) {
    await axios.delete(`${API}/projects/${projectId}/equipment/${equipmentId}`, { withCredentials: true })
    selectedProfiles.value = selectedProfiles.value.filter(e => e.id !== equipmentId)
  }

  function assessCompaction(equipment: EquipmentProfile, usageCount: number, soilRisk: string): CompactionModel {
    const riskLevels = ['low', 'medium', 'high', 'very_high']
    const soilRiskIndex = riskLevels.indexOf(soilRisk)
    const pressureFactor = equipment.ground_pressure_kpa > 100 ? 2 : equipment.ground_pressure_kpa > 50 ? 1 : 0
    const usageFactor = Math.min(Math.floor(usageCount / 10), 3)
    const combinedRisk = Math.min(soilRiskIndex + pressureFactor + usageFactor, 3)

    return {
      equipmentId: equipment.id,
      usageCount,
      groundPressureKpa: equipment.ground_pressure_kpa,
      soilCompactionRisk: riskLevels[combinedRisk] as CompactionModel['soilCompactionRisk'],
    }
  }

  function setCompactionModel(model: CompactionModel | null) {
    compactionModel.value = model
  }

  return {
    profiles,
    selectedProfiles,
    compactionModel,
    loading,
    fetchProfiles,
    fetchProjectEquipment,
    addEquipment,
    removeEquipment,
    assessCompaction,
    setCompactionModel,
  }
})