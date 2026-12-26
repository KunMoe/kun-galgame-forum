<script setup lang="ts">
import type { AnnualRecap } from '#shared/utils/api/schemas'

const props = defineProps<{ recap: AnnualRecap }>()

const counts = computed(() => props.recap.monthly_action_counts)
const peak = computed(() => Math.max(...counts.value))
const peakMonth = computed(() => counts.value.indexOf(peak.value))
const countedFrom = computed(() => {
  const [, month, day] = (props.recap.checkin?.counted_from_date ?? '').split(
    '-'
  )
  return month && day ? `${Number(month)} 月 ${Number(day)} 日` : ''
})
</script>

<template>
  <AnnualRecapPanel
    name="calendar"
    tone="info"
    mascot="checkin"
    mascot-alt="鲲踮着脚往日历上盖章"
  >
    <template v-if="recap.checkin">
      <p class="recap-rise text-lg" style="--i: 1">
        <AnnualRecapVoice text="今年{u}一共签到了" />
      </p>
      <p
        class="recap-rise text-default-900 text-5xl font-bold sm:text-6xl"
        style="--i: 2"
      >
        <AnnualRecapNumber :value="recap.checkin.checkin_count" />
        <span class="text-default-600 text-xl font-normal">天</span>
      </p>
      <p class="recap-rise text-default-600 text-sm" style="--i: 3">
        最长连续 {{ recap.checkin.longest_run_count }} 天。签到从
        {{ countedFrom }}起才有记录，更早的数不出来。
      </p>
    </template>

    <div v-if="peak > 0" class="recap-rise space-y-3" style="--i: 4">
      <p class="text-lg">
        <AnnualRecapVoice text="{u}最闹腾的月份是" />
        <span class="text-default-900 font-bold">{{ peakMonth + 1 }} 月</span>
      </p>
      <AnnualRecapMonthBars :counts="counts" unit="次" label="每月互动次数" />
      <p class="text-default-600 text-xs">
        发帖、评分、上传、编辑、答题、点赞都算一次互动
      </p>
    </div>
  </AnnualRecapPanel>
</template>
