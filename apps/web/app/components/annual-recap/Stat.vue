<script setup lang="ts">
defineProps<{ label: string; value: number; digits?: number }>()
</script>

<template>
  <div
    class="recap-paper text-foreground rounded-xl px-4 py-2.5 shadow-md odd:-rotate-[0.6deg] even:rotate-[0.6deg]"
  >
    <dt class="text-default-600 text-sm">{{ label }}</dt>
    <dd class="text-2xl font-bold sm:text-3xl">
      <AnnualRecapNumber :value="value" :digits="digits ?? 0" />
    </dd>
  </div>
</template>
