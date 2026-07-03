<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import MainLayout from './layouts/MainLayout.vue'

const route = useRoute()
const showLayout = computed(() => route.name !== 'login')
</script>

<template>
  <MainLayout v-if="showLayout">
    <router-view />
  </MainLayout>
  <router-view v-else />
</template>
