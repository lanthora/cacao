<template>
  <a-layout style="min-height: 100vh">
    <user-sider value="route" />
    <a-layout>
      <page-header :title="$t('route.title')" :subtitle="$t('route.subtitle')" />
      <a-layout-content :style="{ margin: '24px 16px 0' }">
        <div :style="{ padding: '24px', background: '#fff' }">
          <a-alert
            v-if="loadError"
            type="error"
            show-icon
            :message="$t('route.loadFailed')"
            :style="{ marginBottom: '16px' }"
          >
            <template #action>
              <a-button size="small" @click="reload">{{ $t('common.retry') }}</a-button>
            </template>
          </a-alert>
          <a-space style="margin-bottom: 16px">
            <a-button type="primary" @click="openRouteDialog">
              {{ $t('route.add') }}
            </a-button>
          </a-space>
          <a-table :columns="routeColumns" :dataSource="routeSource" :scroll="{ x: 'max-content' }">
            <template #emptyText>
              <a-empty :description="$t('route.empty')" />
            </template>
            <template #bodyCell="{ column, record }">
              <template v-if="column.key === 'action'">
                <a-space wrap>
                  <a-button type="primary" size="small" @click="editRoute(record)">
                    {{ $t('route.edit') }}
                  </a-button>
                  <a-popconfirm
                    :title="$t('route.confirmDelete')"
                    :ok-text="$t('common.delete')"
                    :cancel-text="$t('common.cancel')"
                    @confirm="deleteRoute(record)"
                  >
                    <a-button danger type="primary" size="small">
                      {{ $t('route.delete') }}
                    </a-button>
                  </a-popconfirm>
                </a-space>
              </template>
            </template>
          </a-table>
        </div>
        <a-modal
          v-model:open="routeDialogOpen"
          :title="routeDialogTitle"
          :ok-text="$t('common.save')"
          :cancel-text="$t('common.cancel')"
          @ok="submitRoute"
        >
          <a-form :model="routeDialogState" layout="vertical" :style="{ margin: '16px 0 0' }">
            <a-form-item :label="$t('route.columns.network')">
              <a-select
                ref="select"
                v-model:value="routeDialogState.netid"
                :placeholder="$t('route.placeholder.network')"
                :options="netOptions"
              >
              </a-select>
            </a-form-item>
            <a-form-item :label="$t('route.columns.device')" :extra="$t('route.deviceHelp')">
              <div style="display: flex; gap: 8px">
                <a-input
                  v-model:value="deviceInput"
                  :placeholder="$t('route.placeholder.device')"
                  style="flex: 1"
                  @press-enter="addDeviceCidr"
                />
                <a-button type="primary" @click="addDeviceCidr">{{
                  $t('route.addDevice')
                }}</a-button>
              </div>
              <a-space v-if="routeDialogState.cidrs.length" wrap style="margin-top: 8px">
                <a-tag
                  v-for="cidr in routeDialogState.cidrs"
                  :key="cidr"
                  closable
                  @close="removeDeviceCidr(cidr)"
                >
                  {{ cidr }}
                </a-tag>
              </a-space>
            </a-form-item>
            <a-form-item :label="$t('route.columns.excludes')" :extra="$t('route.excludesHelp')">
              <div style="display: flex; gap: 8px">
                <a-input
                  v-model:value="excludeInput"
                  :placeholder="$t('route.placeholder.excludes')"
                  style="flex: 1"
                  @press-enter="addExclude"
                />
                <a-button type="primary" @click="addExclude">{{ $t('route.addExclude') }}</a-button>
              </div>
              <a-space v-if="routeDialogState.excludes.length" wrap style="margin-top: 8px">
                <a-tag
                  v-for="cidr in routeDialogState.excludes"
                  :key="cidr"
                  closable
                  @close="removeExclude(cidr)"
                >
                  {{ cidr }}
                </a-tag>
              </a-space>
            </a-form-item>
            <a-form-item
              :label="$t('route.columns.destination')"
              :extra="$t('route.destinationHelp')"
            >
              <a-input
                v-model:value="routeDialogState.dstcidr"
                :placeholder="$t('route.placeholder.destination')"
              />
            </a-form-item>
            <a-form-item :label="$t('route.columns.nextHop')" :extra="$t('route.nextHopHelp')">
              <a-input
                v-model:value="routeDialogState.nexthop"
                :placeholder="$t('route.placeholder.nextHop')"
              />
            </a-form-item>
            <a-form-item :label="$t('route.columns.priority')" :extra="$t('route.priorityHelp')">
              <a-input-number
                style="width: 100%"
                :controls="false"
                v-model:value="routeDialogState.priority"
                :placeholder="$t('route.placeholder.priority')"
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
import { onMounted, onBeforeMount, ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { describeStatus } from '../i18n/status'

const { t } = useI18n()

const parseIPv4 = (s) => {
  const parts = String(s || '')
    .trim()
    .split('.')
  if (parts.length !== 4) return null
  const nums = parts.map((p) => Number(p))
  if (nums.some((n) => !Number.isInteger(n) || n < 0 || n > 255)) return null
  return nums
}

const maskToPrefix = (mask) => {
  const nums = parseIPv4(mask)
  if (!nums) return null
  let prefix = 0
  let zeroSeen = false
  for (const octet of nums) {
    for (let bit = 7; bit >= 0; bit--) {
      if ((octet >> bit) & 1) {
        if (zeroSeen) return null
        prefix++
      } else {
        zeroSeen = true
      }
    }
  }
  return prefix
}

const parseCidr = (cidr) => {
  const s = String(cidr || '').trim()
  const slash = s.indexOf('/')
  if (slash < 0) return null
  const ip = parseIPv4(s.slice(0, slash))
  const prefix = Number(s.slice(slash + 1))
  if (!ip || !Number.isInteger(prefix) || prefix < 0 || prefix > 32) return null
  const mask = prefix === 0 ? 0 : (0xffffffff << (32 - prefix)) >>> 0
  const maskNums = [(mask >>> 24) & 255, (mask >>> 16) & 255, (mask >>> 8) & 255, mask & 255]
  return {
    addr: ip.map((n, i) => n & maskNums[i]).join('.'),
    mask: maskNums.join('.')
  }
}

const formatCidr = (addr, mask) => {
  const prefix = maskToPrefix(mask)
  if (prefix == null) return addr || ''
  return `${addr}/${prefix}`
}

const canonicalCidr = (parsed) => `${parsed.addr}/${maskToPrefix(parsed.mask)}`

// subnetOf reports whether innerCidr lies entirely within outerCidr (both IPv4
// CIDR strings). Mirrors api/route_cidr.go validateRouteExcludes.
const subnetOf = (outerCidr, innerCidr) => {
  const outer = parseCidr(outerCidr)
  const inner = parseCidr(innerCidr)
  if (!outer || !inner) return false
  const outerPrefix = maskToPrefix(outer.mask)
  const innerPrefix = maskToPrefix(inner.mask)
  if (outerPrefix == null || innerPrefix == null) return false
  if (innerPrefix < outerPrefix) return false
  const outerMask = parseIPv4(outer.mask)
  const outerNet = parseIPv4(outer.addr)
  const innerNet = parseIPv4(inner.addr)
  if (!outerMask || !outerNet || !innerNet) return false
  return innerNet.map((n, i) => n & outerMask[i]).every((n, i) => n === outerNet[i])
}

const routeColumns = computed(() => [
  {
    title: t('route.columns.network'),
    dataIndex: 'netid',
    key: 'netid',
    align: 'center',
    customRender: (text) => {
      var net = getNetByID(text.value)
      return net ? net.netname : ''
    }
  },
  {
    title: t('route.columns.device'),
    key: 'device',
    align: 'center',
    customRender: ({ record }) => (record.cidrs || []).join(', ')
  },
  {
    title: t('route.columns.excludes'),
    dataIndex: 'excludes',
    key: 'excludes',
    align: 'center',
    customRender: (text) => {
      const list = text.value || []
      return list.length ? list.join(', ') : t('common.emptyValue')
    }
  },
  {
    title: t('route.columns.destination'),
    key: 'destination',
    align: 'center',
    customRender: ({ record }) => formatCidr(record.dstaddr, record.dstmask)
  },
  {
    title: t('route.columns.nextHop'),
    dataIndex: 'nexthop',
    key: 'nexthop',
    align: 'center'
  },
  {
    title: t('route.columns.priority'),
    dataIndex: 'priority',
    key: 'priority',
    align: 'center'
  },
  {
    title: t('route.columns.action'),
    key: 'action',
    align: 'center'
  }
])

const routeDialogOpen = ref(false)
const loadError = ref(false)

const routeSource = ref([])

const updateRouteSource = async () => {
  loadError.value = false
  try {
    const response = await axios.post('/api/route/show')
    if (response.data.status !== 0) {
      loadError.value = true
      return
    }
    routeSource.value = response.data.data.routes
  } catch {
    loadError.value = true
  }
}

const reload = () => {
  updateRouteSource()
  updateNetMap()
}

onMounted(() => {
  updateRouteSource()
})

const routeDialogState = ref({
  routeid: null,
  netid: 0,
  cidrs: [],
  excludes: [],
  dstcidr: '',
  nexthop: '',
  priority: 0
})

const routeDialogTitle = computed(() =>
  routeDialogState.value.routeid == null ? t('route.modalTitle') : t('route.editModalTitle')
)

const deviceInput = ref('')

const addDeviceCidr = () => {
  const device = parseCidr(deviceInput.value)
  if (!device) {
    message.error(t('route.invalidDeviceCidr'))
    return
  }
  const cidr = canonicalCidr(device)
  if (!routeDialogState.value.cidrs.includes(cidr)) {
    routeDialogState.value.cidrs.push(cidr)
  }
  deviceInput.value = ''
}

const removeDeviceCidr = (cidr) => {
  routeDialogState.value.cidrs = routeDialogState.value.cidrs.filter((item) => item !== cidr)
}

const excludeInput = ref('')

const addExclude = () => {
  const cidr = excludeInput.value.trim()
  if (!cidr || routeDialogState.value.excludes.includes(cidr)) {
    return
  }
  routeDialogState.value.excludes.push(cidr)
  excludeInput.value = ''
}

const removeExclude = (cidr) => {
  routeDialogState.value.excludes = routeDialogState.value.excludes.filter((item) => item !== cidr)
}

const openRouteDialog = () => {
  routeDialogState.value.routeid = null
  routeDialogState.value.netid = null
  routeDialogState.value.cidrs = []
  deviceInput.value = ''
  routeDialogState.value.excludes = []
  excludeInput.value = ''
  routeDialogState.value.dstcidr = null
  routeDialogState.value.nexthop = null
  routeDialogState.value.priority = null
  routeDialogOpen.value = true
}

const editRoute = (record) => {
  routeDialogState.value.routeid = record.routeid
  routeDialogState.value.netid = record.netid
  routeDialogState.value.cidrs = [...(record.cidrs || [])]
  deviceInput.value = ''
  routeDialogState.value.excludes = [...(record.excludes || [])]
  excludeInput.value = ''
  routeDialogState.value.dstcidr = formatCidr(record.dstaddr, record.dstmask)
  routeDialogState.value.nexthop = record.nexthop
  routeDialogState.value.priority = record.priority
  routeDialogOpen.value = true
}

const submitRoute = async () => {
  const state = routeDialogState.value

  const devices = state.cidrs.map(parseCidr)
  const destination = parseCidr(state.dstcidr)

  if (state.cidrs.length === 0) {
    message.error(t('route.deviceCidrRequired'))
    return
  }
  if (devices.some((device) => !device)) {
    message.error(t('route.invalidDeviceCidr'))
    return
  }
  if (!destination) {
    message.error(t('route.invalidDestinationCidr'))
    return
  }
  if (!parseIPv4(state.nexthop)) {
    message.error(t('route.invalidNextHop'))
    return
  }
  if (state.excludes.some((cidr) => !state.cidrs.some((forward) => subnetOf(forward, cidr)))) {
    message.error(t('route.excludeOutOfRange'))
    return
  }

  const editing = state.routeid != null

  try {
    if (editing) {
      const delResponse = await axios.post('/api/route/delete', {
        routeid: state.routeid
      })
      if (delResponse.data.status !== 0) {
        message.error(describeStatus(t, delResponse.data.status))
        return
      }
    }

    const response = await axios.post('/api/route/insert', {
      netid: state.netid,
      cidrs: state.cidrs.map((cidr) => canonicalCidr(parseCidr(cidr))),
      dstaddr: destination.addr,
      dstmask: destination.mask,
      nexthop: state.nexthop,
      priority: state.priority,
      excludes: state.excludes
    })

    if (response.data.status !== 0) {
      message.error(describeStatus(t, response.data.status))
      return
    }

    routeDialogOpen.value = false
    message.success(editing ? t('route.updated') : t('route.created'))
    await updateRouteSource()
  } catch {
    message.error(t('auth.requestFailed'))
  }
}

const deleteRoute = async (record) => {
  try {
    const response = await axios.post('/api/route/delete', {
      routeid: record.routeid
    })
    if (response.data.status !== 0) {
      message.error(describeStatus(t, response.data.status))
      return
    }
    message.success(t('route.deleted'))
    await updateRouteSource()
  } catch {
    message.error(t('auth.requestFailed'))
  }
}

const netMap = ref()
const netOptions = ref([])

const getNetByID = (netid) => {
  return netMap.value.get(netid)
}

const updateNetMap = async () => {
  try {
    const response = await axios.post('/api/net/show')
    if (response.data.status !== 0) {
      loadError.value = true
      return
    }
    const nets = response.data.data.nets
    netMap.value = new Map(
      nets.map(function (object) {
        return [object.netid, object]
      })
    )
    netOptions.value = nets.map(function (object) {
      return { label: object.netname, value: object.netid }
    })
  } catch {
    loadError.value = true
  }
}
onBeforeMount(() => {
  updateNetMap()
})
</script>
