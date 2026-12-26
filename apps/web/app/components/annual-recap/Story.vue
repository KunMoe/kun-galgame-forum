<script setup lang="ts">
import type { Component } from 'vue'
import type { AnnualRecap } from '#shared/utils/api/schemas'
import { RECAP_SCENE, type RecapSceneName } from '~/constants/annualRecapScene'
import PageApp from './page/App.vue'
import PageCalendar from './page/Calendar.vue'
import PageContribution from './page/Contribution.vue'
import PageDays from './page/Days.vue'
import PageDiscussion from './page/Discussion.vue'
import PageDraw from './page/Draw.vue'
import PageEnding from './page/Ending.vue'
import PageFeedback from './page/Feedback.vue'
import PageGalgameIndex from './page/GalgameIndex.vue'
import PageGames from './page/Games.vue'
import PageGrowth from './page/Growth.vue'
import PageOpenSource from './page/OpenSource.vue'
import PageOpening from './page/Opening.vue'
import PageQuiz from './page/Quiz.vue'
import PageRatings from './page/Ratings.vue'
import PageResponse from './page/Response.vue'
import PageSister from './page/Sister.vue'
import PageSites from './page/Sites.vue'

const props = defineProps<{
  recap: AnnualRecap
  isOwner: boolean
  // What the saved place belongs to: the year, or a shared link's token.
  placeKey: string
}>()
const emit = defineEmits<{ update: [recap: AnnualRecap] }>()

const ownerName = computed(() => props.recap.owner.name ?? '某位群友')
const poster = useRecapPoster(toRef(props, 'recap'), props.isOwner)
const update = (next: AnnualRecap) => emit('update', next)

type Page = {
  name: RecapSceneName
  component: Component
  props: Record<string, unknown>
}

const pages = computed<Page[]>(() => {
  const { recap, isOwner } = props
  const site = recap.site_report
  const isMine = isOwner && !!recap.owner_state
  const hasMonths = recap.monthly_action_counts.some((count) => count > 0)
  const all: (Page | false | null | undefined)[] = [
    {
      name: 'opening',
      component: PageOpening,
      props: { recap, ownerName: ownerName.value }
    },
    { name: 'days', component: PageDays, props: { recap } },
    // Inviting the owner in; a visitor learns nothing from it.
    isOwner &&
      !(recap.sites.has_visited_moyu && recap.sites.has_visited_letmoe) && {
        name: 'sites',
        component: PageSites,
        props: { recap }
      },
    recap.games && {
      name: 'games',
      component: PageGames,
      props: { games: recap.games }
    },
    recap.ratings && {
      name: 'ratings',
      component: PageRatings,
      props: { ratings: recap.ratings }
    },
    {
      name: 'discussion',
      component: PageDiscussion,
      props: { recap, ownerName: ownerName.value }
    },
    recap.contribution && {
      name: 'contribution',
      component: PageContribution,
      props: { contribution: recap.contribution }
    },
    (recap.moyu || recap.letmoe) && {
      name: 'sister',
      component: PageSister,
      props: { recap }
    },
    recap.response && {
      name: 'response',
      component: PageResponse,
      props: { response: recap.response }
    },
    recap.quiz_answers && {
      name: 'quiz',
      component: PageQuiz,
      props: { quiz: recap.quiz_answers }
    },
    !!site &&
      site.growth.length > 0 && {
        name: 'growth',
        component: PageGrowth,
        props: { report: site, year: recap.year }
      },
    (recap.checkin || hasMonths) && {
      name: 'calendar',
      component: PageCalendar,
      props: { recap }
    },
    { name: 'index', component: PageGalgameIndex, props: { recap } },
    site && {
      name: 'open-source',
      component: PageOpenSource,
      props: { source: site.open_source, year: recap.year }
    },
    { name: 'app', component: PageApp, props: {} },
    isMine && {
      name: 'draw',
      component: PageDraw,
      props: { recap, onUpdate: update }
    },
    isMine && {
      name: 'feedback',
      component: PageFeedback,
      props: { recap, onUpdate: update }
    },
    {
      name: 'ending',
      component: PageEnding,
      props: {
        recap,
        posterUrl: poster.url.value,
        isPosterFailed: poster.isFailed.value,
        onUpdate: update,
        onReplay: () => deck.go(0),
        onRetry: poster.render
      }
    }
  ]
  return all.filter((page): page is Page => !!page)
})

