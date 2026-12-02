<template>
  <a-layout style="min-height: 100vh">
    <admin-sider value="user" />
    <a-layout>
      <page-header :title="$t('adminUser.title')" :subtitle="$t('adminUser.subtitle')" />
      <a-layout-content :style="{ margin: '24px 16px 0' }">
        <div :style="{ padding: '24px', background: '#fff' }">
          <a-form :model="userState" layout="vertical">
            <a-form-item :label="$t('adminUser.username')">
              <a-input
                v-model:value="userState.username"
                :placeholder="$t('adminUser.usernamePlaceholder')"
              >
                <template #prefix><user-outlined class="input-icon" /></template>
              </a-input>
            </a-form-item>
            <a-form-item :label="$t('adminUser.password')" :extra="$t('adminUser.passwordHelp')">
              <a-input-password
                v-model:value="userState.password"
                autocomplete="new-password"
                :placeholder="$t('adminUser.passwordPlaceholder')"
              >
                <template #prefix><lock-outlined class="input-icon" /></template>
              </a-input-password>
            </a-form-item>
            <a-form-item>
              <a-space>
                <a-button
                  type="primary"
                  @click="adminAddUser"
                  :disabled="userState.username === '' || userState.password === ''"
                >
                  {{ $t('adminUser.create') }}
                </a-button>
                <a-button
                  @click="adminUpdateUserPassword"
                  :disabled="userState.username === '' || userState.password === ''"
                >
                  {{ $t('adminUser.update') }}
                </a-button>
              </a-space>
            </a-form-item>
          </a-form>
        </div>
        <div :style="{ padding: '24px', margin: '24px 0px 0px', background: '#fff' }">
          <a-alert
            v-if="loadError"
            type="error"
            show-icon
            :message="$t('adminUser.loadFailed')"
            :style="{ marginBottom: '16px' }"
          >
            <template #action>
              <a-button size="small" @click="updateUserSource">{{ $t('common.retry') }}</a-button>
            </template>
          </a-alert>
          <a-table
            :columns="userColumns"
            :dataSource="userSource"
            :scroll="{ x: 'max-content' }"
            row-key="userid"
          >
            <template #emptyText>
              <a-empty :description="$t('adminUser.empty')" />
            </template>
            <template #bodyCell="{ column, record }">
              <template v-if="column.key === 'action'">
                <a-popconfirm
                  v-if="record.role !== 'admin'"
                  :title="$t('adminUser.confirmDelete', { name: record.username })"
                  :ok-text="$t('common.delete')"
                  :cancel-text="$t('common.cancel')"
                  @confirm="deleteUser(record.userid)"
                >
                  <a-button danger type="primary" size="small">
                    {{ $t('adminUser.delete') }}
                  </a-button>
                </a-popconfirm>
                <a-tooltip v-else :title="$t('adminUser.cannotDeleteAdmin')">
                  <span>
                    <a-button danger type="primary" size="small" disabled>
                      {{ $t('adminUser.delete') }}
                    </a-button>
                  </span>
                </a-tooltip>
              </template>
            </template>
          </a-table>
        </div>
      </a-layout-content>
      <footer-view />
    </a-layout>
  </a-layout>
</template>

<script setup>
import { message } from 'ant-design-vue'
import axios from 'axios'
import { onMounted, ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { describeStatus } from '../i18n/status'
import { formatBytes } from '../utils/format'

const { t } = useI18n()

const userState = ref({
  username: '',
  password: ''
})

const loadError = ref(false)

const adminAddUser = async () => {
  try {
    const response = await axios.post('/api/admin/addUser', {
      username: userState.value.username.trim(),
      password: userState.value.password
    })
    if (response.data.status !== 0) {
      message.error(describeStatus(t, response.data.status))
      return
    }
    message.success(t('adminUser.created'))
    userState.value.username = ''
    userState.value.password = ''
    await updateUserSource()
  } catch {
    message.error(t('auth.requestFailed'))
  }
}

const adminUpdateUserPassword = async () => {
  try {
    const response = await axios.post('/api/admin/updateUserPassword', {
      username: userState.value.username.trim(),
      password: userState.value.password
    })
    if (response.data.status !== 0) {
      message.error(describeStatus(t, response.data.status))
      return
    }
    message.success(t('adminUser.passwordUpdated'))
    userState.value.username = ''
    userState.value.password = ''
    await updateUserSource()
  } catch {
    message.error(t('auth.requestFailed'))
  }
}

const userColumns = computed(() => [
  {
    title: t('adminUser.columns.username'),
    dataIndex: 'username',
    key: 'username',
    align: 'center'
  },
  {
    title: t('adminUser.columns.role'),
    dataIndex: 'role',
    key: 'role',
    align: 'center',
    customRender: (text) => t(`adminUser.role.${text.value}`)
  },
  {
    title: t('adminUser.columns.network'),
    dataIndex: 'netnum',
    key: 'netnum',
    align: 'center'
  },
  {
    title: t('adminUser.columns.device'),
    dataIndex: 'devnum',
    key: 'devnum',
    align: 'center'
  },
  {
    title: t('adminUser.columns.rx'),
    dataIndex: 'rxsum',
    key: 'rxsum',
    customRender: (text) => formatBytes(text.value),
    align: 'center'
  },
  {
    title: t('adminUser.columns.tx'),
    dataIndex: 'txsum',
    key: 'txsum',
    customRender: (text) => formatBytes(text.value),
    align: 'center'
  },
  {
    title: t('adminUser.columns.lastActiveTime'),
    dataIndex: 'lastActiveTime',
    key: 'lastActiveTime',
    align: 'center'
  },
  {
    title: t('adminUser.columns.action'),
    key: 'action',
    align: 'center'
  }
])

const userSource = ref([])

const updateUserSource = async () => {
  loadError.value = false
  try {
    const response = await axios.post('/api/admin/showUsers')
    if (response.data.status !== 0) {
      loadError.value = true
      return
    }
    userSource.value = response.data.data.users
  } catch {
    loadError.value = true
  }
}

onMounted(() => {
  updateUserSource()
})

const deleteUser = async (e) => {
  try {
    const response = await axios.post('/api/admin/deleteUser', {
      userid: e
    })
    if (response.data.status !== 0) {
      message.error(describeStatus(t, response.data.status))
      return
    }
    message.success(t('adminUser.deleted'))
    await updateUserSource()
  } catch {
    message.error(t('auth.requestFailed'))
  }
}
</script>

<style scoped>
.input-icon {
  color: rgba(0, 0, 0, 0.25);
}
</style>
