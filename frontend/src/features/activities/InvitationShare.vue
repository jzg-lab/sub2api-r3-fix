<template>
  <div class="grid min-w-0 items-center gap-6 sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
    <div class="mx-auto w-full max-w-[300px] overflow-hidden rounded-xl bg-slate-900 shadow-lg">
      <img v-if="image" :src="image" :alt="t('activities.invitation')" class="w-full" width="600" height="860" />
      <div v-else class="grid aspect-[30/43] place-content-center p-6 text-sm text-amber-100" role="status">
        {{ t('activities.' + (failed ? 'pictureFailed' : 'preparing')) }}
      </div>
    </div>
    <div class="min-w-0 space-y-4">
      <div>
        <h3 class="text-lg font-semibold">{{ t('activities.code', { code }) }}</h3>
        <p class="mt-2 text-sm leading-6 text-gray-600 dark:text-dark-300">{{ message }}</p>
      </div>
      <input class="input text-sm" :aria-label="t('activities.copyLink')" :value="link" readonly @focus="($event.target as HTMLInputElement).select()" />
      <div class="grid gap-2">
        <a v-if="image" class="btn btn-primary" :href="image" :download="'invitation-' + code + '.png'">
          <Icon name="download" size="sm" /> {{ t('activities.download') }}
        </a>
        <button v-if="supportsImage && image" class="btn btn-secondary" @click="copy('image')">{{ t('activities.copyPicture') }}</button>
        <button class="btn btn-secondary" @click="copy('message')">{{ t('activities.copyText') }}</button>
        <button class="btn btn-secondary" @click="copy('link')"><Icon name="copy" size="sm" />{{ t('activities.copyLink') }}</button>
      </div>
      <p role="status" class="min-h-5 text-sm" :class="copyError ? 'text-red-600' : 'text-emerald-600'">{{ notice }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores'
import Icon from '@/components/icons/Icon.vue'
import type { Activity } from '@/api/activities'
import { benefitOffer, displayTime, inviteURL, meteringText, tokens, total } from './format'
import { renderPoster } from './poster'

const props = defineProps<{ item: Activity; code: string }>()
const app = useAppStore()
const { t, locale } = useI18n()
const link = computed(() => inviteURL(props.item.id, props.code))
const terms = computed(() => ({
  title: props.item.title,
  amount: tokens(props.item.rules.newcomer.tokens, locale.value),
  hours: props.item.rules.newcomer.hours,
  count: props.item.rules.inviter.length,
  total: tokens(total(props.item.rules.inviter), locale.value),
  end: displayTime(props.item.ends_at)
}))
const offer = computed(() => benefitOffer(props.item, locale.value, t))
const rateLine = computed(() => offer.value || (props.item.metering ? meteringText(props.item.metering, t) : ''))
const message = computed(() => [t('activities.shareText', terms.value), rateLine.value,
  offer.value && t('activities.meter.terms')].filter(Boolean).join('\n'))
const supportsImage = typeof ClipboardItem !== 'undefined' && !!navigator.clipboard?.write
const image = ref('')
const failed = ref(false)
const notice = ref('')
const copyError = ref(false)
let picture: Blob | undefined
let sequence = 0

function clear() {
  sequence++
  if (image.value) URL.revokeObjectURL(image.value)
  image.value = ''
  picture = undefined
}
watch([terms, link, rateLine, () => app.siteName], async () => {
  clear()
  failed.value = false
  const current = sequence
  try {
    const blob = await renderPoster({
      site: app.siteName, title: props.item.title, total: terms.value.total + ' Token',
      welcome: t('activities.posterNew', terms.value), tier: t('activities.posterTier', terms.value),
      ends: t('activities.ends', { time: terms.value.end }), scan: t('activities.scan'),
      code: t('activities.code', { code: props.code }), terms: t('activities.posterTerms'),
      theme: props.item.theme, url: link.value, offer: rateLine.value
    })
    if (sequence !== current) return
    picture = blob
    image.value = URL.createObjectURL(blob)
  } catch { if (sequence === current) failed.value = true }
}, { immediate: true })
onBeforeUnmount(clear)

async function copy(mode: 'image' | 'message' | 'link') {
  copyError.value = false
  notice.value = ''
  try {
    if (mode === 'image' && picture) await navigator.clipboard.write([new ClipboardItem({ 'image/png': picture })])
    else await navigator.clipboard.writeText(mode === 'link' ? link.value : message.value + '\n' + link.value)
    notice.value = t('activities.copied')
  } catch {
    copyError.value = true
    notice.value = t('activities.copyFailed')
  }
}
</script>
