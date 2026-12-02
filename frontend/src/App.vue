<template>
  <a-config-provider
    :locale="antdLocale"
    :theme="{ token: { colorPrimary: '#3b806b', colorInfo: '#3b806b', borderRadius: 8 } }"
  >
    <main>
      <RouterView />
    </main>
  </a-config-provider>
</template>

<script setup>
import axios from 'axios'
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import enUS from 'ant-design-vue/es/locale/en_US'
import zhCN from 'ant-design-vue/es/locale/zh_CN'

const router = useRouter()
const { locale } = useI18n({ useScope: 'global' })
const antdLocale = computed(() => (locale.value === 'zh-CN' ? zhCN : enUS))

// Page components report their own errors. The interceptor only routes
// session-level responses so failures are never shown twice or in English.
axios.interceptors.response.use(
  (response) => {
    const status = response.data.status
    if (status === 2) {
      router.push('/login')
    } else if (status === 11) {
      router.push('/')
    }
    return response
  },
  (error) => {
    return Promise.reject(error)
  }
)
</script>
