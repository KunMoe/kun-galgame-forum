<script setup lang="ts">
import type { AnnualSiteReport } from '#shared/utils/api/schemas'
import { ANNUAL_RECAP_REPOSITORY } from '~/constants/annualRecap'
import { openSourceLine } from '~/constants/annualRecapLines'

defineProps<{ source: AnnualSiteReport['open_source']; year: number }>()
</script>

<template>
  <AnnualRecapScene
    name="open-source"
    speaker="ren"
    figure="open-source"
    figure-alt="莲单手托着笔记本电脑打字，斜着眼看过来"
    :line="openSourceLine()"
    is-dense
  >
    <dl class="recap-rise grid grid-cols-3 gap-2 md:gap-3" style="--i: 1">
      <AnnualRecapStat label="公开仓库" :value="source.repository_count" />
      <AnnualRecapStat label="star" :value="source.star_count" />
      <AnnualRecapStat :label="`${year} 提交`" :value="source.commit_count" />
    </dl>
    <ol
      class="recap-rise recap-paper text-foreground divide-default-200 divide-y rounded-xl px-4 py-1 text-sm shadow-md"
      style="--i: 2"
    >
      <li
        v-for="repo in source.repositories"
        :key="`${repo.repository_owner}/${repo.repository_name}`"
        class="flex items-center gap-3 py-1.5"
      >
        <span class="min-w-0 flex-1 md:flex md:items-baseline md:gap-2">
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
          class="flex w-16 shrink-0 items-center justify-end gap-1 tabular-nums"
          title="star"
        >
          <KunIcon name="lucide:star" class="text-warning-600" />
          {{ repo.star_count.toLocaleString('en-US') }}
        </span>
        <span
          class="flex w-16 shrink-0 items-center justify-end gap-1 tabular-nums"
          :title="`${year} 年提交`"
        >
          <KunIcon name="lucide:git-commit-horizontal" class="text-info-600" />
          {{ repo.commit_count.toLocaleString('en-US') }}
        </span>
      </li>
    </ol>
    <p
      class="recap-rise recap-paper text-foreground self-start rounded-md px-3 py-1 text-xs"
      style="--i: 3"
    >
      kungal、KunMoe、next-moe 的公开仓库，按 star 加今年提交数排序
    </p>
  </AnnualRecapScene>
</template>
