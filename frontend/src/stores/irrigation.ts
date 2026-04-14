import { defineStore } from 'pinia'
import { ref } from 'vue'
import axios from 'axios'

const API = '/api/v1'

export interface Crop {
  id: string
  name: string
  name_zh: string
  name_es: string
  category: string
  peak_et_mm_day: number
  water_requirement_mm_season: number
  row_spacing_min_m: number
  row_spacing_max_m: number
  plant_spacing_min_m: number
  plant_spacing_max_m: number
  root_depth_cm: number
  effective_root_depth_cm: number
  allowable_deficit: number
  tolerates_drought: boolean
  frost_tolerance_c: number
}

export interface SoilType {
  id: string
  name: string
  name_zh: string
  name_es: string
  texture: string
  field_capacity_vol_pct: number
  wilting_point_vol_pct: number
  available_water_mm_m: number
  compaction_risk: string
}

export interface IrrigationDesign {
  system_type: string
  peak_daily_demand_lpd: number
  design_flow_rate_lh: number
  num_emitters: number
  total_dynamic_head_m: number
  pipe_segments: any[]
  warnings: string[]
}

export interface WeatherData {
  latitude: number
  longitude: number
  daily: any
  climate: any
}

export interface DailyWaterBalance {
  date: string
  crop_et_mm: number
  rainfall_mm: number
  irrigation_mm: number
  soil_storage_mm: number
  deficit_mm: number
  excess_mm: number
}

export const useIrrigationStore = defineStore('irrigation', () => {
  const crops = ref<Crop[]>([])
  const soils = ref<SoilType[]>([])
  const designResult = ref<IrrigationDesign | null>(null)
  const waterBudget = ref<any[]>([])
  const weatherData = ref<WeatherData | null>(null)
  const dailyBalance = ref<DailyWaterBalance[]>([])

  async function fetchCrops() {
    const { data } = await axios.get(`${API}/crops`)
    crops.value = data.crops || []
  }

  async function fetchSoils() {
    const { data } = await axios.get(`${API}/soils`)
    soils.value = data.soils || []
  }

  async function runDesign(projectId: string, parcelId: string, params: any) {
    const { data } = await axios.post(`${API}/projects/${projectId}/design/${parcelId}`, params, { withCredentials: true })
    designResult.value = data.design
    return data.design
  }

  async function fetchWaterBudget(projectId: string) {
    const { data } = await axios.get(`${API}/projects/${projectId}/water-budget`, { withCredentials: true })
    waterBudget.value = data.budget || []
  }

  async function fetchDailyWaterBalance(projectId: string) {
    const { data } = await axios.get(`${API}/projects/${projectId}/water-budget/daily`, { withCredentials: true })
    dailyBalance.value = data.daily || []
  }

  async function fetchWeather(projectId: string, startDate?: string, endDate?: string) {
    const params = new URLSearchParams()
    if (startDate) params.set('start_date', startDate)
    if (endDate) params.set('end_date', endDate)
    const { data } = await axios.get(`${API}/projects/${projectId}/water-budget/weather?${params}`, { withCredentials: true })
    weatherData.value = data
    return data
  }

  return { crops, soils, designResult, waterBudget, weatherData, dailyBalance, fetchCrops, fetchSoils, runDesign, fetchWaterBudget, fetchDailyWaterBalance, fetchWeather }
})
