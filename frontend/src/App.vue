<template>
  <div id="app" class="min-h-screen bg-gray-50">
    <nav v-if="authStore.isAuthenticated" class="bg-white shadow-sm border-b border-gray-200">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="flex justify-between h-16">
          <div class="flex items-center">
            <router-link to="/" class="text-xl font-bold text-emerald-700">Agrowater</router-link>
            <div class="hidden sm:ml-8 sm:flex sm:space-x-4">
              <router-link to="/" class="nav-link">Dashboard</router-link>
              <router-link to="/projects" class="nav-link">Projects</router-link>
            </div>
          </div>
          <div class="flex items-center space-x-4">
            <select v-model="locale" class="text-sm border rounded px-2 py-1">
              <option value="en">EN</option>
              <option value="zh">中文</option>
              <option value="es">ES</option>
            </select>
            <button @click="logout" class="text-sm text-gray-500 hover:text-gray-700">Logout</button>
          </div>
        </div>
      </div>
    </nav>
    <main>
      <router-view />
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from './stores/auth'
import { useI18n } from 'vue-i18n'

const authStore = useAuthStore()
const router = useRouter()
const { locale } = useI18n()

function logout() {
  authStore.logout()
  router.push('/login')
}
</script>

<style>
.nav-link {
  @apply px-3 py-2 rounded-md text-sm font-medium text-gray-600 hover:text-gray-900 hover:bg-gray-100;
}
</style>
