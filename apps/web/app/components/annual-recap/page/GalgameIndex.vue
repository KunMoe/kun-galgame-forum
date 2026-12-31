<script setup lang="ts">
import type { AnnualRecap } from '#shared/utils/api/schemas'
import {
  ANNUAL_RECAP_DIMENSION,
  ANNUAL_RECAP_INDEX_MAX
} from '~/constants/annualRecap'
import { indexLine } from '~/constants/annualRecapLines'

const props = defineProps<{ recap: AnnualRecap }>()

const index = computed(() => props.recap.galgame_index)
</script>

<template>
  <AnnualRecapScene
    name="index"
    speaker="ren"
    figure="index"
    figure-alt="莲晃着一枚金牌，托着下巴笑"
    :line="indexLine(index.ranking, index.recap_count)"
    is-tall
  >
    <div class="flex flex-wrap items-end gap-x-6 gap-y-2">
      <AnnualRecapBig
        label="今年的 Galgame 指数"
        :value="index.index_score"
        :unit="`/ ${ANNUAL_RECAP_INDEX_MAX}`"
      />
      <p
        class="recap-rise recap-card mb-3 rotate-1 py-2 pr-5 pl-6"
        style="--i: 2"
      >
        <span class="text-default-600 block text-xs">
          {{ index.recap_count.toLocaleString('en-US') }} 人里排
        </span>
        <span class="text-2xl font-bold">
          第 {{ index.ranking.toLocaleString('en-US') }} 名
        </span>
      </p>
    </div>
    <dl
      class="recap-rise recap-card recap-taped space-y-2.5 p-4 pl-6 md:p-5 md:pl-8"
      style="--i: 3"
    >
      <div
        v-for="item in index.dimension_scores"
        :key="item.dimension"
        class="flex items-center gap-3 text-sm md:text-base"
        :title="ANNUAL_RECAP_DIMENSION[item.dimension].hint"
      >
        <dt class="w-9 shrink-0 font-semibold">
          {{ ANNUAL_RECAP_DIMENSION[item.dimension].label }}
        </dt>
        <dd class="flex flex-1 items-center gap-3">
          <span class="bg-default-200 h-3 flex-1 overflow-hidden rounded-full">
            <span
              class="block h-full rounded-full bg-(--recap-accent) transition-[width] duration-1000 ease-out"
              :style="{ width: `${item.dimension_score}%` }"
            />
          </span>
          <span class="w-8 text-right font-bold tabular-nums">
            {{ item.dimension_score }}
          </span>
        </dd>
      </div>
      <p v-if="index.is_games_excluded" class="text-default-600 text-xs">
        游玩记录设为了私密，所以游玩和收藏没有计分。
      </p>
    </dl>
    <div class="recap-rise" style="--i: 4">
      <KunButton :href="`/annual-recap/ranking/${recap.year}`">
        <KunIcon name="lucide:trophy" />
        看排行榜
      </KunButton>
    </div>
  </AnnualRecapScene>
</template>
