<script setup lang="ts">
import type { AnnualRecap } from '#shared/utils/api/schemas'
import { ratingsLine } from '~/constants/annualRecapLines'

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
  <AnnualRecapScene
    name="ratings"
    speaker="ren"
    figure="ratings"
    figure-alt="莲捧着红色本子，用红笔指过来，从眼镜上方斜眼看人"
    :line="ratingsLine(ratings)"
    is-tall
  >
    <AnnualRecapBig
      label="今年写下了"
      :value="ratings.rating_count"
      unit="份评分"
    />
    <dl class="recap-rise grid grid-cols-2 gap-2.5 md:gap-3" style="--i: 2">
      <AnnualRecapStat
        label="平均给分"
        :value="ratings.average_overall"
        :digits="2"
        is-marked
      />
      <AnnualRecapStat
        label="全站平均"
        :value="ratings.site_average_overall"
        :digits="2"
      />
    </dl>
    <KunLink
      v-if="best"
      :to="`/galgame/${best.id}`"
      color="default"
      underline="none"
      class-name="recap-rise recap-card recap-taped flex -rotate-[0.6deg] items-center gap-4 p-3 pl-5"
      style="--i: 3"
    >
      <img
        v-if="cover"
        :src="cover.url"
        alt=""
        loading="lazy"
        class="h-24 w-17 shrink-0 rounded-md object-cover md:h-32 md:w-23"
      />
      <span class="min-w-0 flex-1">
        <span class="text-default-600 block text-sm">今年的最高分</span>
        <span class="line-clamp-2 text-lg font-bold md:text-xl">
          {{ nameOf(best).name }}
        </span>
      </span>
      <span
        class="recap-display recap-marked mx-1 shrink-0 text-4xl text-(--recap-accent) md:mr-3 md:text-5xl"
      >
        {{ ratings.best_work_overall }}
      </span>
    </KunLink>
  </AnnualRecapScene>
</template>
