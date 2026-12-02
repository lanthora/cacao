<template>
  <a-layout style="min-height: 100vh">
    <user-sider value="network" />
    <a-layout>
      <page-header :title="$t('network.title')" :subtitle="$t('network.subtitle')" />
      <a-layout-content :style="{ margin: '24px 16px 0' }">
        <div :style="{ padding: '24px', background: '#fff' }">
          <a-alert
            v-if="loadError"
            type="error"
            show-icon
            :message="$t('network.loadFailed')"
            :style="{ marginBottom: '16px' }"
          >
            <template #action>
              <a-button size="small" @click="updateNetSource">{{ $t('common.retry') }}</a-button>
            </template>
          </a-alert>
          <a-space style="margin-bottom: 16px">
            <a-button type="primary" @click="openNetDialog(null)">
              {{ $t('network.add') }}
            </a-button>
          </a-space>
          <a-table :columns="netColumns" :dataSource="netSource" :scroll="{ x: 'max-content' }">
            <template #emptyText>
              <a-empty :description="$t('network.empty')" />
            </template>
            <template #bodyCell="{ column, record }">
              <template v-if="column.key === 'action'">
                <a-space wrap>
                  <a-button type="primary" size="small" @click="openNetDialog(record)">
                    {{ $t('network.edit') }}
                  </a-button>
                  <a-popconfirm
                    :title="$t('network.confirmDelete', { name: record.netname })"
                    :ok-text="$t('common.delete')"
                    :cancel-text="$t('common.cancel')"
                    @confirm="deleteNet(record)"
                  >
                    <a-button danger type="primary" size="small">
                      {{ $t('network.delete') }}
                    </a-button>
                  </a-popconfirm>
                </a-space>
              </template>
            </template>
          </a-table>
        </div>
        <a-modal
          v-model:open="netDialogOpen"
          :title="netDialogTitle"
          :ok-text="$t('common.save')"
          :cancel-text="$t('common.cancel')"
          @ok="handleNetDialog"
        >
          <a-form :model="netDialogState" layout="vertical" :style="{ margin: '16px 0 0' }">
            <a-form-item :label="$t('network.netName')" :extra="$t('network.netNameHelp')">
              <a-input
                v-model:value="netDialogState.netname"
                :placeholder="$t('network.netNamePlaceholder')"
              />
            </a-form-item>
            <a-form-item :label="$t('network.password')" :extra="$t('network.passwordHelp')">
              <a-input-password
                v-model:value="netDialogState.password"
                :placeholder="$t('network.passwordPlaceholder')"
                autocomplete="new-password"
              />
            </a-form-item>
            <a-form-item :label="$t('network.dhcp')" :extra="$t('network.dhcpHelp')">
              <a-input
                v-model:value="netDialogState.dhcp"
                :placeholder="$t('network.dhcpPlaceholder')"
              />
            </a-form-item>
            <a-form-item :label="$t('network.broadcast')" :extra="$t('network.broadcastHelp')">
              <a-select
                v-model:value="netDialogState.broadcast"
                :placeholder="$t('network.broadcastPlaceholder')"
              >
                <a-select-option value="true">{{ $t('network.enable') }}</a-select-option>
                <a-select-option value="false">{{ $t('network.disable') }}</a-select-option>
              </a-select>
            </a-form-item>
            <a-form-item :label="$t('network.lease')" :extra="$t('network.leaseHelp')">
              <a-input-number
                style="width: 100%"
                :min="0"
                :precision="0"
                :controls="false"
                v-model:value="netDialogState.lease"
                :placeholder="$t('network.leasePlaceholder')"
              />
            </a-form-item>
          </a-form>
        </a-modal>
      </a-layout-content>
      <footer-view />
    </a-layout>
  </a-layout>
</template>

<script setup>
import axios from 'axios'
import { message } from 'ant-design-vue'
import { onMounted, ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { describeStatus } from '../i18n/status'

const { t } = useI18n()

const netColumns = computed(() => [
  {
    title: t('network.netName'),
    dataIndex: 'netname',
    key: 'netname',
    align: 'center',
    size: '150px'
  },
  {
    title: t('network.password'),
    dataIndex: 'password',
    key: 'password',
    align: 'center'
  },
  {
    title: t('network.dhcp'),
    dataIndex: 'dhcp',
    key: 'dhcp',
    align: 'center'
  },
  {
    title: t('network.broadcast'),
    dataIndex: 'broadcast',
    key: 'broadcast',
    align: 'center',
    customRender: (text) => {
      return text.value ? t('network.enable') : t('network.disable')
    }
  },
  {
    title: t('network.lease'),
    dataIndex: 'lease',
    key: 'lease',
    align: 'center'
  },
  {
    title: t('network.action'),
    key: 'action',
    align: 'center'
  }
])

const netDialogOpen = ref(false)
const loadError = ref(false)

const netSource = ref([])

const updateNetSource = async () => {
  loadError.value = false
  try {
    const response = await axios.post('/api/net/show')
    if (response.data.status !== 0) {
      loadError.value = true
      return
    }
    netSource.value = response.data.data.nets
  } catch {
    loadError.value = true
  }
}

onMounted(() => {
  updateNetSource()
})

const netDialogState = ref({
  netid: 0,
  netname: '',
  password: '',
  dhcp: '',
  broadcast: false,
  lease: 0
})

const netDialogTitle = computed(() =>
  netDialogState.value.netid == null ? t('network.newTitle') : t('network.editTitle')
)

const openNetDialog = (record) => {
  netDialogState.value.netid = record ? record.netid : null
  netDialogState.value.netname = record ? record.netname : null
  netDialogState.value.password = record ? record.password : null
  netDialogState.value.dhcp = record ? record.dhcp : null
  netDialogState.value.broadcast = record ? (record.broadcast ? 'true' : 'false') : null
  netDialogState.value.lease = record ? record.lease : null
  netDialogOpen.value = true
}

const handleNetDialog = () => {
  if (netDialogState.value.netid == null) {
    addNet()
  } else {
    editNet()
  }
}

const netPayload = () => ({
  netname: (netDialogState.value.netname || '').trim(),
  password: netDialogState.value.password,
  dhcp: (netDialogState.value.dhcp || '').trim(),
  broadcast: netDialogState.value.broadcast === 'true',
  lease: netDialogState.value.lease
})

const addNet = async () => {
  try {
    const response = await axios.post('/api/net/insert', netPayload())
    if (response.data.status !== 0) {
      message.error(describeStatus(t, response.data.status))
      return
    }
    netDialogOpen.value = false
    message.success(t('network.created'))
    await updateNetSource()
  } catch {
    message.error(t('auth.requestFailed'))
  }
}

const editNet = async () => {
  try {
    const response = await axios.post('/api/net/edit', {
      netid: netDialogState.value.netid,
      ...netPayload()
    })
    if (response.data.status !== 0) {
      message.error(describeStatus(t, response.data.status))
      return
    }
    netDialogOpen.value = false
    message.success(t('network.updated'))
    await updateNetSource()
  } catch {
    message.error(t('auth.requestFailed'))
  }
}

const deleteNet = async (record) => {
  try {
    const response = await axios.post('/api/net/delete', {
      netid: record.netid
    })
    if (response.data.status !== 0) {
      message.error(describeStatus(t, response.data.status))
      return
    }
    message.success(t('network.deleted'))
    await updateNetSource()
  } catch {
    message.error(t('auth.requestFailed'))
  }
}
</script>
