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
      @update="(next: AnnualRecap) => (updated = next)"
    />
    <AnnualRecapAbsent
      v-else-if="isSignedOut"
      title="先登录才知道是哪只{u}"
      text="年终总结是一人一份的，登录之后鲲才能把{u}的那份翻出来。"
    >
      <KunButton @click="signIn">登录</KunButton>
    </AnnualRecapAbsent>
    <AnnualRecapAbsent
      v-else-if="isMissing"
      :title="`鲲没有找到{u}的 ${year} 年终总结`"
      text="年终总结只发给注册满一年、最近还常来玩的{u}。明年多来几次，鲲一定记得写。"
    >
      <KunButton v-if="id" :href="`/user/${id}`">去个人主页</KunButton>
    </AnnualRecapAbsent>
    <AnnualRecapAbsent
      v-else-if="problem"
      title="年终总结暂时打不开"
      text="鲲翻箱倒柜没有拿出来，{u}过一会儿再来试试。"
    >
      <KunButton @click="() => refresh()">重试</KunButton>
    </AnnualRecapAbsent>
    <div v-else class="flex min-h-dvh items-center justify-center">
      <KunLoading />
    </div>
  </div>
</template>
