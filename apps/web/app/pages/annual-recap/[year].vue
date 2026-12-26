<script setup lang="ts">
import { isMissingProblem, settle } from '#shared/utils/api/problem'
import type { AnnualRecap } from '#shared/utils/api/schemas'

definePageMeta({
  layout: false,
  validate: (route) => /^20\d{2}$/.test(String(route.params.year ?? ''))
})

const route = useRoute()
const year = computed(() => Number((route.params as { year: string }).year))
const { id } = storeToRefs(usePersistUserStore())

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

const signIn = () => startOAuthLogin({ returnTo: route.fullPath })

useKunDisableSeo(`${year.value} 年终总结`)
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
    <AnnualRecapAbsent
      v-else-if="isSignedOut"
      title="先登录，鲲才知道是哪一只{u}"
      text="一人一份，可不能乱拿。登录之后，鲲再把属于{u}的那份翻出来。"
    >
      <KunButton @click="signIn">登录</KunButton>
    </AnnualRecapAbsent>
    <AnnualRecapAbsent
      v-else-if="isMissing"
      :title="`噗，{u}没有 ${year} 年终总结`"
      text="只有注册满一年、最近还常来玩的人才有哦。{U}，明年多来几次的话，鲲就考虑写一份。"
    >
      <KunButton v-if="id" :href="`/user/${id}`">去个人主页</KunButton>
    </AnnualRecapAbsent>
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
