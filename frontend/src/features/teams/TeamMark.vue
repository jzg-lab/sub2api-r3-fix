<script setup lang="ts">
defineProps<{ id: number }>()
</script>
<template>
  <span class="team-mark" :data-color="id % 5" aria-hidden="true">
    <svg viewBox="0 0 40 40" fill="white">
      <path
        d="M6 25.8 19 19a2 2 0 0 1 2 0l13 6.8a1.3 1.3 0 0 1 0 2.3l-13 7a2 2 0 0 1-2 0l-13-7a1.3 1.3 0 0 1 0-2.3Z"
        opacity=".44"
      />
      <path
        d="M6 18.7 19 12a2 2 0 0 1 2 0l13 6.7a1.3 1.3 0 0 1 0 2.3l-13 7a2 2 0 0 1-2 0L6 21a1.3 1.3 0 0 1 0-2.3Z"
        opacity=".7"
      />
      <path
        d="M6 11.5 19 4.6a2 2 0 0 1 2 0l13 6.9a1.3 1.3 0 0 1 0 2.3l-13 7a2 2 0 0 1-2 0l-13-7a1.3 1.3 0 0 1 0-2.3Z"
      />
    </svg>
  </span>
</template>
<style scoped>
.team-mark {
  --from: #5688ff;
  --to: #2e4cd9;
  display: grid;
  place-items: center;
  flex: none;
  width: 3rem;
  height: 3rem;
  border-radius: 29%;
  background: linear-gradient(145deg, var(--from), var(--to));
  box-shadow:
    inset 0 1px 2px #ffffff40,
    inset 0 -2px 3px #0000000d;
}
.team-mark svg {
  width: 74%;
}
[data-color='2'] {
  --from: #2cc1ba;
  --to: #007c89;
}
[data-color='3'] {
  --from: #b08aff;
  --to: #7550db;
}
[data-color='4'] {
  --from: #ffa35a;
  --to: #e26041;
}
[data-color='0'] {
  --from: #6790a8;
  --to: #395475;
}
</style>
