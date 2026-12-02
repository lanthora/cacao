<template>
  <div class="container">
    <a-spin v-if="!failed" :tip="$t('loading.title')" size="large" />
    <a-result v-else status="warning" :title="$t('loading.failed')">
      <template #extra>
        <a-button type="primary" @click="userInfo">{{ $t('common.retry') }}</a-button>
      </template>
    </a-result>
  </div>
</template>

<script setup>
import axios from 'axios'
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()
const failed = ref(false)

onMounted(() => {
  userInfo()
})

const userInfo = async () => {
  failed.value = false
  try {
    const response = await axios.post('/api/user/info')
    if (response.data.status !== 0) {
      failed.value = true
      return
    }
    const role = response.data.data.role
    if (role === 'admin') {
      router.push('/admin/setting')
    } else {
      router.push('/statistics')
    }
  } catch {
    failed.value = true
  }
}
</script>

<style scoped>
.container {
  display: flex;
  justify-content: center;
  align-items: center;
  height: 100vh;
  padding: 24px;
  box-sizing: border-box;
}
</style>
