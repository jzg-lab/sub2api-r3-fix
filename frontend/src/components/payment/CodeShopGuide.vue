<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useCodeShop } from './useCodeShop'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'

defineProps<{ disabled?: boolean }>()
const { t } = useI18n()
const shop = useCodeShop()
const open = ref(false)
watch(() => shop.value?.url, () => { open.value = false }, { flush: 'sync' })
</script>

<template>
  <section v-if="shop" class="shop-guide" aria-labelledby="code-shop-heading">
    <div class="flex items-center gap-3">
      <span class="grid h-11 w-11 shrink-0 place-items-center rounded-xl bg-violet-100 text-violet-700 dark:bg-violet-400/15 dark:text-violet-300">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round" stroke-linecap="round" class="h-6 w-6" aria-hidden="true">
          <path d="M4 7h16l1 14H3L4 7Zm4 2V6a4 4 0 0 1 8 0v3" />
        </svg>
      </span>
      <div>
        <h2 id="code-shop-heading" class="font-semibold text-gray-900 dark:text-gray-100">{{ t('payment.channels.needCode') }}</h2>
        <p class="mt-1 text-xs leading-5 text-gray-600 dark:text-gray-300 sm:text-sm">{{ t('payment.channels.shopHint') }}</p>
      </div>
    </div>
    <div class="flex shrink-0 flex-wrap items-center justify-between gap-3 sm:gap-4">
      <button type="button" data-testid="open-code-shop" :disabled="disabled" aria-haspopup="dialog" @click="open = true"
        :class="shop.hide_open_button ? 'btn btn-primary flex-1' : 'lg:btn lg:btn-primary max-lg:py-2.5 max-lg:text-gray-700 max-lg:dark:text-gray-200'"
        class="inline-flex items-center gap-2 whitespace-nowrap text-sm font-medium">
        <span :class="{ 'hidden lg:inline': !shop.hide_open_button }">{{ t('payment.channels.buy') }}</span>
        <span v-if="!shop.hide_open_button" class="lg:hidden">{{ t('payment.channels.openHere') }}</span>
        <Icon name="arrowRight" size="sm" aria-hidden="true" />
      </button>
      <a v-if="!shop.hide_open_button" :href="shop.url" target="_blank" rel="noopener noreferrer"
        class="inline-flex items-center gap-1 whitespace-nowrap text-sm font-medium max-lg:btn max-lg:btn-primary max-lg:order-first max-lg:flex-1 lg:text-gray-700 lg:hover:underline lg:dark:text-gray-200">
        <span class="lg:hidden">{{ t('payment.channels.buy') }}</span>
        <span class="hidden lg:inline">{{ t('customPage.openInNewTab') }}</span>
        <Icon name="externalLink" size="sm" aria-hidden="true" />
      </a>
    </div>
    <BaseDialog :show="open" width="full" :title="t('payment.channels.buy')" @close="open = false">
      <iframe v-if="open" :title="shop.label" :src="shop.url" referrerpolicy="no-referrer"
        class="block h-[min(68dvh,760px)] w-full rounded-lg border-0 bg-white" />
      <template #footer>
        <a v-if="!shop.hide_open_button" :href="shop.url" target="_blank" rel="noopener noreferrer"
          class="mr-auto inline-flex items-center gap-1 text-sm font-medium text-gray-700 hover:underline dark:text-gray-200">
          {{ t('customPage.openInNewTab') }} <Icon name="externalLink" size="sm" aria-hidden="true" />
        </a>
        <button type="button" class="btn btn-primary" @click="open = false">{{ t('payment.channels.returnToRedeem') }}</button>
      </template>
    </BaseDialog>
  </section>
</template>

<style scoped>
.shop-guide {
  @apply flex flex-col justify-between gap-4 rounded-xl border border-violet-200 bg-violet-50 p-4 dark:border-violet-400/20 dark:bg-violet-400/[.07] sm:p-5 lg:flex-row lg:items-center;
}
</style>
