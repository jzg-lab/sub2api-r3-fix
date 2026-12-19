<template>
  <AppLayout>
    <OnlineChat v-if="auth.user" :key="auth.user.id" :user-id="auth.user.id" />
  </AppLayout>
</template>

<script setup lang="ts">
import AppLayout from '@/components/layout/AppLayout.vue'
import OnlineChat from '@/features/online/OnlineChat.vue'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
</script>
