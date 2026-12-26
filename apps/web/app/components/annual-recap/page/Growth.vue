<script setup lang="ts">
import type {
  AnnualSiteMetric,
  AnnualSiteReport
} from '#shared/utils/api/schemas'
import { ANNUAL_SITE_METRIC, recapGrowthText } from '~/constants/annualRecap'

const props = defineProps<{ report: AnnualSiteReport; year: number }>()

const selected = ref<AnnualSiteMetric>('user')
const current = computed(
  () =>
    props.report.growth.find((item) => item.metric === selected.value) ??
    props.report.growth[0]
)
</script>

<template>
  <AnnualRecapPanel
    name="growth"
    tone="success"
    mascot="growth"
    mascot-alt="白花给长得比自己还高的向日葵浇水"
  >
    <h2
      class="recap-rise text-default-900 text-2xl font-bold sm:text-3xl"
      style="--i: 1"
    >
      <AnnualRecapVoice text="有{u}在，鲲今年也长大了好多" />
    </h2>
    <div
      class="recap-rise grid grid-cols-2 gap-2 text-left *:last:odd:col-span-2 sm:grid-cols-3 sm:*:last:odd:col-span-3"
      style="--i: 2"
    >
      <button
        v-for="item in report.growth"
        :key="item.metric"
        type="button"
        :aria-pressed="current?.metric === item.metric"
        :class="
          cn(
            'cursor-pointer rounded-xl border-2 bg-white/60 px-3 py-2 text-left transition-colors dark:bg-white/10',
            current?.metric === item.metric
              ? 'border-success-500'
              : 'hover:border-success-300 border-transparent'
          )
        "
        @click="selected = item.metric"
      >
        <span class="text-default-600 block text-xs">
          新增{{ ANNUAL_SITE_METRIC[item.metric].label }}
        </span>
        <span class="text-default-900 block text-xl font-bold">
          <AnnualRecapNumber :value="item.new_count" />
        </span>
        <span
          v-if="recapGrowthText(item.new_count, item.last_year_count)"
          class="text-success-700 block text-xs"
        >
          {{ recapGrowthText(item.new_count, item.last_year_count) }}
        </span>
      </button>
    </div>
    <div v-if="current" class="recap-rise space-y-2" style="--i: 3">
      <AnnualRecapMonthBars
        :counts="current.monthly_counts"
        :unit="ANNUAL_SITE_METRIC[current.metric].unit"
        :label="`${year} 年每月新增${ANNUAL_SITE_METRIC[current.metric].label}`"
        color="success"
      />
      <p class="text-default-600 text-xs">
        每月新增{{ ANNUAL_SITE_METRIC[current.metric].label }}，累计
        {{ current.all_time_count.toLocaleString('en-US') }}
        {{ ANNUAL_SITE_METRIC[current.metric].unit
        }}{{ current.metric === 'user' ? '。账号在 NextMoe 各站通用' : '' }}
      </p>
    </div>
  </AnnualRecapPanel>
</template>
