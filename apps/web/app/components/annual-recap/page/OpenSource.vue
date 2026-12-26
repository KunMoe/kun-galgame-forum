<script setup lang="ts">
import type { AnnualSiteReport } from '#shared/utils/api/schemas'
import { ANNUAL_RECAP_REPOSITORY } from '~/constants/annualRecap'

defineProps<{ source: AnnualSiteReport['open_source']; year: number }>()
</script>

<template>
  <AnnualRecapPanel
    name="open-source"
    tone="info"
    mascot="opensource"
    mascot-alt="莲抱着笔记本电脑写代码"
    reverse
  >
    <h2
      class="recap-rise text-default-900 text-2xl leading-snug font-bold sm:text-3xl"
      style="--i: 1"
    >
      论坛、补丁站和底座全都开源，
      <span class="block">
        <AnnualRecapVoice text="{u}随时可以来拆开看" />
      </span>
    </h2>
    <dl class="recap-rise grid grid-cols-3 gap-3 text-left" style="--i: 2">
      <AnnualRecapStat label="公开仓库" :value="source.repository_count" />
      <AnnualRecapStat label="star" :value="source.star_count" />
      <AnnualRecapStat :label="`${year} 提交`" :value="source.commit_count" />
    </dl>
    <ol
      class="recap-rise divide-default-200 divide-y rounded-2xl bg-white/60 px-4 py-1 text-left text-sm dark:bg-white/10"
      style="--i: 3"
    >
      <li
        v-for="repo in source.repositories"
        :key="`${repo.repository_owner}/${repo.repository_name}`"
        class="flex items-center gap-3 py-1.5 max-sm:nth-[n+7]:hidden"
      >
        <span class="min-w-0 flex-1">
          <KunLink
            :to="`https://github.com/${repo.repository_owner}/${repo.repository_name}`"
            target="_blank"
            rel="noopener"
            class-name="block truncate font-semibold"
          >
            {{ repo.repository_name }}
          </KunLink>
          <span
            v-if="ANNUAL_RECAP_REPOSITORY[repo.repository_name]"
            class="text-default-600 block truncate text-xs"
          >
            {{ ANNUAL_RECAP_REPOSITORY[repo.repository_name] }}
          </span>
        </span>
        <span
          class="text-default-800 flex w-16 shrink-0 items-center justify-end gap-1 tabular-nums"
          title="star"
        >
          <KunIcon name="lucide:star" class="text-warning-600" />
          {{ repo.star_count.toLocaleString('en-US') }}
        </span>
        <span
          class="text-default-800 flex w-16 shrink-0 items-center justify-end gap-1 tabular-nums"
          :title="`${year} 年提交`"
        >
          <KunIcon name="lucide:git-commit-horizontal" class="text-info-600" />
          {{ repo.commit_count.toLocaleString('en-US') }}
        </span>
      </li>
    </ol>
    <p class="recap-rise text-default-600 text-xs" style="--i: 4">
      GitHub 上 kungal、KunMoe、next-moe 的公开仓库，按 star
      加今年提交数排序，不含 fork。star 是累计值。
    </p>
  </AnnualRecapPanel>
</template>
