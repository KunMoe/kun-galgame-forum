<script setup lang="ts">
import {
  KUN_ADMIN_OVERVIEW_STATS_MODEL_ITEM,
  KUN_ADMIN_OVERVIEW_STATS_MODEL_MAP
} from '~/constants/admin'

definePageMeta({ middleware: 'permission', permissions: ['admin.dashboard'] })

const RANGES = [
  { value: '7', textValue: '最近 7 天' },
  { value: '30', textValue: '最近 30 天' },
  { value: '90', textValue: '最近 90 天' },
  { value: '365', textValue: '最近一年' }
]
const range = useTabQuery('7', 'days')
const selectedDays = computed(() =>
  RANGES.some((r) => r.value === range.value) ? Number(range.value) : 7
)

const { data: overview, pending: overviewPending } = useKunApi(
  'admin-overview',
  (client, { signal }) => client.GET('/admin/overview', { signal })
)
const { data: daily, pending: dailyPending } = useKunApi(
  () => `admin-overview-daily:${selectedDays.value}`,
  (client, { signal }) =>
    client.GET('/admin/overview/daily', {
      params: { query: { days: selectedDays.value } },
      signal
    })
)

const days = computed(() => daily.value?.items ?? [])

const allStats = computed(() => {
  const totals = overview.value
  if (!totals) return []
  return KUN_ADMIN_OVERVIEW_STATS_MODEL_ITEM.map((key) => ({
    name: key,
    label: KUN_ADMIN_OVERVIEW_STATS_MODEL_MAP[key].label,
    count: totals[key]
  }))
})

const totalStats = computed(() =>
  KUN_ADMIN_OVERVIEW_STATS_MODEL_ITEM.map((key) => ({
    name: key,
    label: KUN_ADMIN_OVERVIEW_STATS_MODEL_MAP[key].label,
    total: days.value.reduce((sum, day) => sum + day[key], 0)
  }))
)

useKunDisableSeo('数据统计')
</script>

<template>
  <div class="space-y-12">
    <KunHeader
      name="数据统计"
      description="全站内容一共有多少，以及每天新增了多少。今天的数字会晚几个小时才更新完整。"
    />

    <div class="space-y-3">
      <h2 class="text-xl font-semibold">总量</h2>
      <p class="text-default-500 text-sm">从建站到现在一共有多少</p>
      <div
        v-if="overviewPending"
        class="grid grid-cols-2 gap-3 lg:grid-cols-3 xl:grid-cols-5"
      >
        <KunSkeleton
          v-for="key in KUN_ADMIN_OVERVIEW_STATS_MODEL_ITEM"
          :key="key"
          height="5.5rem"
          rounded="lg"
        />
      </div>
      <div
        v-else-if="allStats.length"
        class="grid grid-cols-2 gap-3 lg:grid-cols-3 xl:grid-cols-5"
      >
        <KunCard
          :is-transparent="true"
          :is-hoverable="false"
          v-for="stat in allStats"
          :key="stat.name"
        >
          <p
            class="truncate text-sm font-medium text-gray-500 dark:text-gray-400"
          >
            {{ stat.label }}
          </p>
          <p class="text-2xl font-extrabold text-gray-900 dark:text-white">
            {{ stat.count.toLocaleString() }}
          </p>
        </KunCard>
      </div>
    </div>

    <div class="space-y-3">
      <div class="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h2 class="text-xl font-semibold">新增</h2>
          <p class="text-default-500 text-sm">选定时间内每一项新增了多少</p>
        </div>
        <KunTab v-model="range" :items="RANGES" variant="solid" size="sm" />
      </div>
      <div
        v-if="dailyPending"
        class="grid grid-cols-2 gap-3 lg:grid-cols-3 xl:grid-cols-5"
      >
        <KunSkeleton
          v-for="key in KUN_ADMIN_OVERVIEW_STATS_MODEL_ITEM"
          :key="key"
          height="7rem"
          rounded="lg"
        />
      </div>
      <div v-else class="grid grid-cols-2 gap-3 lg:grid-cols-3 xl:grid-cols-5">
        <KunCard
          :is-transparent="true"
          :is-hoverable="false"
          v-for="stat in totalStats"
          :key="stat.name"
        >
          <p
            class="truncate text-sm font-medium text-gray-500 dark:text-gray-400"
          >
            {{ stat.label }}
          </p>
          <p
            class="flex items-center gap-3 text-2xl font-extrabold text-gray-900 dark:text-white"
          >
            <KunIcon
              v-if="stat.total > 0"
              name="lucide:trending-up"
              class-name="text-success-600"
            />
            <span>{{ stat.total.toLocaleString() }}</span>
          </p>
          <p class="mt-1 text-xs text-gray-400 dark:text-gray-500">
            最近 {{ selectedDays }} 天新增
          </p>
        </KunCard>
      </div>
    </div>

    <div class="space-y-3">
      <h2 class="text-xl font-semibold">每天新增的变化</h2>
      <p class="text-default-500 text-sm">
        每条线是一项内容每天新增的数量，点图例可以隐藏某一项
      </p>
      <KunCard :is-transparent="true" :is-hoverable="false">
        <KunSkeleton v-if="dailyPending" height="20rem" rounded="lg" />
        <AdminOverviewChart v-else-if="days.length" :data="days" />
      </KunCard>
    </div>
  </div>
</template>
