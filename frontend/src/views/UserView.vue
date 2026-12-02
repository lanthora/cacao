<template>
  <a-layout style="min-height: 100vh">
    <user-sider value="user" />
    <a-layout>
      <page-header :title="$t('user.title')" :subtitle="$t('user.subtitle')" />
      <a-layout-content :style="{ margin: '24px 16px 0' }">
        <div :style="{ padding: '24px', background: '#fff' }">
          <a-form :label-col="{ style: { width: '150px' } }">
            <a-form-item :label="$t('user.username')"> {{ username }} </a-form-item>
            <a-form-item :label="$t('user.changePassword')" :extra="$t('user.passwordHint')">
              <a-form :model="passwordState" @finish="changePassword">
                <a-form-item :label="$t('user.oldPassword')">
                  <a-input
                    v-model:value="passwordState.old"
                    type="password"
                    autocomplete="current-password"
                    :placeholder="$t('user.inputOldPassword')"
                  >
                  </a-input>
                </a-form-item>
                <a-form-item :label="$t('user.newPassword')">
                  <a-input
                    v-model:value="passwordState.new"
                    type="password"
                    autocomplete="new-password"
                    :placeholder="$t('user.inputNewPassword')"
                  >
                  </a-input>
                </a-form-item>
                <a-form-item>
                  <a-button
                    type="primary"
                    html-type="submit"
                    :disabled="passwordState.old === '' || passwordState.new === ''"
                  >
                    {{ $t('user.update') }}
                  </a-button>
                </a-form-item>
              </a-form>
            </a-form-item>
          </a-form>
        </div>
      </a-layout-content>
      <footer-view />
    </a-layout>
  </a-layout>
</template>

<script setup>
import axios from 'axios'
import { ref, onMounted } from 'vue'
import { message } from 'ant-design-vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { describeStatus } from '../i18n/status'

const router = useRouter()
const { t } = useI18n()

const username = ref('')

onMounted(() => {
  fetchUsername()
})

const fetchUsername = async () => {
  try {
    const response = await axios.post('/api/user/info')
    const status = response.data.status
    if (status !== 0) {
      message.error(describeStatus(t, status))
      return
    }
    if (response.data.data.role === 'normal') {
      username.value = response.data.data.name
    } else {
      router.push('/')
    }
  } catch {
    message.error(t('user.loadFailed'))
  }
}

const passwordState = ref({
  old: '',
  new: ''
})

const changePassword = async () => {
  try {
    const response = await axios.post('/api/user/changePassword', {
      old: passwordState.value.old,
      new: passwordState.value.new
    })
    if (response.data.status !== 0) {
      // The backend reports a wrong current password with the shared
      // "incorrect credentials" code, so translate it for this form.
      const status = response.data.status
      message.error(status === 8 ? t('user.oldPasswordWrong') : describeStatus(t, status))
      return
    }
    message.success(t('user.changed'))
    passwordState.value.old = ''
    passwordState.value.new = ''
  } catch {
    message.error(t('auth.requestFailed'))
  }
}
</script>
