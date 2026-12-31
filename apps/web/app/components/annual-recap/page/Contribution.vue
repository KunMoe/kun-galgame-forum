<script setup lang="ts">
import type { AnnualRecap } from '#shared/utils/api/schemas'
import { contributionLine } from '~/constants/annualRecapLines'

const props = defineProps<{
  contribution: NonNullable<AnnualRecap['contribution']>
}>()

const all = computed(() =>
  [
    {
      label: '发布了',
      name: '发布资源',
      value: props.contribution.resource_count,
      unit: '份资源'
    },
    {
      label: '资源被下载',
      name: '资源被下载',
      value: props.contribution.download_count,
      unit: '次'
    },
    {
      label: '编辑了',
      name: '编辑条目',
      value: props.contribution.edit_count,
      unit: '个条目'
    },
    {
      label: '出了',
      name: '出题',
      value: props.contribution.quiz_count,
      unit: '道题'
    }
  ].filter((s) => s.value > 0)
)
const lead = computed(() => all.value[0])
</script>

<template>
  <AnnualRecapScene
    name="contribution"
    speaker="kohaku"
    figure="contribution"
    figure-alt="琥珀单肩扛着纸箱，擦了擦汗"
    :line="contributionLine(contribution)"
  >
    <AnnualRecapBig
      v-if="lead"
      :label="`今年${lead.label}`"
      :value="lead.value"
      :unit="lead.unit"
    />
    <dl
      v-if="all.length > 1"
      class="recap-rise grid grid-cols-2 gap-2.5 *:last:odd:col-span-2 md:gap-3"
      style="--i: 2"
    >
      <AnnualRecapStat
        v-for="stat in all.slice(1)"
        :key="stat.name"
        :label="stat.name"
        :value="stat.value"
      />
    </dl>
  </AnnualRecapScene>
</template>
