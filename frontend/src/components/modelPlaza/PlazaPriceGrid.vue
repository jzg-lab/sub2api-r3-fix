<template>
  <div v-if="tokenMode && rows.length > 1" class="plaza-price-grid tiered">
    <template v-for="(row, i) in rows" :key="i">
      <span class="plaza-tier-label">{{ row.tier_label }}</span>
      <div v-for="field in (['input_price', 'output_price'] as const)" :key="field" class="plaza-price-cell">
        <span>{{ t(`modelPlaza.catalog.${field}`) }}</span>
        <strong>{{ formatPrice(displayPrice(row[field], offer, beforeMultiplier), TOKEN_UNIT, beforeMultiplier ? '$' : '¥') }}</strong>
      </div>
    </template>
  </div>
  <div v-else class="plaza-price-grid" :class="{ 'per-request': !tokenMode }">
    <div v-for="field in fields" :key="field" class="plaza-price-cell">
      <span>{{ t(`modelPlaza.catalog.${field}`) }}</span>
      <strong>{{ formatPrice(displayPrice(rows[0]?.[field], offer, beforeMultiplier), tokenMode ? TOKEN_UNIT : 1, beforeMultiplier ? '$' : '¥') }}</strong>
    </div>
  </div>
</template>
<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { billingMode, displayPrice, formatPrice, priceFields, pricingRows, TOKEN_UNIT, type PlazaOffer } from './plazaPricing'
const props = defineProps<{ offer: PlazaOffer; beforeMultiplier: boolean }>()
const { t } = useI18n()
const tokenMode = computed(() => billingMode(props.offer.model) === 'token')
const fields = computed(() => tokenMode.value ? priceFields : ['per_request_price'] as const)
const rows = computed(() => pricingRows(props.offer.model))
</script>
