<template>
  <BaseDialog :show="show" :title="plan ? t('payment.admin.editPlan') : t('admin.groups.subscription.createTemplate')" width="wide" :show-close-button="!saving" :close-on-escape="!saving" @close="!saving && emit('close')">
    <form id="plan-form" @submit.prevent="handleSavePlan" class="space-y-4">
      <label class="block">
        <span class="input-label">{{ t('admin.groups.form.name') }}</span>
        <input v-model.trim="planForm.name" name="name" type="text" maxlength="100" class="input" required />
      </label>
      <label v-if="!plan && canSell" class="flex items-center gap-2 text-sm">
        <input v-model="sell" name="sell" type="checkbox" />{{ t('admin.groups.subscription.listForSale') }}
      </label>
      <label v-if="!plan && sell && groupOptions.length" class="flex items-center gap-2 text-sm">
        <input v-model="reuse" name="reuse" type="checkbox" />{{ t('admin.groups.subscription.reuse') }}
      </label>
      <div v-if="usesExisting">
        <p v-if="!plan && reuse" class="mb-2 text-sm text-gray-600 dark:text-gray-300">{{ t('admin.groups.subscription.reuseHint') }}</p>
        <label class="input-label">{{ t('admin.groups.subscription.quotaTemplate') }}</label>
        <Select v-model="planForm.group_id" :options="groupOptions" :placeholder="t('admin.groups.subscription.selectTemplate')" class="w-full" />
      </div>
      <div v-else class="grid gap-3 sm:grid-cols-3">
        <label v-for="(label, field) in limitLabels" :key="field">
          <span class="input-label">{{ t(label) }}</span>
          <input v-model.number="limits[field]" :name="field" type="number" min="0.00000001" step="any" class="input" :placeholder="t('payment.admin.unlimited')" />
        </label>
      </div>
      <!-- Group Info Preview -->
      <div v-if="usesExisting && selectedGroupInfo" class="rounded-lg border border-gray-200 bg-gray-50 p-3 dark:border-dark-600 dark:bg-dark-800">
        <div class="grid grid-cols-2 gap-2 text-xs">
          <div><span class="text-gray-500">{{ t('payment.admin.dailyLimit') }}:</span> <span class="ml-1 font-medium text-gray-700 dark:text-gray-300">{{ selectedGroupInfo.daily_limit_usd != null ? '$' + selectedGroupInfo.daily_limit_usd : t('payment.admin.unlimited') }}</span></div>
          <div><span class="text-gray-500">{{ t('payment.admin.weeklyLimit') }}:</span> <span class="ml-1 font-medium text-gray-700 dark:text-gray-300">{{ selectedGroupInfo.weekly_limit_usd != null ? '$' + selectedGroupInfo.weekly_limit_usd : t('payment.admin.unlimited') }}</span></div>
          <div><span class="text-gray-500">{{ t('payment.admin.monthlyLimit') }}:</span> <span class="ml-1 font-medium text-gray-700 dark:text-gray-300">{{ selectedGroupInfo.monthly_limit_usd != null ? '$' + selectedGroupInfo.monthly_limit_usd : t('payment.admin.unlimited') }}</span></div>
        </div>
      </div>

      <label class="block"><span class="input-label">{{ t('admin.groups.form.description') }}</span><textarea v-model="planForm.description" rows="2" class="input"></textarea></label>
      <template v-if="sell || plan">
        <div class="grid grid-cols-2 gap-4">
          <div>
            <label class="input-label">{{ t('payment.admin.price') }} <span class="text-red-500">*</span></label>
            <input name="price" v-model.number="planForm.price" type="number" step="0.01" min="0.01" class="input" required />
            <p v-if="subscriptionCnyPreview" class="mt-1 text-xs font-medium text-primary-600 dark:text-primary-400">
              {{ t('payment.admin.subscriptionCnyPayPreview', { amount: subscriptionCnyPreview.amount }) }}
              <span v-if="subscriptionCnyPreview.feeRate > 0">
                {{ t('payment.admin.subscriptionCnyPayPreviewWithFee', { feeRate: subscriptionCnyPreview.feeRate, total: subscriptionCnyPreview.total }) }}
              </span>
            </p>
          </div>
          <div><label class="input-label">{{ t('payment.admin.originalPrice') }}</label><input v-model.number="planForm.original_price" type="number" step="0.01" min="0" class="input" /></div>
        </div>
        <div class="grid grid-cols-2 gap-4">
          <div><label class="input-label">{{ t('payment.admin.validity') }} <span class="text-red-500">*</span></label><input v-model.number="planForm.validity_days" type="number" min="1" class="input" required /></div>
          <div><label class="input-label">{{ t('payment.admin.validityUnit') }} <span class="text-red-500">*</span></label><Select v-model="planForm.validity_unit" :options="validityUnitOptions" /></div>
        </div>
        <div class="grid grid-cols-2 gap-4">
          <div><label class="input-label">{{ t('payment.admin.sortOrder') }}</label><input v-model.number="planForm.sort_order" type="number" min="0" class="input" /></div>
          <div>
            <label class="input-label">{{ t('payment.admin.currency') }}</label>
            <input v-model="planForm.currency" type="text" maxlength="3" class="input uppercase" :placeholder="t('payment.admin.currencyPlaceholder')" />
            <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ t('payment.admin.currencyHint') }}</p>
          </div>
        </div>
        <div>
          <label class="input-label">{{ t('payment.admin.features') }}</label>
          <textarea v-model="planFeaturesText" rows="3" class="input" :placeholder="t('payment.admin.featuresPlaceholder')"></textarea>
          <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ t('payment.admin.featuresHint') }}</p>
        </div>
        <div v-if="plan" class="flex items-center gap-3">
          <label class="text-sm text-gray-700 dark:text-gray-300">{{ t('payment.admin.forSale') }}</label>
          <button
            type="button"
            :class="[
              'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2',
              planForm.for_sale ? 'bg-primary-500' : 'bg-gray-300 dark:bg-dark-600'
            ]"
            @click="planForm.for_sale = !planForm.for_sale"
          >
            <span :class="[
              'pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out',
              planForm.for_sale ? 'translate-x-5' : 'translate-x-0'
            ]" />
          </button>
        </div>
      </template>
    </form>
    <template #footer>
      <div class="flex justify-end gap-3">
        <button type="button" :disabled="saving" @click="emit('close')" class="btn btn-secondary">{{ t('common.cancel') }}</button>
        <button type="submit" form="plan-form" :disabled="saving" class="btn btn-primary">{{ saving ? t('common.saving') : t('common.save') }}</button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { adminAPI } from '@/api/admin'
