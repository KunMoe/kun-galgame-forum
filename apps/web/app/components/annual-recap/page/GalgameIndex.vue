<script setup lang="ts">
import type { AnnualRecap } from '#shared/utils/api/schemas'
import {
  ANNUAL_RECAP_DIMENSION,
  ANNUAL_RECAP_INDEX_MAX,
  recapRankLine
} from '~/constants/annualRecap'

const props = defineProps<{ recap: AnnualRecap }>()

const index = computed(() => props.recap.galgame_index)
</script>

<template>
  <AnnualRecapPanel
    name="index"
    tone="secondary"
    mascot="index"
    mascot-alt="莲高高举起奖杯"
    reverse
  >
    <p class="recap-rise text-lg" style="--i: 1">
      <AnnualRecapVoice text="综合算下来，{u}今年的 Galgame 指数是" />
    </p>
    <p
      class="recap-rise text-secondary-700 text-6xl font-bold sm:text-7xl"
      style="--i: 2"
    >
      <AnnualRecapNumber :value="index.index_score" />
      <span class="text-default-600 text-xl font-normal">
        / {{ ANNUAL_RECAP_INDEX_MAX }}
      </span>
    </p>
    <p class="recap-rise text-lg" style="--i: 3">
      在 {{ index.recap_count.toLocaleString('en-US') }} 份年终总结里排第
      <span class="text-default-900 text-2xl font-bold">
        {{ index.ranking.toLocaleString('en-US') }}
      </span>
      名。<AnnualRecapVoice
        :text="recapRankLine(index.ranking, index.recap_count)"
      />
    </p>
    <dl
      class="recap-rise space-y-2 rounded-2xl bg-white/60 p-4 text-left dark:bg-white/10"
      style="--i: 4"
    >
      <div
        v-for="item in index.dimension_scores"
        :key="item.dimension"
        class="flex items-center gap-3 text-sm"
        :title="ANNUAL_RECAP_DIMENSION[item.dimension].hint"
      >
        <dt class="text-default-700 w-8 shrink-0">
          {{ ANNUAL_RECAP_DIMENSION[item.dimension].label }}
        </dt>
        <dd class="flex flex-1 items-center gap-3">
          <span
            class="bg-secondary-200 h-2.5 flex-1 overflow-hidden rounded-full"
          >
            <span
              class="bg-secondary-500 block h-full rounded-full"
              :style="{ width: `${item.dimension_score}%` }"
            />
          </span>
          <span
            class="text-default-900 w-8 text-right font-semibold tabular-nums"
          >
            {{ item.dimension_score }}
          </span>
        </dd>
      </div>
    </dl>
    <p
      v-if="index.is_games_excluded"
      class="recap-rise text-default-600 text-xs"
      style="--i: 5"
    >
      游玩记录设为了私密，所以游玩和收藏没有计分。
    </p>
    <div class="recap-rise" style="--i: 5">
      <KunButton
        :href="`/annual-recap/ranking/${recap.year}`"
        variant="flat"
        color="secondary"
      >
        <KunIcon name="lucide:trophy" />
        看排行榜
      </KunButton>
    </div>
  </AnnualRecapPanel>
</template>