const place = useRecapPlace(props.placeKey)
const root = ref<HTMLElement | null>(null)
const deck = useRecapDeck({
  root,
  count: () => pages.value.length,
  start: Math.max(
    0,
    pages.value.findIndex((page) => page.name === place.name)
  )
})
const { index, previous, direction, drag } = deck

const current = computed(() => pages.value[index.value]?.name ?? 'opening')
const position = computed(() => `${index.value + 1} / ${pages.value.length}`)
const hasMoved = ref(false)
provide(RECAP_STAGE, {
  current,
  position,
  hasMoved,
  isOwner: props.isOwner,
  next: deck.next
})

// A page is built when it is next to the one on screen and then kept, so its
// pictures are loaded before the turn and what was typed there stays.
const visited = ref(new Set<number>([index.value]))
watch(index, (at) => {
  hasMoved.value = true
  visited.value.add(at)
  place.save(current.value)
})
const isBuilt = (i: number) =>
  Math.abs(i - index.value) <= 1 || visited.value.has(i)

const stateOf = (i: number) => {
  if (i === index.value) {
    return previous.value === null
      ? 'recap-page-current'
      : direction.value > 0
        ? 'recap-page-current recap-page-up'
        : 'recap-page-current recap-page-down'
  }
  return i === previous.value ? 'recap-page-leaving' : 'recap-page-idle'
}

// Nothing scrolls here, so the gutter every other page reserves for its
// scrollbar would be a bare strip down the right edge.
useHead({
  htmlAttrs: { style: 'scrollbar-gutter: auto; overflow: hidden' }
})
</script>

<template>
  <main
    ref="root"
    class="fixed inset-0 z-30 touch-none overflow-hidden bg-slate-800 select-none"
  >
    <div
      class="absolute inset-0"
      :class="!drag && 'transition-transform duration-300 ease-out'"
      :style="{ transform: drag ? `translateY(${drag}px)` : undefined }"
    >
      <div
        v-for="(page, i) in pages"
        :key="page.name"
        :class="['recap-page', stateOf(i)]"
        :inert="i !== index"
      >
        <component :is="page.component" v-if="isBuilt(i)" v-bind="page.props" />
      </div>
      <template v-if="previous !== null">
        <div
          aria-hidden="true"
          :class="[
            'recap-band bg-white',
            direction > 0 ? 'recap-band-up' : 'recap-band-down'
          ]"
        />
        <div
          aria-hidden="true"
          :class="[
            'recap-band recap-band-second bg-[#1d7be8]',
            direction > 0 ? 'recap-band-up' : 'recap-band-down'
          ]"
        />
      </template>
    </div>

    <div class="pointer-events-none absolute inset-0 z-20">
      <NuxtLink
        v-if="index > 0"
        to="/"
        aria-label="回论坛"
        title="回论坛"
        class="recap-paper text-foreground recap-paper-link pointer-events-auto absolute top-4 left-4 flex size-10 items-center justify-center rounded-full shadow-md transition-colors"
      >
        <KunIcon name="lucide:x" class="size-5" />
      </NuxtLink>

      <p
        v-if="index > 0"
        class="recap-display absolute top-4 right-4 flex items-baseline gap-3 bg-white px-3.5 py-1.5 text-slate-800 shadow-md md:right-auto md:left-[calc(5vw+7.5rem)]"
      >
        <span class="text-base">{{ RECAP_SCENE[current].time }}</span>
        <span class="text-xs text-slate-500">{{ position }}</span>
      </p>

      <!-- The whale swims down the day. -->
      <nav
        aria-label="年终总结的页面"
        class="pointer-events-auto absolute top-1/2 right-3 hidden -translate-y-1/2 flex-col items-center rounded-full bg-white/85 px-1 py-2.5 shadow-md md:flex"
      >
        <img
          src="/annual-recap/cover/whale.webp"
          alt=""
          class="absolute right-0 w-12 max-w-none transition-[top] duration-700 ease-in-out"
          :style="{
            top: `calc(0.625rem + ${index} * 1.35rem + 0.675rem - 0.95rem)`
          }"
        />
        <button
          v-for="(page, i) in pages"
          :key="page.name"
          type="button"
          :aria-label="RECAP_SCENE[page.name].title"
          :aria-current="i === index ? 'step' : undefined"
          :title="RECAP_SCENE[page.name].title"
          class="group flex h-[1.35rem] w-6 cursor-pointer items-center justify-center"
          @click="deck.go(i)"
        >
          <span
            :class="
              cn(
                'size-1.5 rounded-full transition-all group-hover:scale-150',
                i === index
                  ? 'opacity-0'
                  : i < index
                    ? 'bg-[#1d7be8]'
                    : 'bg-slate-400'
              )
            "
          />
        </button>
      </nav>
      <div
        aria-hidden="true"
        class="absolute inset-x-0 top-0 h-1 origin-left bg-[#1d7be8] transition-transform duration-500 md:hidden"
        :style="{ transform: `scaleX(${(index + 1) / pages.length})` }"
      />
    </div>
  </main>
