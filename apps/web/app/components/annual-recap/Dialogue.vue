<script setup lang="ts">
import { usePreferredReducedMotion } from '@vueuse/core'
import { recapTextParts } from '~/constants/annualRecap'
import { RECAP_SPEAKER, type RecapSpeaker } from '~/constants/annualRecapScene'

const props = defineProps<{
  speaker: RecapSpeaker
  text: string
  // Nothing to turn to.
  isLast?: boolean
}>()

const { armed, seen } = inject(RECAP_PANEL)!
const { next } = inject(RECAP_STAGE)!
const seed = useRecapSeed()
const motion = usePreferredReducedMotion()

const parts = computed(() => recapTextParts(props.text, seed.value))
const length = computed(() =>
  parts.value.reduce((sum, part) => sum + part.text.length, 0)
)
const shown = ref(Number.POSITIVE_INFINITY)
const isTyping = computed(() => shown.value < length.value)

const visible = computed(() => {
  let left = shown.value
  return parts.value.map((part) => {
    const text = part.text.slice(0, Math.max(0, left))
    left -= part.text.length
    return {
      ...part,
      text,
      rest: part.text.slice(text.length),
      isShort: part.isAddress && part.text.length <= 5
    }
  })
})

const CHAR_MS = 34
const PAUSES: Record<string, number> = {
  '，': 110,
  '。': 230,
  '？': 230,
  '！': 200,
  '…': 120,
  '～': 120
}

let timer: ReturnType<typeof setTimeout> | undefined
const type = () => {
  const plain = parts.value.map((part) => part.text).join('')
  const step = () => {
    if (shown.value >= length.value) {
      return
    }
    shown.value++
    timer = setTimeout(step, CHAR_MS + (PAUSES[plain[shown.value - 1]!] ?? 0))
  }
  clearTimeout(timer)
  shown.value = 0
  timer = setTimeout(step, 620)
}
onMounted(() => {
  watch(
    [seen, () => props.text],
    ([isSeen]) => {
      if (isSeen && armed.value && motion.value !== 'reduce') {
        type()
      }
    },
    { immediate: true }
  )
})
onBeforeUnmount(() => clearTimeout(timer))

const advance = () => {
  if (isTyping.value) {
    clearTimeout(timer)
    shown.value = Number.POSITIVE_INFINITY
    return
  }
  next()
}
</script>

<template>
  <button
    type="button"
    class="recap-window recap-card group w-full cursor-pointer"
    @click="advance"
  >
    <span
      class="recap-plate recap-display absolute left-3 px-5 py-1 text-lg sm:left-6 sm:text-xl"
    >
      {{ RECAP_SPEAKER[speaker].name }}
    </span>
    <span class="sr-only">
      {{ parts.map((part) => part.text).join('')
      }}{{ isLast ? '' : '（点击翻到下一页）' }}
    </span>
    <!-- The unspoken rest keeps its room, so the window never changes height. -->
    <span
      aria-hidden="true"
      class="block min-h-21 text-base leading-7 sm:min-h-16 sm:text-lg sm:leading-8 lg:text-xl lg:leading-8"
    >
      <template v-for="(part, i) in visible" :key="i">
        <span :class="part.isShort && 'whitespace-nowrap'"
          ><span
            :class="part.isAddress && 'font-bold text-(--recap-accent)'"
            v-text="part.text" /><span class="invisible" v-text="part.rest"
        /></span>
      </template>
      <!-- The waiting mark never lands on the last words. -->
      <span v-if="!isLast" class="inline-block w-6 sm:hidden" />
    </span>
    <KunIcon
      v-if="!isLast"
      :name="RECAP_SPEAKER[speaker].cue"
      :class="
        cn(
          'recap-cue absolute right-3 bottom-1.5 size-6 text-(--recap-accent) transition-opacity',
          isTyping && 'opacity-0'
        )
      "
    />
  </button>
</template>

<style scoped>
.recap-window {
  --recap-rule: 1.75rem;
  --recap-rule-top: 1.15rem;
  padding: 1.5rem 1.25rem 1rem;
}

@media (min-width: 640px) {
  .recap-window {
    --recap-rule: 2rem;
    --recap-rule-top: 1.35rem;
    padding: 1.75rem 2rem 1.25rem;
  }
}

.recap-card.recap-window:hover {
  translate: none;
}

/* The frames of these two take their width out of the window's own padding. */
[data-recap-paper='kohaku'] .recap-window,
[data-recap-paper='shirohana'] .recap-window {
  padding: 0.9rem 0.6rem 0.3rem;
}

@media (min-width: 640px) {
  [data-recap-paper='kohaku'] .recap-window,
  [data-recap-paper='shirohana'] .recap-window {
    padding: 1.1rem 1.25rem 0.5rem;
  }
}

.recap-plate {
  top: -1.35rem;
  background: var(--recap-deep);
  color: var(--recap-tag-ink);
}

[data-recap-paper='kun'] .recap-plate {
  clip-path: polygon(0.7em 0, 100% 0, calc(100% - 0.7em) 100%, 0 100%);
}

[data-recap-paper='ren'] .recap-plate {
  rotate: -2deg;
  box-shadow: 3px 3px 0 rgb(43 43 72 / 0.3);
}

[data-recap-paper='kohaku'] .recap-plate {
  top: -2rem;
  border: 2px solid #fdf5e4;
  outline: 2px solid var(--recap-deep);
}

[data-recap-paper='shirohana'] .recap-plate {
  top: -2rem;
  border: 2px dashed rgb(255 255 255 / 0.9);
  border-radius: 999px;
  box-shadow: 0 0 0 4px var(--recap-deep);
}

@media (prefers-reduced-motion: no-preference) {
  .recap-cue {
    animation: recap-cue 1.1s ease-in-out infinite;
  }
}

@keyframes recap-cue {
  50% {
    transform: translateY(-6px);
  }
}
</style>
