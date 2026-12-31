<script setup lang="ts">
import { ANNUAL_RECAP_PERSONA } from '~/constants/annualRecap'
import { getRankClasses } from '~/components/ranking/pageData'
import { toKunUser } from '~/utils/userRef'

definePageMeta({
  validate: (route) => /^20\d{2}$/.test(String(route.params.year ?? ''))
})

const LIMIT = 30

const route = useRoute()
const year = computed(() => Number((route.params as { year: string }).year))
const page = usePageQuery()
const { id } = storeToRefs(usePersistUserStore())

const { data, problem, pending, status } = useKunApi(
  () => `annual-recap-ranking:${year.value}:${page.value}`,
  (api, { signal }) =>
    api.GET('/annual-recap-rankings/{year}', {
      params: {
        path: { year: year.value },
        query: { page: page.value, limit: LIMIT }
      },
      signal
    })
)

const totalPage = computed(() =>
  data.value ? Math.max(1, pageCountOf(data.value.total, LIMIT)) : 1
)
const isSignedOut = computed(() => problem.value?.status === 401)
const signIn = () => startOAuthLogin({ returnTo: route.fullPath })

const listStart = useTemplateRef('listStart')
const revealList = useRevealListStart(
  listStart,
  page,
  () => status.value === 'pending'
)

const title = computed(() => `${year.value} Galgame 指数排行榜`)
useKunSeoMeta(() => ({
  title: title.value,
  description: `鲲 Galgame 论坛 ${year.value} 年的 Galgame 指数排行榜，按游玩、收藏、品鉴、交流、贡献和羁绊综合计算。`,
  ...recapOgCard('cover'),
  indexable: false
}))
useRecapPreview(() => title.value)
</script>

<template>
  <div class="mx-auto w-full max-w-3xl space-y-4">
    <div ref="listStart" class="flex scroll-mt-20 items-center gap-4">
      <img
        src="/annual-recap/index.webp"
        alt=""
        class="h-28 w-auto shrink-0 select-none"
        draggable="false"
      />
      <div class="space-y-1">
        <h1 class="text-2xl font-bold">{{ year }} Galgame 指数排行榜</h1>
        <p class="text-default-600 text-sm">
          按这一年的游玩、收藏、品鉴、交流、贡献和羁绊综合计算，满分
          1007。只包含收到年终总结的群友。
        </p>
        <KunLink :to="`/annual-recap/${year}`" size="sm">
          看自己的年终总结
        </KunLink>
      </div>
    </div>

    <RankingListSkeleton v-if="pending" />
    <KunNull v-else-if="isSignedOut" description="登录之后才能看排行榜">
      <KunButton @click="signIn">登录</KunButton>
    </KunNull>
    <KunNull v-else-if="problem" description="排行榜暂时打不开，过一会儿再来" />
    <KunNull v-else-if="!data?.items.length" description="这一年还没有排行榜" />

    <template v-else>
      <ol class="space-y-2">
        <li v-for="entry in data.items" :key="entry.owner.id">
          <KunLink
            color="default"
            underline="none"
            :to="`/user/${entry.owner.id}`"
            :class-name="
              cn(
                'flex items-center gap-3 rounded-xl border p-3 transition-colors',
                getRankClasses(entry.ranking - 1),
                Number(entry.owner.id) === id && 'ring-primary ring-2'
              )
            "
          >
            <span
              class="text-default-600 w-10 shrink-0 text-center text-lg font-bold tabular-nums"
            >
              {{ entry.ranking }}
            </span>
            <KunAvatar
              :user="toKunUser(entry.owner)"
              size="md"
              :is-navigation="false"
            />
            <span class="min-w-0 flex-1">
              <span class="block truncate font-semibold">
                {{ toKunUser(entry.owner).name }}
              </span>
              <span class="text-default-600 block text-xs">
                {{ ANNUAL_RECAP_PERSONA[entry.persona].title }}
              </span>
            </span>
            <span class="text-secondary-700 text-xl font-bold tabular-nums">
              {{ entry.index_score }}
            </span>
          </KunLink>
        </li>
      </ol>
      <KunPagination
        v-if="totalPage > 1"
        v-model:current-page="page"
        :total-page="totalPage"
        :is-loading="status === 'pending'"
        @update:current-page="revealList"
      />
    </template>
  </div>
</template>
