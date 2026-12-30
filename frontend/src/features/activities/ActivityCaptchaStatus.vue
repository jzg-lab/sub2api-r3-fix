<template>
  <div class="mt-3 rounded-lg border p-3 text-sm leading-6" role="status"
    :class="state === 'enabled' || state === 'checking'
      ? 'border-slate-200 bg-slate-50 text-slate-700 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-200'
      : 'border-amber-200 bg-amber-50 text-amber-900 dark:border-amber-800 dark:bg-amber-950/40 dark:text-amber-200'">
    <strong class="flex items-center gap-1.5">
      <Icon :name="state === 'enabled' ? 'checkCircle' : 'infoCircle'" size="sm" />
      {{ t('activities.captchaStatus.' + state, { provider }) }}
    </strong>
    <p v-if="state === 'disabled'">{{ t('activities.captchaStatus.manual') }}</p>
    <p v-if="state !== 'checking' && state !== 'enabled'">{{ t(claimAliyun ? 'activities.claimHint' : 'activities.captchaStatus.path') }}</p>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { getPublicSettings } from '@/api/auth'

const props = defineProps<{ claimAliyun?: boolean }>()
const { t } = useI18n()
const state = ref<'checking' | 'enabled' | 'disabled' | 'unknown'>('checking')
const provider = ref('')

onMounted(async () => {
  try {
    const s = await getPublicSettings()
    if (props.claimAliyun) {
      provider.value = t('activities.captchaStatus.aliyun')
      state.value = s.aliyun_captcha_scene_id?.trim() && s.aliyun_captcha_prefix?.trim() ? 'enabled' : 'unknown'
      return
    }
    const providers = [
      s.turnstile_enabled && 'Turnstile',
      s.tencent_captcha_enabled && t('activities.captchaStatus.tencent'),
      s.aliyun_captcha_enabled && t('activities.captchaStatus.aliyun')
    ].filter(Boolean)
    // Check the public fields required to render the existing challenge.
    const incomplete = (s.turnstile_enabled && !s.turnstile_site_key?.trim())
      || (s.tencent_captcha_enabled && !s.tencent_captcha_app_id?.trim())
      || (s.aliyun_captcha_enabled && (!s.aliyun_captcha_scene_id?.trim() || !s.aliyun_captcha_prefix?.trim()))
    provider.value = providers.join('')
    state.value = incomplete || providers.length > 1 ? 'unknown' : providers.length ? 'enabled' : 'disabled'
  } catch {
    state.value = 'unknown'
  }
})
</script>
