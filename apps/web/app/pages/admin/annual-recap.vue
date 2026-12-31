<script setup lang="ts">
import { problemMessage } from '#shared/utils/api/message'
import { toKunUser } from '~/utils/userRef'

definePageMeta({ middleware: 'permission', permissions: ['admin.dashboard'] })
useKunDisableSeo('年终总结')

const YEAR = 2026
const LIMIT = 20
const page = ref(1)

const { data: usage } = useKunApi('admin-annual-recap', (api, { signal }) =>
  api.GET('/admin/annual-recaps/{year}', {
    params: { path: { year: YEAR } },
    signal
  })
)
const { data, problem, pending, status } = useKunApi(
  () => `admin-annual-recap-feedback:${page.value}`,
  (api, { signal }) =>
    api.GET('/admin/annual-recaps/{year}/feedback', {
      params: {
        path: { year: YEAR },
        query: { page: page.value, limit: LIMIT }
      },
      signal
    })
)

const stats = computed(() =>
  usage.value
    ? [
        { label: '收到的人', value: usage.value.recap_count },
        { label: '看过', value: usage.value.viewed_count },
        { label: '公开', value: usage.value.public_count },
        { label: '抽过奖', value: usage.value.drawn_count },
        { label: '抽走的萌萌点', value: usage.value.drawn_moemoepoint },
        { label: '写了反馈', value: usage.value.recap_feedback_count }
      ]
    : []
)
const totalPage = computed(() =>
  data.value ? Math.max(1, pageCountOf(data.value.total, LIMIT)) : 1
)

const listStart = useTemplateRef('listStart')
const revealList = useRevealListStart(
  listStart,
  page,
  () => status.value === 'pending'
)
</script>

<template>
  <div class="w-full space-y-4">
    <h1 class="text-2xl font-bold">{{ YEAR }} 年终总结</h1>

    <dl class="grid grid-cols-2 gap-3 sm:grid-cols-3">
      <div
        v-for="stat in stats"
        :key="stat.label"
        class="border-default-200 rounded-lg border p-3"
      >
        <dt class="text-default-500 text-sm">{{ stat.label }}</dt>
        <dd class="text-2xl font-bold tabular-nums">
          {{ stat.value.toLocaleString('en-US') }}
        </dd>
      </div>
    </dl>

    <h2 ref="listStart" class="scroll-mt-20 text-xl font-bold">
      反馈和建议<KunPageLabel :page="page" />
    </h2>

    <AdminListSkeleton v-if="pending" />
    <KunNull v-else-if="problem" :description="problemMessage(problem)" />
    <KunNull v-else-if="!data?.items.length" description="还没有人写反馈" />

    <template v-else>
      <div
        v-for="item in data.items"
        :key="item.owner.id"
        class="border-default-200 space-y-2 rounded-lg border p-3"
      >
        <div class="flex items-center gap-2">
          <UserHoverCard :user-id="item.owner.id">
            <KunUserChip :user="toKunUser(item.owner)" size="sm" />
          </UserHoverCard>
          <KunTime
            :time="item.sent_at"
            type="datetime"
            show-year
            class="ml-auto text-xs"
          />
        </div>
        <p class="break-words whitespace-pre-wrap">{{ item.recap_feedback }}</p>
      </div>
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
