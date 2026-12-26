<script setup lang="ts">
import { sisterLine } from '~/constants/annualRecapLines'
import type {
  AnnualRecap,
  AnnualRecapSisterSite
} from '#shared/utils/api/schemas'

const props = defineProps<{ recap: AnnualRecap }>()

const statsOf = (site: AnnualRecapSisterSite, resource: string) =>
  [
    { label: `发布${resource}`, value: site.resource_count },
    { label: '被下载', value: site.download_count },
    { label: '评论', value: site.comment_count },
    { label: '收藏', value: site.favorite_count },
    { label: '签到', value: site.checkin_count }
  ].filter((stat) => stat.value > 0)

const sites = computed(() =>
  [
    {
      key: 'moyu',
      name: '鲲 Galgame 补丁',
      href: 'https://www.moyu.moe/',
      stats: props.recap.moyu ? statsOf(props.recap.moyu, '补丁') : []
    },
    {
      key: 'letmoe',
      name: 'LetMoe·一起萌',
      href: 'https://www.letmoe.com/',
      stats: props.recap.letmoe ? statsOf(props.recap.letmoe, '资源') : []
    }
  ].filter((site) => site.stats.length)
)
</script>

<template>
  <AnnualRecapScene
    name="sister"
    speaker="kohaku"
    figure="sister"
    figure-alt="琥珀提着灯笼招手"
    :line="sisterLine()"
    is-tall
    side="right"
  >
    <div
      v-for="(site, i) in sites"
      :key="site.key"
      class="recap-rise space-y-2"
      :style="{ '--i': i + 1 }"
    >
      <KunLink
        :to="site.href"
        target="_blank"
        rel="noopener"
        color="default"
        underline="none"
        class-name="recap-paper recap-paper-link text-foreground inline-flex -rotate-1 items-center gap-2 rounded-md px-3 py-1 font-bold md:text-lg"
      >
        {{ site.name }}
        <KunIcon name="lucide:arrow-up-right" class="text-default-500" />
      </KunLink>
      <dl class="grid grid-cols-2 gap-2.5 *:last:odd:col-span-2 md:gap-3">
        <AnnualRecapStat
          v-for="stat in site.stats"
          :key="stat.label"
          :label="stat.label"
          :value="stat.value"
        />
      </dl>
    </div>
  </AnnualRecapScene>
</template>
