<script setup lang="ts">
import type { AnnualRecap } from '#shared/utils/api/schemas'
import { sitesLine } from '~/constants/annualRecapLines'

const props = defineProps<{ recap: AnnualRecap }>()

const missing = computed(() =>
  [
    {
      key: 'moyu',
      visited: props.recap.sites.has_visited_moyu,
      name: '鲲 Galgame 补丁',
      kind: '附属站',
      description: '汉化补丁、AI 翻译补丁和各种修正补丁都在这里。',
      href: 'https://www.moyu.moe/',
      icon: 'lucide:puzzle'
    },
    {
      key: 'letmoe',
      visited: props.recap.sites.has_visited_letmoe,
      name: 'LetMoe·一起萌',
      kind: '友站',
      description: '更多作品的资源和移植版，琥珀在门口等着。',
      href: 'https://www.letmoe.com/',
      icon: 'lucide:store'
    }
  ].filter((site) => !site.visited)
)
</script>

<template>
  <AnnualRecapScene
    name="sites"
    speaker="ren"
    figure="sites"
    figure-alt="莲单手叉腰，用大拇指指向身后"
    :line="sitesLine(recap.sites)"
    side="right"
  >
    <KunLink
      v-for="(site, i) in missing"
      :key="site.key"
      :to="site.href"
      target="_blank"
      rel="noopener"
      color="default"
      underline="none"
      class-name="recap-rise recap-paper recap-paper-link text-foreground flex items-center gap-4 rounded-xl p-4 text-left shadow-md transition-colors even:rotate-[0.6deg] odd:-rotate-[0.6deg] md:p-6"
      :style="{ '--i': i }"
    >
      <KunIcon
        :name="site.icon"
        class="size-9 shrink-0 text-[#6f6bd8] md:size-12"
      />
      <span class="min-w-0 flex-1">
        <span
          class="flex flex-wrap items-center gap-2 text-lg font-bold md:text-2xl"
        >
          {{ site.name }}
          <KunChip size="sm" color="primary">{{ site.kind }}</KunChip>
        </span>
        <span class="text-default-600 block text-sm md:text-base">
          {{ site.description }}
        </span>
      </span>
      <KunIcon
        name="lucide:arrow-up-right"
        class="text-default-500 size-6 shrink-0"
      />
    </KunLink>
  </AnnualRecapScene>
</template>
