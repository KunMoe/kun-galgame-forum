<script setup lang="ts">
import { useIntersectionObserver } from '@vueuse/core'

const props = withDefaults(
  defineProps<{
    name: string
    tone: 'primary' | 'secondary' | 'success' | 'warning' | 'danger' | 'info'
    mascot: string
    mascotAlt: string
    mascotClass?: string
    reverse?: boolean
    // The first panel: its picture is the page's largest paint.
    eager?: boolean
  }>(),
  { mascotClass: '', reverse: false, eager: false }
)

const tones = {
  primary: { panel: 'bg-primary-100', disc: 'bg-primary-200' },
  secondary: { panel: 'bg-secondary-100', disc: 'bg-secondary-200' },
  success: { panel: 'bg-success-50', disc: 'bg-success-100' },
  warning: { panel: 'bg-warning-100', disc: 'bg-warning-200' },
  danger: { panel: 'bg-danger-100', disc: 'bg-danger-200' },
  info: { panel: 'bg-info-50', disc: 'bg-info-100' }
}

const root = ref<HTMLElement | null>(null)
const armed = ref(false)
const seen = ref(false)
provide(RECAP_PANEL, { armed, seen })

onMounted(() => {
  // A panel already on screen keeps what the server drew; hiding it to animate
  // it back in would blink.
  const top = root.value?.getBoundingClientRect().top ?? 0
  if (top < window.innerHeight * 0.6) {
    seen.value = true
    return
  }
  armed.value = true
  const { stop } = useIntersectionObserver(
    root,
    ([entry]) => {
      if (entry?.isIntersecting) {
        seen.value = true
        stop()
      }
    },
    { threshold: 0.35 }
  )
})
</script>

<template>
  <section
    ref="root"
    :data-recap-panel="props.name"
    :data-armed="armed || undefined"
    :data-seen="seen || undefined"
    :class="
      cn(
        'recap-panel relative flex min-h-dvh snap-start items-center justify-center overflow-hidden px-6 py-16 sm:px-10',
        tones[tone].panel
      )
    "
  >
    <div
      aria-hidden="true"
      :class="
        cn(
          'absolute top-1/2 size-[130vmin] -translate-y-1/2 rounded-full',
          tones[tone].disc,
          reverse ? '-right-[45vmin]' : '-left-[45vmin]'
        )
      "
    />

    <div
      :class="
        cn(
          'relative mx-auto flex w-full max-w-5xl flex-col items-center gap-6 md:gap-14',
          reverse ? 'md:flex-row-reverse' : 'md:flex-row'
        )
      "
    >
      <div class="recap-rise flex w-full shrink-0 justify-center md:w-5/12">
        <img
          :src="`/annual-recap/${mascot}.webp`"
          :alt="mascotAlt"
          :loading="eager ? 'eager' : 'lazy'"
          :fetchpriority="eager ? 'high' : 'auto'"
          draggable="false"
          :class="cn('recap-float', mascotClass)"
          class="h-[27dvh] w-auto max-w-full object-contain select-none md:h-auto md:max-h-[62dvh]"
        />
      </div>
      <div
        class="text-default-800 w-full min-w-0 flex-1 space-y-5 text-center text-balance md:space-y-6 md:text-left"
      >
        <slot />
      </div>
    </div>
  </section>
</template>

<style scoped>
.recap-panel :deep(.recap-rise) {
  transition:
    opacity 0.7s ease-out,
    translate 0.7s cubic-bezier(0.22, 1, 0.36, 1);
  transition-delay: calc(var(--i, 0) * 110ms);
}

@media (prefers-reduced-motion: no-preference) {
  .recap-panel[data-armed]:not([data-seen]) :deep(.recap-rise) {
    opacity: 0;
    translate: 0 1.75rem;
  }

  .recap-float {
    animation: recap-float 4.5s ease-in-out infinite;
  }
}

@media (prefers-reduced-motion: no-preference) {
  .recap-rattle {
    animation: recap-rattle 0.18s linear infinite;
  }
}

@keyframes recap-rattle {
  25% {
    transform: translateX(-5px) rotate(-1.5deg);
  }

  75% {
    transform: translateX(5px) rotate(1.5deg);
  }
}

@keyframes recap-float {
  50% {
    transform: translateY(-10px) rotate(0.8deg);
  }
}
</style>
