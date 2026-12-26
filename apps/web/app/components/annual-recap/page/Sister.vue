<script setup lang="ts">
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
  <AnnualRecapPanel
    name="sister"
    tone="warning"
    mascot="sister"
    mascot-alt="琥珀拉着小推车挥手"
  >
    <h2
      class="recap-rise text-default-900 text-2xl font-bold sm:text-3xl"
      style="--i: 1"
    >
      <AnnualRecapVoice text="在隔壁，{u}也没有闲着" />
    </h2>
    <div
      v-for="(site, i) in sites"
      :key="site.key"
      class="recap-rise space-y-2"
      :style="{ '--i': i + 2 }"
    >
      <KunLink
        :to="site.href"
        target="_blank"
        rel="noopener"
        class-name="font-bold"
      >
        {{ site.name }}
      </KunLink>
      <dl class="grid grid-cols-2 gap-3 text-left *:last:odd:col-span-2">
        <AnnualRecapStat
          v-for="stat in site.stats"
          :key="stat.label"
          :label="stat.label"
          :value="stat.value"
        />
      </dl>
    </div>
  </AnnualRecapPanel>
</template>
