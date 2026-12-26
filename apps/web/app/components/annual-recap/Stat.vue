<script setup lang="ts">
defineProps<{ label: string; value: number }>()
</script>

<template>
  <div class="rounded-2xl bg-white/60 px-4 py-3 dark:bg-white/10">
    <dt class="text-default-600 text-sm">{{ label }}</dt>
    <dd class="text-default-900 text-2xl font-bold sm:text-3xl">
      <AnnualRecapNumber :value="value" />
    </dd>
  </div>
</template>
