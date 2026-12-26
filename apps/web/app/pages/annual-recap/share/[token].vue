<script setup lang="ts">
import { isMissingProblem } from '#shared/utils/api/problem'
import type { AnnualRecap } from '#shared/utils/api/schemas'

definePageMeta({
  layout: false,
  validate: (route) =>
    /^[A-Za-z0-9_-]{22}$/.test(String(route.params.token ?? ''))
})

const route = useRoute()
const token = computed(() => (route.params as { token: string }).token)

const { data, problem, refresh } = await useKunApi<AnnualRecap>(
  () => `annual-recap-shared:${token.value}`,
  (api, { signal }) =>
    api.GET('/annual-recaps/{share_token}', {
      params: { path: { share_token: token.value } },
      signal
    }),
  { critical: true }
)
useKunNotFound(
  () => isMissingProblem(problem.value),
  '这份年终总结不存在，或者已经不公开了'
)

// Shared by hand, so it must unfurl, but a person's year stays out of search.
useKunSeoMeta(() => ({
  title: data.value
    ? `${data.value.owner.name ?? ''} 的 ${data.value.year} 年终总结`
    : '年终总结',
  description:
    '在鲲 Galgame 论坛度过的一年：玩过的作品、写下的评分、说过的话。',
  indexable: false
}))
</script>

<template>
  <div>
    <AnnualRecapStory
      v-if="data"
      :recap="data"
      :is-owner="false"
      :place-key="token"
    />
    <AnnualRecapAbsent
      v-else-if="problem"
      title="年终总结暂时打不开"
      text="鲲翻了半天没有翻出来……才、才不是弄丢了！过一会儿再来。"
    >
      <KunButton @click="() => refresh()">重试</KunButton>
    </AnnualRecapAbsent>
    <div v-else class="flex min-h-dvh items-center justify-center">
      <KunLoading />
    </div>
  </div>
</template>
