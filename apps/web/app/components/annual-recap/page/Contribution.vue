<script setup lang="ts">
import type { AnnualRecap } from '#shared/utils/api/schemas'

const props = defineProps<{
  contribution: NonNullable<AnnualRecap['contribution']>
}>()

const stats = computed(() =>
  [
    { label: '发布资源', value: props.contribution.resource_count },
    { label: '被下载', value: props.contribution.download_count },
    { label: '编辑条目', value: props.contribution.edit_count },
    { label: '出题', value: props.contribution.quiz_count }
  ].filter((s) => s.value > 0)
)

const line = computed(() => {
  if (props.contribution.download_count >= 1000) {
    return '数不清的人正在玩{u}搬来的游戏，今晚也有人在心里说谢谢。'
  }
  if (props.contribution.resource_count > 0) {
    return '每一份资源都有人等着，{u}搬的箱子鲲都看见了。'
  }
  return '条目能变得更准，是因为有{u}在悄悄修。'
})
</script>

<template>
  <AnnualRecapPanel
    name="contribution"
    tone="success"
    mascot="contribution"
    mascot-alt="琥珀抱着一摞包裹"
    reverse
  >
    <h2
      class="recap-rise text-default-900 text-2xl font-bold sm:text-4xl"
      style="--i: 1"
    >
      <AnnualRecapVoice
        :text="
          contribution.resource_count > 0
            ? '{u}今年给大家搬了好多东西'
            : '{u}今年悄悄帮了大家不少忙'
        "
      />
    </h2>
    <dl
      class="recap-rise grid grid-cols-2 gap-3 text-left *:last:odd:col-span-2"
      style="--i: 2"
    >
      <AnnualRecapStat
        v-for="stat in stats"
        :key="stat.label"
        :label="stat.label"
        :value="stat.value"
      />
    </dl>
    <p class="recap-rise text-lg" style="--i: 3">
      <AnnualRecapVoice :text="line" />
    </p>
  </AnnualRecapPanel>
</template>
