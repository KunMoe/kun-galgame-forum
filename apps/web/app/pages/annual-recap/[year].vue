<script setup lang="ts">
import { isMissingProblem, settle } from '#shared/utils/api/problem'
import type { AnnualRecap } from '#shared/utils/api/schemas'

definePageMeta({
  layout: false,
  colorMode: 'light',
  validate: (route) => /^20\d{2}$/.test(String(route.params.year ?? ''))
})

const route = useRoute()
const year = computed(() => Number((route.params as { year: string }).year))

const { data, problem, refresh } = await useKunApi<AnnualRecap>(
  () => `annual-recap:${year.value}`,
  (api, { signal }) =>
    api.GET('/me/annual-recaps/{year}', {
      params: { path: { year: year.value } },
      signal
    })
)

const updated = ref<AnnualRecap | null>(null)
const recap = computed(() => updated.value ?? data.value)
const isSignedOut = computed(() => problem.value?.status === 401)
const isMissing = computed(() => isMissingProblem(problem.value))

const invited = useAnnualRecapInvite()
const api = useApiClient()
const markViewed = async () => {
  invited.value = null
  if (recap.value?.owner_state?.is_viewed === false) {
    await settle(
      api.PUT('/me/annual-recaps/{year}/view', {
        params: { path: { year: year.value } }
      })
    )
  }
}
onMounted(() => {
  watch(
    () => !!recap.value,
    (isLoaded) => {
      if (isLoaded) {
        void markViewed()
      }
    },
    { immediate: true }
  )
})

// The gate in cmd/annual-recap, in the reader's words.
const HOMEWORK = [
  {
    icon: 'lucide:calendar-days',
    title: '注册满 90 天',
    text: '急也没用，乖乖等着就好。'
  },
  {
    icon: 'lucide:sparkles',
    title: '萌萌点超过 100',
    text: '每天来签到，很快就攒够了。'
  },
  {
    icon: 'lucide:pencil-line',
    title: '发布过内容，或者签到满 10 天，或者收藏满 5 部',
    text: '话题、回复、评论、评分、资源、题目都算发布，标记也算收藏。'
  }
]

const signIn = () => startOAuthLogin({ returnTo: route.fullPath })

// Only its owner sees the recap here, but this is the address people copy.
const title = computed(() => `${year.value} 年终总结`)
useKunSeoMeta(() => ({
  title: title.value,
  description: `鲲 Galgame 论坛 ${year.value} 年终总结：这一年玩过的作品、写下的评分、说过的话，还有一个专属称号。登录就能看自己的那一份。`,
  ...recapOgCard('cover'),
  indexable: false
}))
useRecapPreview(() => title.value)
</script>

<template>
  <div>
    <AnnualRecapStory
      v-if="recap"
      :recap="recap"
      is-owner
      :place-key="String(year)"
      @update="(next: AnnualRecap) => (updated = next)"
    />
    <AnnualRecapAbsent v-else-if="isSignedOut" name="sign-in">
      <h1 class="recap-tag -rotate-1 self-start md:text-lg">
        {{ year }} 年终总结
      </h1>
      <p class="recap-card recap-taped p-4 pl-7 md:p-6 md:pl-9 md:text-xl">
        <AnnualRecapVoice
          text="一人一份，只给本人看。登录之后，属于{u}的那份才会翻出来。"
        />
      </p>
      <div class="flex flex-wrap gap-3">
        <KunButton size="lg" @click="signIn">登录</KunButton>
        <KunButton size="lg" color="default" href="/">回论坛</KunButton>
      </div>
    </AnnualRecapAbsent>
    <AnnualRecapAbsent v-else-if="isMissing" name="absent">
      <h1 class="recap-tag -rotate-1 self-start max-md:sr-only md:text-lg">
        {{ year }} 年终总结
      </h1>
      <p
        class="recap-display recap-sticker text-5xl leading-tight md:text-7xl xl:text-8xl"
      >
        明年再来
      </p>
      <section
        aria-label="明年的作业"
        class="recap-card space-y-2 px-4 pt-3 pb-6 md:space-y-3 md:px-6 md:pt-4 md:pb-7"
      >
        <h2 class="font-bold md:text-xl">留给明年的作业，三样都要做到</h2>
        <ol class="space-y-2">
          <li
            v-for="task in HOMEWORK"
            :key="task.title"
            class="flex items-start gap-3"
          >
            <KunIcon
              :name="task.icon"
              class="mt-0.5 size-5 shrink-0 text-(--recap-accent) md:size-6"
            />
            <span class="min-w-0">
              <span class="block font-semibold md:text-lg">
                {{ task.title }}
              </span>
              <span class="text-default-600 block text-sm max-md:hidden">
                {{ task.text }}
              </span>
            </span>
          </li>
        </ol>
      </section>
      <div class="flex flex-wrap gap-3">
        <KunButton size="lg" href="/topic">现在就去补作业</KunButton>
        <KunButton size="lg" color="default" href="/">回论坛</KunButton>
      </div>
    </AnnualRecapAbsent>
    <AnnualRecapAbsent v-else-if="problem" name="lost">
      <div class="flex flex-wrap gap-3">
        <KunButton size="lg" @click="() => refresh()">再翻一次</KunButton>
        <KunButton size="lg" color="default" href="/">回论坛</KunButton>
      </div>
    </AnnualRecapAbsent>
    <div v-else class="flex min-h-dvh items-center justify-center">
      <KunLoading />
    </div>
  </div>
</template>
