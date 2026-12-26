<script setup lang="ts">
import type { AnnualRecap } from '#shared/utils/api/schemas'
import { recapGamesHeadline } from '~/constants/annualRecap'
import { gamesLine } from '~/constants/annualRecapLines'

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
  <AnnualRecapScene
    name="games"
    speaker="shirohana"
    figure="games"
    figure-alt="白花抱着三个游戏盒，歪着头笑"
    :line="gamesLine(games)"
    is-tall
    side="right"
  >
    <AnnualRecapBig
      :label="headline.before"
      :value="headline.value"
      :unit="headline.unit"
    />
    <dl
      class="recap-rise grid grid-cols-2 gap-2.5 *:last:odd:col-span-2 md:gap-3"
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
      class="recap-rise recap-paper text-foreground space-y-2 rounded-xl px-4 py-3 shadow-md"
      style="--i: 3"
    >
      <p
        v-if="games.favorite_tags.length"
        class="flex flex-wrap items-center gap-2"
      >
        最偏爱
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
      <p class="text-default-600 text-xs">
        按今年标记的时间计算，补记的旧作也在里面。
        <template v-if="games.is_private">
          游玩记录设为了私密，公开页和图片里不会有这一页。
        </template>
      </p>
    </div>
  </AnnualRecapScene>
</template>
