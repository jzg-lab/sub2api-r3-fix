<template>
  <svg class="team-art" viewBox="0 0 245 150" fill="none" aria-hidden="true">
    <ellipse
      cx="123"
      cy="79"
      rx="111"
      ry="49"
      stroke="currentColor"
      stroke-dasharray="4 6"
      transform="rotate(-16 123 79)"
    />
    <ellipse
      cx="123"
      cy="79"
      rx="111"
      ry="49"
      stroke="currentColor"
      stroke-dasharray="4 6"
      transform="rotate(16 123 79)"
    />
    <circle cx="27" cy="120" r="4" fill="#4fbec6" />
    <circle cx="215" cy="39" r="5" fill="#9076f2" />
    <path
      d="M34 22v12m-6-6h12m144 91v12m-6-6h12"
      stroke="#729af2"
      stroke-linecap="round"
      stroke-width="2.4"
    />
    <g
      v-for="(fill, i) in ['#29b7a5', '#9577ed', '#477af0']"
      :key="fill"
      :transform="
        [
          'translate(31 57) rotate(-16 34 39)',
          'translate(145 46) rotate(14 34 39)',
          'translate(85 25) scale(1.1)'
        ][i]
      "
    >
      <rect x="1" y="6" width="68" height="84" rx="12" :fill="fill" opacity=".14" />
      <rect width="68" height="84" rx="12" fill="var(--signal-surface)" :stroke="fill" stroke-opacity=".45" />
      <circle cx="34" cy="32" r="19" :fill="fill" opacity=".16" />
      <circle cx="34" cy="27" r="6.5" :fill="fill" />
      <path d="M22 44a12 10 0 0 1 24 0c-6 6-18 6-24 0" :fill="fill" />
      <rect x="16" y="58" width="36" height="4" rx="2" :fill="fill" opacity=".72" />
      <rect x="23" y="67" width="22" height="3.5" rx="2" :fill="fill" opacity=".32" />
    </g>
  </svg>
</template>
<style scoped>
.team-art {
  width: 14rem;
  max-width: 70%;
  color: #84a9f590;
}
</style>
