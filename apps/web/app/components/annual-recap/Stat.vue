<script setup lang="ts">
defineProps<{
  label: string
  value: number
  digits?: number
  // Circled in red pencil.
  isMarked?: boolean
}>()
</script>

<template>
  <div
    class="recap-card px-3 py-2 odd:-rotate-[0.7deg] even:rotate-[0.7deg] md:px-4"
  >
    <dt class="text-default-600 text-sm">{{ label }}</dt>
    <dd class="recap-display text-2xl text-(--recap-accent) sm:text-3xl">
      <span
        class="text-(--recap-accent)"
        :class="isMarked && 'recap-marked mt-1'"
      >
        <AnnualRecapNumber :value="value" :digits="digits ?? 0" />
      </span>
    </dd>
  </div>
</template>
