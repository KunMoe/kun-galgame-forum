<script setup lang="ts">
import type { AnnualRecap } from '#shared/utils/api/schemas'
import { ANNUAL_RECAP_PERSONA } from '~/constants/annualRecap'
import { endingLine, visitorEndingLine } from '~/constants/annualRecapLines'

const props = defineProps<{
  recap: AnnualRecap
  posterUrl: string
  isPosterFailed: boolean
}>()
const emit = defineEmits<{
  update: [recap: AnnualRecap]
  replay: []
  retry: []
}>()

const { current, hasMoved, isOwner } = inject(RECAP_STAGE)!
const seen = computed(() => current.value === 'ending')
const armed = ref(hasMoved.value || !seen.value)
provide(RECAP_PANEL, { armed, seen })

const persona = computed(() => ANNUAL_RECAP_PERSONA[props.recap.persona])
</script>

<template>
  <section
    aria-label="称号"
    :data-seen="seen || undefined"
    :data-armed="armed || undefined"
    class="recap-ending absolute inset-0 overflow-hidden"
  >
    <img
      src="/annual-recap/scene/ending.webp"
      alt=""
      draggable="false"
      class="absolute inset-0 size-full object-cover select-none"
    />

    <div
      class="recap-ending-body absolute inset-0 flex flex-col items-center gap-5 overflow-y-auto overscroll-contain px-5 pt-16 pb-8 md:flex-row md:justify-center md:gap-[5vw] md:px-[7vw] md:pt-10"
    >
      <!-- The share image itself, already drawn, as a print on the page. -->
      <div
        v-if="isOwner"
        class="recap-rise order-2 shrink-0 md:order-none"
        style="--i: 1"
      >
        <div
          class="relative aspect-[2/3] h-[62dvh] -rotate-2 bg-white p-2 shadow-2xl md:h-[84dvh] md:p-3"
        >
          <img
            v-if="posterUrl"
            :src="posterUrl"
            :alt="`${recap.year} 年终总结分享图`"
            class="size-full object-contain"
          />
          <div
            v-else
            class="flex size-full flex-col items-center justify-center gap-3 bg-slate-100 text-slate-600"
          >
            <template v-if="isPosterFailed">
              分享图没有画出来
              <KunButton size="sm" @click="emit('retry')">再画一次</KunButton>
            </template>
            <KunLoading v-else />
          </div>
        </div>
      </div>

      <div
        class="flex w-full max-w-xl flex-col gap-4 md:max-w-none md:min-w-0 md:flex-1 md:gap-5"
      >
        <p
          class="recap-rise recap-paper text-foreground -rotate-1 self-start rounded-md px-3 py-1 font-semibold md:text-lg"
          style="--i: 1"
        >
          {{ recap.year }} 年，鲲颁发的称号是
        </p>
        <h2
          class="recap-rise recap-display recap-sticker text-5xl leading-tight text-[#e8590c] sm:text-7xl lg:text-8xl"
          style="--i: 2"
        >
          {{ persona.title }}
        </h2>
        <p
          class="recap-rise recap-paper text-foreground rounded-xl px-4 py-3 shadow-md md:text-lg"
          style="--i: 3"
        >
          <AnnualRecapVoice :text="persona.description" />
        </p>
        <AnnualRecapShare
          v-if="isOwner"
          class="recap-rise"
          style="--i: 4"
          :recap="recap"
          :poster-url="posterUrl"
          @update="(next: AnnualRecap) => emit('update', next)"
        />
        <div class="recap-rise pt-5" style="--i: 5">
          <AnnualRecapDialogue
            speaker="kun"
            :text="isOwner ? endingLine() : visitorEndingLine()"
          />
        </div>
        <div class="recap-rise flex flex-wrap gap-3" style="--i: 6">
          <KunButton v-if="!isOwner" :href="`/annual-recap/${recap.year}`">
            看自己的
          </KunButton>
          <KunButton color="default" @click="emit('replay')">
            <KunIcon name="lucide:rotate-ccw" />
            从头再看一遍
          </KunButton>
        </div>
      </div>
    </div>
  </section>
</template>

<style scoped>
.recap-ending-body {
  scrollbar-width: none;
}

@media (prefers-reduced-motion: no-preference) {
  .recap-ending[data-armed] :deep(.recap-rise) {
    transition:
      opacity 0.6s ease-out,
      translate 0.75s cubic-bezier(0.2, 0.9, 0.25, 1);
    transition-delay: calc(0.28s + var(--i, 0) * 90ms);
  }

  .recap-ending[data-armed]:not([data-seen]) :deep(.recap-rise) {
    opacity: 0;
    translate: 0 1.75rem;
  }
}
</style>
