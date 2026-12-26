<script setup lang="ts">
import type { AnnualRecap } from '#shared/utils/api/schemas'

const props = defineProps<{ recap: AnnualRecap; isOwner: boolean }>()
const emit = defineEmits<{ update: [recap: AnnualRecap] }>()

const ownerName = computed(() => props.recap.owner.name ?? '某位群友')

// The sister-site page invites the owner in; a visitor learns nothing from it.
const showSites = computed(
  () =>
    props.isOwner &&
    !(
      props.recap.sites.has_visited_moyu && props.recap.sites.has_visited_letmoe
    )
)
const showSister = computed(() => !!props.recap.moyu || !!props.recap.letmoe)
const hasGrowth = computed(() => !!props.recap.site_report?.growth.length)
const isMine = computed(() => props.isOwner && !!props.recap.owner_state)
const showCalendar = computed(
  () =>
    !!props.recap.checkin ||
    props.recap.monthly_action_counts.some((count) => count > 0)
)

const panels = computed(() =>
  [
    { name: 'opening', label: '开场', show: true },
    { name: 'days', label: '陪伴的日子', show: true },
    { name: 'sites', label: '附属站和友站', show: showSites.value },
    { name: 'games', label: 'Galgame', show: !!props.recap.games },
    { name: 'ratings', label: '评分', show: !!props.recap.ratings },
    { name: 'discussion', label: '发言', show: true },
    { name: 'contribution', label: '贡献', show: !!props.recap.contribution },
    { name: 'sister', label: '隔壁的站点', show: showSister.value },
    { name: 'response', label: '喜欢', show: !!props.recap.response },
    { name: 'quiz', label: '答题', show: !!props.recap.quiz_answers },
    { name: 'calendar', label: '签到和月份', show: showCalendar.value },
    { name: 'index', label: 'Galgame 指数', show: true },
    { name: 'growth', label: '网站的成长', show: hasGrowth.value },
    { name: 'open-source', label: '开源', show: !!props.recap.site_report },
    { name: 'app', label: '明年的 App', show: true },
    { name: 'draw', label: '扭蛋机', show: isMine.value },
    { name: 'feedback', label: '反馈和建议', show: isMine.value },
    { name: 'ending', label: '年度称号', show: true }
  ].filter((panel) => panel.show)
)
const shown = computed(() => new Set(panels.value.map((panel) => panel.name)))

const root = ref<HTMLElement | null>(null)
const current = ref('opening')
const step = computed(() =>
  panels.value.findIndex((panel) => panel.name === current.value)
)
let observer: IntersectionObserver | undefined

useHead({ htmlAttrs: { class: 'snap-y snap-proximity' } })

const panelOf = (name: string) =>
  root.value?.querySelector<HTMLElement>(`[data-recap-panel="${name}"]`)

const goTo = (name: string) =>
  panelOf(name)?.scrollIntoView({ behavior: 'smooth' })

onMounted(() => {
  observer = new IntersectionObserver(
    (entries) => {
      const entry = entries.find((e) => e.isIntersecting)
      const name = (entry?.target as HTMLElement | undefined)?.dataset
        .recapPanel
      if (name) {
        current.value = name
      }
    },
    { rootMargin: '-50% 0px -50% 0px' }
  )
  for (const panel of panels.value) {
    const element = panelOf(panel.name)
    if (element) {
      observer.observe(element)
    }
  }
})
onBeforeUnmount(() => observer?.disconnect())
</script>

<template>
  <div ref="root">
    <div
      aria-hidden="true"
      class="bg-default-800 fixed top-0 left-0 z-20 h-1 w-full origin-left transition-transform duration-300 md:hidden"
      :style="{ transform: `scaleX(${(step + 1) / panels.length})` }"
    />

    <KunButton
      href="/"
      variant="flat"
      size="sm"
      color="default"
      class-name="fixed top-4 left-4 z-20"
    >
      <KunIcon name="lucide:arrow-left" />
      回论坛
    </KunButton>

    <nav
      aria-label="年终总结页面"
      class="fixed top-1/2 right-5 z-20 hidden -translate-y-1/2 flex-col md:flex"
    >
      <button
        v-for="panel in panels"
        :key="panel.name"
        type="button"
        :aria-label="panel.label"
        :aria-current="current === panel.name ? 'step' : undefined"
        :title="panel.label"
        class="group flex size-6 cursor-pointer items-center justify-center"
        @click="goTo(panel.name)"
      >
        <span
          :class="
            cn(
              'w-2 rounded-full transition-all',
              current === panel.name
                ? 'bg-default-800 h-5'
                : 'bg-default-500 group-hover:bg-default-700 h-2'
            )
          "
        />
      </button>
    </nav>

    <main>
      <AnnualRecapPageOpening
        :recap="recap"
        :owner-name="ownerName"
        :is-owner="isOwner"
      />
      <AnnualRecapPageDays :recap="recap" />
      <AnnualRecapPageSites v-if="shown.has('sites')" :recap="recap" />
      <AnnualRecapPageGames v-if="recap.games" :games="recap.games" />
      <AnnualRecapPageRatings v-if="recap.ratings" :ratings="recap.ratings" />
      <AnnualRecapPageDiscussion :recap="recap" :owner-name="ownerName" />
      <AnnualRecapPageContribution
        v-if="recap.contribution"
        :contribution="recap.contribution"
      />
      <AnnualRecapPageSister v-if="shown.has('sister')" :recap="recap" />
      <AnnualRecapPageResponse
        v-if="recap.response"
        :response="recap.response"
      />
      <AnnualRecapPageQuiz
        v-if="recap.quiz_answers"
        :quiz="recap.quiz_answers"
      />
      <AnnualRecapPageCalendar v-if="shown.has('calendar')" :recap="recap" />
      <AnnualRecapPageGalgameIndex :recap="recap" />
      <template v-if="recap.site_report">
        <AnnualRecapPageGrowth
          v-if="hasGrowth"
          :report="recap.site_report"
          :year="recap.year"
        />
        <AnnualRecapPageOpenSource
          :source="recap.site_report.open_source"
          :year="recap.year"
        />
      </template>
      <AnnualRecapPageApp />
      <template v-if="isMine">
        <AnnualRecapPageDraw
          :recap="recap"
          @update="(next: AnnualRecap) => emit('update', next)"
        />
        <AnnualRecapPageFeedback
          :recap="recap"
          @update="(next: AnnualRecap) => emit('update', next)"
        />
      </template>
      <AnnualRecapPageEnding
        :recap="recap"
        :owner-name="ownerName"
        :is-owner="isOwner"
        @update="(next: AnnualRecap) => emit('update', next)"
      />
    </main>
  </div>
</template>
