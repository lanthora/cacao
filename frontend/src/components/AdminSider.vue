<template>
  <a-layout-sider breakpoint="lg" collapsed-width="0">
    <logo-view />
    <a-menu v-model:selectedKeys="selectedKeys" theme="dark" mode="inline" @click="handleMenuClick">
      <a-menu-item key="setting">
        <setting-outlined />
        <span class="nav-text">{{ $t('components.sider.setting') }}</span>
      </a-menu-item>
      <a-menu-item key="user">
        <team-outlined />
        <span class="nav-text">{{ $t('components.sider.user') }}</span>
      </a-menu-item>
      <a-menu-item key="logout">
        <logout-outlined />
        <span class="nav-text">{{ $t('components.sider.logout') }}</span>
      </a-menu-item>
    </a-menu>
  </a-layout-sider>
</template>

<script setup>
import { useRouter } from 'vue-router'
import { ref } from 'vue'
import { message } from 'ant-design-vue'
import { useI18n } from 'vue-i18n'
import axios from 'axios'
import { describeStatus } from '../i18n/status'

const router = useRouter()
const { t } = useI18n()

const props = defineProps({
  value: String
})

const selectedKeys = ref([props.value])

const handleMenuClick = async (item) => {
  if (item.key === 'logout') {
    try {
      const response = await axios.post('/api/user/logout')
      if (response.data.status !== 0) {
        message.error(describeStatus(t, response.data.status))
        return
      }
      router.push('/login')
    } catch {
      message.error(t('auth.requestFailed'))
    }
  } else {
    router.push('/admin/' + item.key)
  }
}
</script>
