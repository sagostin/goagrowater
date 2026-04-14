<template>
  <div class="bg-white rounded-lg shadow p-6">
    <div class="flex justify-between items-center mb-4">
      <h2 class="text-lg font-semibold">Equipment</h2>
      <button
        @click="showAddDialog = true"
        class="text-sm text-emerald-600 hover:text-emerald-700"
      >
        + Add Equipment
      </button>
    </div>

    <div v-if="selectedEquipment.length > 0" class="space-y-2">
      <div
        v-for="eq in selectedEquipment"
        :key="eq.id"
        class="flex items-center justify-between p-2 border rounded"
      >
        <div>
          <div class="font-medium text-sm">{{ eq.profile?.name || 'Unknown' }}</div>
          <div class="text-xs text-gray-500">{{ eq.profile?.equipment_type }}</div>
        </div>
        <button
          @click="removeEquipment(eq.id)"
          class="text-red-500 hover:text-red-700 text-sm"
        >
          Remove
        </button>
      </div>
    </div>

    <div v-else class="text-center py-4 text-gray-400 text-sm">
      No equipment added yet
    </div>

    <div v-if="showAddDialog" class="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
      <div class="bg-white rounded-lg shadow-lg p-6 w-96">
        <h3 class="text-lg font-semibold mb-4">Add Equipment</h3>
        <select v-model="selectedProfileId" class="w-full border rounded px-3 py-2 mb-4">
          <option value="">Select equipment...</option>
          <option v-for="p in profiles" :key="p.id" :value="p.id">
            {{ p.name }} ({{ p.equipment_type }})
          </option>
        </select>
        <div class="flex justify-end gap-2">
          <button @click="showAddDialog = false" class="px-4 py-2 text-sm border rounded">Cancel</button>
          <button @click="addEquipment" class="px-4 py-2 text-sm bg-emerald-600 text-white rounded">Add</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useEquipmentStore, ProjectEquipment } from '../../stores/equipment'

const props = defineProps<{
  projectId: string
  selectedEquipment: ProjectEquipment[]
}>()

const emit = defineEmits<{
  (e: 'add', profileId: string, parcelId?: string, notes?: string): void
  (e: 'remove', equipmentId: string): void
}>()

const equipmentStore = useEquipmentStore()
const showAddDialog = ref(false)
const selectedProfileId = ref('')

const profiles = computed(() => equipmentStore.profiles)

onMounted(() => {
  equipmentStore.fetchProfiles()
})

function addEquipment() {
  if (!selectedProfileId.value) return
  emit('add', selectedProfileId.value)
  selectedProfileId.value = ''
  showAddDialog.value = false
}

function removeEquipment(equipmentId: string) {
  emit('remove', equipmentId)
}
</script>