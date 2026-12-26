<script setup lang="ts">
import type { AnnualRecap } from '#shared/utils/api/schemas'
import { recapGamesHeadline, recapGamesTrait } from '~/constants/annualRecap'

const props = defineProps<{ games: NonNullable<AnnualRecap['games']> }>()

const headline = computed(() => recapGamesHeadline(props.games))
const stats = computed(() =>
  [
    { label: '标记通关', value: props.games.finished_count },
    { label: '想玩', value: props.games.wished_count },
    { label: '收藏', value: props.games.collected_count },
    { label: '点赞', value: props.games.liked_work_count }
  ].filter((s) => s.value > 0)
)
</script>

<template>
  <AnnualRecapPanel
    name="games"
    tone="secondary"
    mascot="shelf"
    mascot-alt="白花抱着游戏盒坐在书堆旁"
  >
    <h2
      class="recap-rise text-default-900 text-2xl font-bold sm:text-3xl"
      style="--i: 1"
    >
      <AnnualRecapVoice :text="headline.before" />
      <span class="text-secondary-700 mx-2 text-5xl sm:text-6xl">
        <AnnualRecapNumber :value="headline.value" />
      </span>
      {{ headline.unit }}
    </h2>
    <dl
      class="recap-rise grid grid-cols-2 gap-3 text-left *:last:odd:col-span-2"
      style="--i: 2"
    >
      <AnnualRecapStat
        v-for="stat in stats"
        :key="stat.label"
        :label="stat.label"
        :value="stat.value"
      />
    </dl>
    <div
      v-if="games.favorite_tags.length || games.favorite_maker"
      class="recap-rise space-y-3"
      style="--i: 3"
    >
      <p
        v-if="games.favorite_tags.length"
        class="flex flex-wrap items-center justify-center gap-2 md:justify-start"
      >
        <AnnualRecapVoice text="{u}最偏爱" />
        <KunChip
          v-for="tag in games.favorite_tags"
          :key="tag.tag_name"
          color="secondary"
        >
          {{ tag.tag_name }} · {{ tag.work_count }}
        </KunChip>
      </p>
      <p v-if="games.favorite_maker">
        最捧场的会社是
        <KunLink
          :to="`/galgame/official/${games.favorite_maker.company_id}`"
          class-name="font-bold"
        >
          {{ games.favorite_maker.company_name }}
        </KunLink>
        （{{ games.favorite_maker.work_count }} 部）
      </p>
    </div>
    <p class="recap-rise text-lg" style="--i: 4">
      <AnnualRecapVoice :text="recapGamesTrait(games)" />
    </p>
    <p class="recap-rise text-default-600 text-xs" style="--i: 5">
      按今年标记的时间计算，今年补记的旧作也在里面。
      <template v-if="games.is_private">
        游玩记录设为了私密，公开链接和图片里不会有这一页。
      </template>
    </p>
  </AnnualRecapPanel>
</template>
