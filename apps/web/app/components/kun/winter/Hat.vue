<script setup lang="ts">
withDefaults(defineProps<{ className?: string }>(), { className: '' })

const { isWinter } = useWinterTheme()
</script>

<template>
  <img
    v-if="isWinter"
    src="/winter/santa-hat.svg"
    alt=""
    :class="
      cn(
        'pointer-events-none absolute -top-3 -left-3 z-10 w-9 max-w-none -rotate-24 select-none',
        className
      )
    "
  />
</template>
