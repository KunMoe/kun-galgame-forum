<script setup lang="ts">
import {
  RECAP_SCENE,
  type RecapSceneName,
  type RecapSpeaker
} from '~/constants/annualRecapScene'

const props = withDefaults(
  defineProps<{
    name: RecapSceneName
    speaker: RecapSpeaker
    figure: string
    figureAlt: string
    line: string
    // The painting, when it is not the one named after the page.
    backdrop?: string
    // Which side the figure stands on.
    side?: 'left' | 'right'
    // Pages with a long list give it the room on a phone.
    isDense?: boolean
    // Pages whose cards reach further down a phone get a shorter figure, or the
    // cards cover her face.
    isTall?: boolean
    figureClass?: string
    // Nothing follows the line.
    isLast?: boolean
  }>(),
  {
    backdrop: undefined,
    figureClass: '',
    side: 'left',
    isDense: false,
    isTall: false,
    isLast: false
  }
)

const { armed, seen } = useRecapPage(props.name)

const scene = computed(() => RECAP_SCENE[props.name])
const isLeft = computed(() => props.side === 'left')
</script>

<template>
  <section
    :aria-label="scene.title"
    :data-seen="seen || undefined"
    :data-armed="armed || undefined"
    :data-recap-paper="speaker"
    class="recap-scene absolute inset-0 overflow-hidden"
  >
    <img
      :src="`/annual-recap/scene/${backdrop ?? name}.webp`"
      alt=""
      draggable="false"
      class="recap-backdrop absolute inset-0 size-full object-cover select-none"
    />

    <p
      aria-hidden="true"
      :class="
        cn(
          'recap-display recap-outline pointer-events-none absolute top-[7dvh] text-[15vw] leading-none whitespace-nowrap select-none md:top-auto md:bottom-[25dvh] md:text-[9vw]',
          isLeft ? 'right-[2vw] md:right-[8vw]' : 'left-[2vw] md:left-[5vw]'
        )
      "
    >
      {{ scene.english }}
    </p>

    <img
      :src="`/annual-recap/figure/${figure}.webp`"
      :alt="figureAlt"
      draggable="false"
      :class="
        cn(
          'recap-figure pointer-events-none absolute bottom-[8rem] w-auto max-w-none object-contain object-bottom select-none md:bottom-0 md:h-[93dvh]',
          isLeft
            ? 'left-[-4vw] md:left-[4vw] lg:left-[7vw]'
            : 'right-[-4vw] md:right-[4vw] lg:right-[9vw]',
          isTall ? 'h-[33dvh]' : 'h-[44dvh]',
          isDense && 'max-md:hidden',
          figureClass
        )
      "
    />

    <!-- A paper strip hung from the top edge, read downwards. -->
    <h2
      :class="
        cn(
          'recap-strip recap-display absolute top-0 z-10 hidden px-4 pt-20 pb-9 md:block',
          isLeft ? 'right-[7vw]' : 'left-[5vw]'
        )
      "
    >
      <span
        class="block text-4xl tracking-[0.18em] [writing-mode:vertical-rl] lg:text-5xl"
      >
        {{ scene.title }}
      </span>
    </h2>

    <div
      :class="
        cn(
          'recap-board absolute inset-x-4 top-16 bottom-[11.5rem] overflow-y-auto overscroll-contain md:top-[9dvh] md:bottom-[27dvh]',
          isLeft
            ? 'md:right-[calc(7vw+7.5rem)] md:left-[46vw]'
            : 'md:right-[46vw] md:left-[calc(5vw+7.5rem)]'
        )
      "
    >
      <div class="flex min-h-full flex-col gap-3 md:justify-center md:gap-4">
        <h2
          aria-hidden="true"
          class="recap-tag recap-display self-start text-xl tracking-widest md:hidden"
        >
          {{ scene.title }}
        </h2>
        <slot />
      </div>
    </div>

    <div
      :class="
        cn(
          'recap-talk absolute inset-x-3 bottom-4 z-10 md:bottom-[5dvh]',
          isLeft
            ? 'md:right-[7vw] md:left-[5vw] lg:left-[12vw]'
            : 'md:right-[7vw] md:left-[5vw] lg:right-[14vw]'
        )
      "
    >
      <AnnualRecapDialogue :speaker="speaker" :text="line" :is-last="isLast" />
    </div>
  </section>
</template>

<style scoped>
.recap-outline {
  color: transparent;
  -webkit-text-stroke: 2px rgb(255 255 255 / 0.75);
}

.recap-strip {
  background: var(--recap-deep);
  clip-path: polygon(0 0, 100% 0, 100% 100%, 50% calc(100% - 1.1rem), 0 100%);
}

.recap-strip * {
  color: var(--recap-tag-ink);
}

.recap-board {
  scrollbar-width: none;
}

@media (prefers-reduced-motion: no-preference) {
  .recap-backdrop {
    scale: 1.06;
    transition: scale 9s ease-out;
  }

  .recap-scene[data-seen] .recap-backdrop {
    scale: 1;
  }

  .recap-scene[data-armed]
    :is(.recap-figure, .recap-outline, .recap-strip, .recap-talk),
  .recap-scene[data-armed] :deep(.recap-rise) {
    transition:
      opacity 0.6s ease-out,
      translate 0.75s cubic-bezier(0.2, 0.9, 0.25, 1);
    transition-delay: calc(0.28s + var(--i, 0) * 90ms);
  }

  .recap-scene[data-armed]:not([data-seen]) .recap-figure {
    opacity: 0;
    translate: 0 8%;
  }

  .recap-scene[data-armed]:not([data-seen]) .recap-outline {
    opacity: 0;
    translate: 14vw 0;
  }

  .recap-scene[data-armed]:not([data-seen]) .recap-strip {
    background: var(--recap-deep);
    translate: 0 -100%;
  }

  .recap-scene[data-armed]:not([data-seen]) .recap-talk {
    opacity: 0;
    translate: 0 40%;
  }

  .recap-scene[data-armed]:not([data-seen]) :deep(.recap-rise) {
    opacity: 0;
    translate: 0 1.75rem;
  }
}
</style>
