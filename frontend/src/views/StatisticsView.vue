<template>
  <a-layout style="min-height: 100vh">
    <user-sider value="statistics" />
    <a-layout>
      <page-header :title="$t('statistics.title')" :subtitle="$t('statistics.subtitle')" />
      <a-layout-content :style="{ margin: '24px 16px 0' }">
        <div :style="{ padding: '24px', background: '#fff' }">
          <a-alert
            v-if="loadError"
            type="error"
            show-icon
            :message="$t('statistics.loadFailed')"
            :style="{ marginBottom: '16px' }"
          >
            <template #action>
              <a-button size="small" @click="getUserInformation">{{ $t('common.retry') }}</a-button>
            </template>
          </a-alert>
          <p class="table-note">{{ $t('statistics.note') }}</p>
          <a-row>
            <a-col :xs="24" :sm="24" :md="12" :lg="6">
              <a-statistic :title="$t('statistics.columns.net')" :value="statistics.netnum" />
            </a-col>
            <a-col :xs="24" :sm="24" :md="12" :lg="6">
              <a-statistic :title="$t('statistics.columns.device')" :value="statistics.devnum" />
            </a-col>
            <a-col :xs="24" :sm="24" :md="12" :lg="6">
              <a-statistic
                :title="$t('statistics.columns.rx')"
                :value="formatBytes(statistics.rxsum)"
              />
            </a-col>
            <a-col :xs="24" :sm="24" :md="12" :lg="6">
              <a-statistic
                :title="$t('statistics.columns.tx')"
                :value="formatBytes(statistics.txsum)"
              />
            </a-col>
          </a-row>
        </div>
      </a-layout-content>
      <footer-view />
    </a-layout>
  </a-layout>
</template>

<script setup>
import axios from 'axios'
import { onMounted, ref } from 'vue'
import { formatBytes } from '../utils/format'

const loadError = ref(false)
const statistics = ref({
  netnum: 0,
  devnum: 0,
  rxsum: 0,
  txsum: 0
})

onMounted(() => {
  getUserInformation()
})

const getUserInformation = async () => {
  loadError.value = false
  try {
    const response = await axios.post('/api/user/statistics')
    if (response.data.status !== 0) {
      loadError.value = true
      return
    }
    statistics.value = response.data.data
  } catch {
    loadError.value = true
  }
}
</script>

<style scoped>
.table-note {
  margin: 0 0 12px;
  color: #78858d;
  font-size: 12px;
  line-height: 1.7;
}
</style>
