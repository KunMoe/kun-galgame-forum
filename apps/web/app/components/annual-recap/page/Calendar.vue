<script setup lang="ts">
import type { AnnualRecap } from '#shared/utils/api/schemas'
import { calendarLine } from '~/constants/annualRecapLines'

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
  <AnnualRecapScene
    name="calendar"
    speaker="kun"
    figure="calendar"
    figure-alt="鲲举着大红印章，吐了吐舌头"
    :line="calendarLine(recap.checkin?.checkin_count ?? 0)"
    is-tall
  >
    <AnnualRecapBig
      v-if="recap.checkin"
      label="今年来盖过章"
      :value="recap.checkin.checkin_count"
      unit="天"
    />
    <p
      v-if="recap.checkin"
      class="recap-rise recap-paper text-foreground self-start rounded-md px-3 py-1 text-sm"
      style="--i: 2"
    >
      最长连续 {{ recap.checkin.longest_run_count }} 天。签到从
      {{ countedFrom }}起才有记录。
    </p>
    <div v-if="peak > 0" class="recap-rise space-y-2" style="--i: 3">
      <AnnualRecapMonthBars :counts="counts" unit="次" label="每月互动次数" />
      <p
        class="recap-paper text-foreground inline-block rounded-md px-3 py-1 text-sm max-md:hidden"
      >
        最闹腾的是
        <span class="font-bold">{{ peakMonth + 1 }} 月</span>
        。发帖、评分、上传、编辑、答题、点赞都算一次。
      </p>
    </div>
  </AnnualRecapScene>
</template>