</template>

<style>
@font-face {
  font-family: 'Kun Recap Display';
  src: url('/fonts/annual-recap.woff2') format('woff2');
  font-weight: 900;
  font-display: swap;
}

.recap-display {
  font-family:
    'Kun Recap Display', 'Noto Serif CJK SC', 'Source Han Serif SC',
    'Songti SC', serif;
  font-weight: 900;
}

/* Not the page background: that one follows the reader's transparency setting
   and lets a painting through until the text on it cannot be read. */
.recap-paper {
  background: rgb(255 255 255 / 0.93);
}

.recap-paper-link:hover {
  background: white;
}

.kun-dark-mode .recap-paper {
  background: rgb(27 31 46 / 0.92);
}

.kun-dark-mode .recap-paper-link:hover {
  background: rgb(27 31 46);
}

/* Lettering with a white edge, readable over any part of a painting. */
@layer base {
  /* KunUI gives every element the text colour outright, so nothing inherits. */
  .recap-sticker,
  .recap-sticker span {
    color: var(--recap-accent, #e8590c);
  }
}

.recap-sticker {
  -webkit-text-stroke: 0.16em white;
  paint-order: stroke fill;
}
</style>

<style scoped>
.recap-page {
  position: absolute;
  inset: 0;
}

.recap-page-idle {
  visibility: hidden;
}

.recap-page-leaving {
  z-index: 1;
}

.recap-page-current {
  z-index: 4;
}

.recap-band {
  position: absolute;
  inset: 0;
  z-index: 3;
}

.recap-band-second {
  z-index: 2;
}

/* A slanted edge crosses the screen, two solid bands ahead of the new page. */
.recap-page-up,
.recap-band-up {
  animation: recap-wipe-up 0.62s 0.14s cubic-bezier(0.7, 0, 0.2, 1) both;
}

.recap-page-down,
.recap-band-down {
  animation: recap-wipe-down 0.62s 0.14s cubic-bezier(0.7, 0, 0.2, 1) both;
}

.recap-band-up,
.recap-band-down {
  animation-delay: 0.07s;
}

.recap-band-second {
  animation-delay: 0s;
}

.recap-page-leaving {
  animation: recap-leave 0.76s ease-in both;
}

@keyframes recap-wipe-up {
  from {
    clip-path: polygon(0 124%, 100% 100%, 100% 150%, 0 150%);
  }

  to {
    clip-path: polygon(0 0%, 100% -24%, 100% 150%, 0 150%);
  }
}

@keyframes recap-wipe-down {
  from {
    clip-path: polygon(0 -50%, 100% -50%, 100% -24%, 0 0%);
  }

  to {
    clip-path: polygon(0 -50%, 100% -50%, 100% 100%, 0 124%);
  }
}

@keyframes recap-leave {
  to {
    transform: scale(0.97);
  }
}

@media (prefers-reduced-motion: reduce) {
  .recap-band {
    display: none;
  }

  .recap-page-up,
  .recap-page-down,
  .recap-page-leaving {
    animation: none;
  }
}
</style>
