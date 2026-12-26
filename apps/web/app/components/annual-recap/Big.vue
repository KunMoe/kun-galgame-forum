<script setup lang="ts">
withDefaults(
  defineProps<{
    label?: string
    value: number
    unit?: string
    digits?: number
  }>(),
  { label: '', unit: '', digits: 0 }
)
</script>

<template>
  <p class="recap-rise" style="--i: 1">
    <span
      v-if="label"
      class="recap-paper text-foreground inline-block -rotate-1 rounded-md px-3 py-1 text-base font-semibold md:text-lg"
    >
      {{ label }}
    </span>
    <span
      class="recap-display recap-sticker block text-6xl leading-tight md:text-8xl"
    >
      <AnnualRecapNumber :value="value" :digits="digits" />
      <span v-if="unit" class="ml-2 text-2xl md:text-4xl">{{ unit }}</span>
    </span>
  </p>
</template>
