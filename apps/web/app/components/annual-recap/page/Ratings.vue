<script setup lang="ts">
import type { AnnualRecap } from '#shared/utils/api/schemas'
import { recapRatingTrait } from '~/constants/annualRecap'

const props = defineProps<{ ratings: NonNullable<AnnualRecap['ratings']> }>()

const nameOf = useCatalogName()
const best = computed(() => props.ratings.best_work)
const cover = computed(() => {
  if (!best.value) {
    return null
  }
  return best.value.is_nsfw ? best.value.cover_sfw : best.value.cover
})
</script>

<template>
  <AnnualRecapPanel
    name="ratings"
    tone="warning"
    mascot="rating"
    mascot-alt="莲戴着圆眼镜举起一颗星星"
    reverse
  >
    <h2
      class="recap-rise text-default-900 text-2xl font-bold sm:text-3xl"
      style="--i: 1"
    >
      <AnnualRecapVoice text="{u}认真写下了" />
      <span class="text-warning-700 mx-2 text-5xl sm:text-6xl">
        <AnnualRecapNumber :value="ratings.rating_count" />
      </span>
      份评分
    </h2>
    <dl class="recap-rise grid grid-cols-2 gap-3 text-left" style="--i: 2">
      <div class="rounded-2xl bg-white/60 px-4 py-3 dark:bg-white/10">
        <dt class="text-default-600 text-sm">平均给分</dt>
        <dd class="text-default-900 text-3xl font-bold">
          <AnnualRecapNumber :value="ratings.average_overall" :digits="2" />
        </dd>
      </div>
      <div class="rounded-2xl bg-white/60 px-4 py-3 dark:bg-white/10">
        <dt class="text-default-600 text-sm">全站平均</dt>
        <dd class="text-default-900 text-3xl font-bold">
          <AnnualRecapNumber
            :value="ratings.site_average_overall"
            :digits="2"
          />
        </dd>
      </div>
    </dl>
    <p class="recap-rise text-lg" style="--i: 3">
      <AnnualRecapVoice :text="recapRatingTrait(ratings)" />
    </p>
    <KunLink
      v-if="best"
      :to="`/galgame/${best.id}`"
      color="default"
      underline="none"
      class-name="recap-rise bg-white/60 hover:bg-white/90 dark:bg-white/10 dark:hover:bg-white/20 flex items-center gap-4 rounded-2xl p-3 text-left transition-colors"
      style="--i: 4"
    >
      <img
        v-if="cover"
        :src="cover.url"
        alt=""
        loading="lazy"
        class="h-24 w-17 shrink-0 rounded-lg object-cover"
      />
      <span class="min-w-0 flex-1">
        <span class="text-default-600 block text-sm">今年的最高分</span>
        <span class="text-default-900 line-clamp-2 font-bold">
          {{ nameOf(best).name }}
        </span>
      </span>
      <span class="text-warning-700 shrink-0 text-4xl font-bold">
        {{ ratings.best_work_overall }}
      </span>
    </KunLink>
  </AnnualRecapPanel>
</template>
