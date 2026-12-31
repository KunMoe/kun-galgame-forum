<script setup lang="ts">
import type { AnnualRecap } from '#shared/utils/api/schemas'
import { recapCountedText } from '~/constants/annualRecap'

const props = defineProps<{ recap: AnnualRecap; ownerName: string }>()

const counted = computed(() =>
  props.recap.site_report
    ? recapCountedText(props.recap.site_report.counted_at, props.recap.year)
    : ''
)

const { isOwner, music, next } = inject(RECAP_STAGE)!
const isMusicOn = music.isOn
const { armed, seen } = useRecapPage('opening')
</script>

<template>
  <section
    aria-label="封面"
    :data-seen="seen || undefined"
    :data-armed="armed || undefined"
    class="recap-cover absolute inset-0 overflow-hidden"
  >
    <img
      src="/annual-recap/scene/opening.webp"
      alt=""
      fetchpriority="high"
      draggable="false"
      class="absolute inset-0 size-full object-cover select-none"
    />

    <img
      src="/annual-recap/figure/cover.webp"
      alt="鲲叉着腰，笑着伸出手指"
      fetchpriority="high"
      draggable="false"
      class="recap-cover-figure pointer-events-none absolute right-[-26vw] bottom-0 h-[58dvh] w-auto max-w-none object-contain object-bottom select-none md:right-[1vw] md:h-[98dvh]"
    />

    <div
      class="absolute inset-x-5 top-[9dvh] flex flex-col items-start md:top-[12dvh] md:left-[7vw] md:w-[44vw]"
    >
      <h1 class="sr-only">{{ ownerName }} 的 {{ recap.year }} 年终总结</h1>
      <div class="relative w-[78vw] max-w-xl md:w-full">
        <img
          src="/annual-recap/cover/logo.webp"
          alt=""
          draggable="false"
          class="w-full select-none"
        />
        <img
          src="/annual-recap/cover/envelope.webp"
          alt=""
          draggable="false"
          class="recap-cover-float absolute -top-[10%] -right-[26%] w-[36%] select-none"
        />
      </div>
      <img
        src="/annual-recap/cover/tagline.webp"
        alt=""
        draggable="false"
        class="mt-4 w-[70vw] max-w-lg select-none md:w-[88%]"
      />

      <p
        class="recap-display mt-7 max-w-full -rotate-1 bg-white px-5 py-2 text-xl text-slate-800 shadow-md md:text-3xl"
      >
        <span class="text-sm md:text-lg"
          >{{ isOwner ? '致' : '偷看' }}&nbsp;</span
        >
        <span class="font-sans font-black break-words">{{ ownerName }}</span>
        <span v-if="!isOwner" class="text-sm md:text-lg">的一年</span>
      </p>

      <p
        v-if="counted"
        class="mt-2 bg-white/85 px-3 py-0.5 text-xs text-slate-600 md:text-sm"
      >
        {{ counted }}
      </p>

      <!-- The title menu of a visual novel. -->
      <nav aria-label="开始" class="mt-6 flex flex-col items-start gap-2.5">
        <button
          type="button"
          class="recap-menu recap-display text-2xl md:text-3xl"
          @click="next"
        >
          从头开始
        </button>
        <NuxtLink
          :to="`/annual-recap/ranking/${recap.year}`"
          class="recap-menu recap-display text-lg md:text-xl"
        >
          排行榜
        </NuxtLink>
        <NuxtLink to="/" class="recap-menu recap-display text-lg md:text-xl">
          回论坛
        </NuxtLink>
        <button
          type="button"
          class="recap-menu recap-display text-lg md:text-xl"
          :aria-pressed="isMusicOn"
          @click="music.toggle"
        >
          BGM {{ isMusicOn ? '开' : '关' }}
        </button>
      </nav>
    </div>

    <img
      src="/annual-recap/cover/whale.webp"
      alt=""
      draggable="false"
      class="recap-cover-float recap-cover-slow pointer-events-none absolute bottom-[3dvh] left-[24vw] w-36 select-none max-md:hidden lg:w-56"
    />
  </section>
</template>

<style scoped>
.recap-menu {
  position: relative;
  cursor: pointer;
  background: rgb(255 255 255 / 0.88);
  padding: 0.35em 2.2em 0.35em 1.1em;
  color: #1f3a68;
  clip-path: polygon(0 0, 100% 0, calc(100% - 1.1em) 100%, 0 100%);
  transition:
    background-color 0.2s,
    color 0.2s,
    padding 0.25s;
}

.recap-menu:hover,
.recap-menu:focus-visible,
.recap-menu[aria-pressed='true'] {
  background: #1d7be8;
  color: white;
}

.recap-menu:hover,
.recap-menu:focus-visible {
  padding-left: 1.8em;
}

@media (prefers-reduced-motion: no-preference) {
  .recap-cover-float {
    animation: recap-cover-float 5s ease-in-out infinite;
  }

  .recap-cover-slow {
    animation-duration: 8s;
  }

  .recap-cover[data-armed] .recap-cover-figure {
    transition:
      opacity 0.6s 0.2s ease-out,
      translate 0.8s 0.2s cubic-bezier(0.2, 0.9, 0.25, 1);
  }

  .recap-cover[data-armed]:not([data-seen]) .recap-cover-figure {
    opacity: 0;
    translate: 8% 0;
  }
}

@keyframes recap-cover-float {
  50% {
    transform: translateY(-12px) rotate(2deg);
  }
}
</style>
