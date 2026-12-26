<script setup lang="ts">
import {
  TransitionPresets,
  usePreferredReducedMotion,
  useTransition
} from '@vueuse/core'

const props = withDefaults(defineProps<{ value: number; digits?: number }>(), {
  digits: 0
})

const { armed, seen } = inject(RECAP_PANEL, {
  armed: ref(false),
  seen: ref(true)
})
const motion = usePreferredReducedMotion()

// The server and a reader without motion get the number itself.
const target = computed(() =>
  armed.value && !seen.value && motion.value !== 'reduce' ? 0 : props.value
)
const shown = useTransition(target, {
  duration: 1100,
  transition: TransitionPresets.easeOutCubic,
  disabled: computed(() => !seen.value || motion.value === 'reduce')
})

const text = computed(() =>
  shown.value.toLocaleString('en-US', {
    minimumFractionDigits: props.digits,
    maximumFractionDigits: props.digits
  })
)
</script>

<template>
  <span class="tabular-nums">
    <span aria-hidden="true">{{ text }}</span>
    <span class="sr-only">{{ value.toFixed(digits) }}</span>
  </span>
</template>
