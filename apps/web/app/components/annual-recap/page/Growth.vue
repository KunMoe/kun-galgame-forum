<script setup lang="ts">
import type {
  AnnualSiteMetric,
  AnnualSiteReport
} from '#shared/utils/api/schemas'
import { ANNUAL_SITE_METRIC, recapGrowthText } from '~/constants/annualRecap'
import { growthLine } from '~/constants/annualRecapLines'

const props = defineProps<{ report: AnnualSiteReport; year: number }>()

const selected = ref<AnnualSiteMetric>('user')
const current = computed(
  () =>
    props.report.growth.find((item) => item.metric === selected.value) ??
    props.report.growth[0]
)
</script>

<template>
  <AnnualRecapScene
    name="growth"
    speaker="shirohana"
    figure="growth"
    figure-alt="白花抱着小水壶，头上冒出一棵小芽"
    :line="growthLine()"
    side="right"
    is-dense
  >
    <div
      class="recap-rise grid grid-cols-3 gap-2 md:grid-cols-4"
      style="--i: 1"
    >
      <button
        v-for="item in report.growth"
        :key="item.metric"
        type="button"
        :aria-pressed="current?.metric === item.metric"
        :class="
          cn(
            'cursor-pointer rounded-xl border-2 border-dashed px-2.5 py-2 text-left transition-all md:px-3',
            current?.metric === item.metric
              ? 'recap-picked -rotate-1 border-white bg-(--recap-deep)'
              : 'border-(--recap-bar) bg-(--recap-sheet) hover:-rotate-1'
          )
        "
        @click="selected = item.metric"
      >
        <span class="text-default-600 block text-xs">
          新增{{ ANNUAL_SITE_METRIC[item.metric].label }}
        </span>
        <span class="block text-lg font-bold md:text-2xl">
          <AnnualRecapNumber :value="item.new_count" />
        </span>
        <span class="block text-xs font-semibold text-(--recap-accent)">
          {{
            recapGrowthText(item.new_count, item.last_year_count) ||
            '今年满一岁'
          }}
        </span>
      </button>
    </div>
    <div v-if="current" class="recap-rise space-y-2" style="--i: 2">
      <AnnualRecapMonthBars
        :counts="current.monthly_counts"
        :unit="ANNUAL_SITE_METRIC[current.metric].unit"
        :label="`${year} 年每月新增${ANNUAL_SITE_METRIC[current.metric].label}`"
      />
      <p class="recap-note inline-block text-sm">
        {{ year }} 年每月新增{{
          ANNUAL_SITE_METRIC[current.metric].label
        }}，累计
        {{ current.all_time_count.toLocaleString('en-US') }}
        {{ ANNUAL_SITE_METRIC[current.metric].unit
        }}{{ current.metric === 'user' ? '。账号在 NextMoe 各站通用' : '' }}
      </p>
    </div>
  </AnnualRecapScene>
</template>

<style scoped>
.recap-picked,
.recap-picked :deep(*) {
  color: white;
}
</style>