import { adminPaymentAPI } from '@/api/admin/payment'
import type { AdminPaymentConfig } from '@/api/admin/payment'
import { extractApiErrorMessage } from '@/utils/apiError'
import { formatPaymentAmount } from '@/components/payment/currency'
import type { SubscriptionPlan } from '@/types/payment'
import type { AdminGroup } from '@/types'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Select from '@/components/common/Select.vue'

const props = withDefaults(defineProps<{
  show: boolean
  plan: SubscriptionPlan | null
  groups: AdminGroup[]
  startForSale?: boolean
  canSell?: boolean
  paymentConfig?: AdminPaymentConfig | null
}>(), { startForSale: true, canSell: true })

const emit = defineEmits<{
  close: []
  saved: []
}>()

const { t } = useI18n()
const appStore = useAppStore()

const sell = ref(props.startForSale && props.canSell)
const reuse = ref(false)
const usesExisting = computed(() => !!props.plan || (sell.value && reuse.value))
const limitLabels = {
  daily_limit_usd: 'admin.groups.subscription.dailyLimit',
  weekly_limit_usd: 'admin.groups.subscription.weeklyLimit',
  monthly_limit_usd: 'admin.groups.subscription.monthlyLimit',
}
const limits = reactive({ daily_limit_usd: '' as number | '', weekly_limit_usd: '' as number | '', monthly_limit_usd: '' as number | '' })
const saving = ref(false)
const planForm = reactive({ name: '', group_id: null as number | null, description: '', price: 0, original_price: 0, currency: '', validity_days: 30, validity_unit: 'days', sort_order: 0, for_sale: true })
const planFeaturesText = ref('')

const validityUnitOptions = computed(() => [
  { value: 'days', label: t('payment.admin.days') },
  { value: 'weeks', label: t('payment.admin.weeks') },
  { value: 'months', label: t('payment.admin.months') },
])

const groupOptions = computed(() =>
  props.groups
    .filter(g => g.platform === 'subscription' && (g.status === 'active' || g.id === props.plan?.group_id))
    .map(g => ({
      value: g.id,
      label: g.name,
    })),
)

