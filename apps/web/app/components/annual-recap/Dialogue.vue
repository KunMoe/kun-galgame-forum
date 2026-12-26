<script setup lang="ts">
import { usePreferredReducedMotion } from '@vueuse/core'
import { recapTextParts } from '~/constants/annualRecap'
import { RECAP_SPEAKER, type RecapSpeaker } from '~/constants/annualRecapScene'

const props = defineProps<{ speaker: RecapSpeaker; text: string }>()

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
    class="recap-window group recap-paper text-foreground relative w-full cursor-pointer rounded-2xl border-4 border-white px-5 pt-6 pb-4 text-left shadow-lg sm:px-8 sm:pt-7 sm:pb-5 dark:border-slate-600"
    @click="advance"
  >
    <span
      :class="
        cn(
          'recap-display absolute -top-5 left-5 -skew-x-12 px-5 py-1 text-lg text-white sm:left-8 sm:text-xl',
          RECAP_SPEAKER[speaker].plate
        )
      "
    >
      <span class="block skew-x-12">{{ RECAP_SPEAKER[speaker].name }}</span>
    </span>
    <span class="sr-only">
      {{ parts.map((part) => part.text).join('') }}（点击翻到下一页）
    </span>
    <!-- The unspoken rest keeps its room, so the window never changes height. -->
    <span
      aria-hidden="true"
      class="block min-h-[4.5em] text-base leading-relaxed sm:min-h-[3.2em] sm:text-lg lg:text-xl lg:leading-relaxed"
    >
      <template v-for="(part, i) in visible" :key="i">
        <span :class="part.isShort && 'whitespace-nowrap'"
          ><span
            :class="
              part.isAddress && ['font-bold', RECAP_SPEAKER[speaker].text]
            "
            v-text="part.text" /><span class="invisible" v-text="part.rest"
        /></span>
      </template>
    </span>
    <KunIcon
      name="lucide:chevron-down"
      :class="
        cn(
          'recap-cue absolute right-4 bottom-2 size-6 transition-opacity',
          RECAP_SPEAKER[speaker].text,
          isTyping && 'opacity-0'
        )
      "
    />
  </button>
</template>

<style scoped>
@media (prefers-reduced-motion: no-preference) {
  .recap-cue {
    animation: recap-cue 1.1s ease-in-out infinite;
  }
}

@keyframes recap-cue {
  50% {
    transform: translateY(5px);
  }
}
</style>
