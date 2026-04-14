<template>
  <slot v-if="allowed" />
  <slot v-else name="fallback" />
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useAuthStore, type Role } from '../../stores/auth'

const props = defineProps<{
  requires?: Role | Role[]
  except?: Role | Role[]
}>()

const authStore = useAuthStore()

const allowed = computed(() => {
  if (props.except) {
    const exceptRoles = Array.isArray(props.except) ? props.except : [props.except]
    if (exceptRoles.includes(authStore.role || '')) {
      return false
    }
  }
  if (props.requires) {
    const requiresRoles = Array.isArray(props.requires) ? props.requires : [props.requires]
    if (!requiresRoles.some(role => authStore.hasMinRole(role))) {
      return false
    }
  }
  return true
})
</script>