const selectedGroupInfo = computed(() => {
  if (!planForm.group_id) return null
  return props.groups.find(g => g.id === planForm.group_id) || null
})

function roundCnyAmount(value: number): number {
  return Math.round(value * 100) / 100
}

function ceilCnyAmount(value: number): number {
  return Math.ceil(value * 100) / 100
}

const subscriptionCnyPreview = computed(() => {
  const price = Number(planForm.price) || 0
  const rate = Number(props.paymentConfig?.subscription_usd_to_cny_rate) || 0
  if (price <= 0 || rate <= 0) return null

  const amount = roundCnyAmount(price * rate)
  const feeRate = Number(props.paymentConfig?.recharge_fee_rate) || 0
  const fee = feeRate > 0 ? ceilCnyAmount((amount * feeRate) / 100) : 0
  const total = feeRate > 0 ? roundCnyAmount(amount + fee) : amount

  return {
    amount: formatPaymentAmount(amount, 'CNY'),
    feeRate,
    total: formatPaymentAmount(total, 'CNY'),
  }
})

// Reset form when dialog opens
watch(() => props.show, (visible) => {
  if (!visible) return
  sell.value = props.startForSale && props.canSell
  reuse.value = false
  Object.assign(limits, { daily_limit_usd: '', weekly_limit_usd: '', monthly_limit_usd: '' })
  if (props.plan) {
    Object.assign(planForm, { name: props.plan.name, group_id: props.plan.group_id, description: props.plan.description, price: props.plan.price, original_price: props.plan.original_price || 0, currency: props.plan.currency || '', validity_days: props.plan.validity_days, validity_unit: props.plan.validity_unit || 'days', sort_order: props.plan.sort_order || 0, for_sale: props.plan.for_sale })
    planFeaturesText.value = (props.plan.features || []).join('\n')
  } else {
    Object.assign(planForm, { name: '', group_id: null, description: '', price: 0, original_price: 0, currency: '', validity_days: 30, validity_unit: 'days', sort_order: 0, for_sale: true })
    planFeaturesText.value = ''
  }
}, { immediate: true })

/** Build request payload with snake_case keys matching backend JSON tags */
function buildPlanPayload() {
  const features = planFeaturesText.value.split('\n').map(f => f.trim()).filter(Boolean).join('\n')
  return {
    name: planForm.name,
    group_id: planForm.group_id,
    description: planForm.description,
    price: planForm.price,
    original_price: planForm.original_price || 0,
    currency: planForm.currency.trim().toUpperCase(),
    validity_days: planForm.validity_days,
    validity_unit: planForm.validity_unit,
    sort_order: planForm.sort_order,
    for_sale: planForm.for_sale,
    features,
  }
}

async function handleSavePlan() {
  if (saving.value || !planForm.name.trim()) return
  if (usesExisting.value && !planForm.group_id) {
    appStore.showError(t('payment.admin.groupRequired'))
    return
  }
  if ((sell.value || props.plan) && !(planForm.price > 0)) {
    appStore.showError(t('payment.admin.priceRequired'))
    return
  }
  if ((sell.value || props.plan) && !(planForm.validity_days >= 1)) {
    appStore.showError(t('payment.admin.validityRequired'))
    return
  }
  saving.value = true
  try {
    const data = buildPlanPayload()
    if (props.plan) { await adminPaymentAPI.updatePlan(props.plan.id, data) }
    else {
      const allowance = {
        daily_limit_usd: limits.daily_limit_usd === '' ? null : limits.daily_limit_usd,
        weekly_limit_usd: limits.weekly_limit_usd === '' ? null : limits.weekly_limit_usd,
        monthly_limit_usd: limits.monthly_limit_usd === '' ? null : limits.monthly_limit_usd,
      }
      if (sell.value) {
        await adminPaymentAPI.createPlan(usesExisting.value ? data : { ...data, group_id: undefined, allowance })
      } else {
        await adminAPI.groups.create({ name: planForm.name, description: planForm.description, platform: 'subscription', subscription_type: 'subscription', ...allowance })
      }
    }
    appStore.showSuccess(t('common.saved'))
    emit('close')
    emit('saved')
  } catch (err: unknown) { appStore.showError(extractApiErrorMessage(err, t('common.error'))) }
  finally { saving.value = false }
}
</script>
