<script setup lang="ts">
import type { AnnualRecap } from '#shared/utils/api/schemas'

const props = defineProps<{ response: NonNullable<AnnualRecap['response']> }>()

const received = computed(
  () =>
    props.response.received_like_count + props.response.received_upvote_count
)
const stats = computed(() =>
  [
    { label: '收到喜欢', value: props.response.received_like_count },
    { label: '收到推', value: props.response.received_upvote_count },
    { label: '送出喜欢', value: props.response.given_reaction_count },
    { label: '收藏话题', value: props.response.favorited_topic_count }
  ].filter((s) => s.value > 0)
)

const line = computed(() => {
  if (received.value === 0) {
    return '光顾着给别人点赞，自己一个都没收到。{u}好笨，鲲来补一个 ♡'
  }
  if (props.response.given_reaction_count > received.value * 2) {
    return '送出去的比收到的多得多，{u}其实是个温柔的人吧。'
  }
  if (received.value >= 100) {
    return '被这么多人喜欢着，{u}可不许骄傲哦。'
  }
  return '每一颗心都是真的有人按下去的，{u}要好好收着。'
})
</script>

<template>
  <AnnualRecapPanel
    name="response"
    tone="danger"
    mascot="response"
    mascot-alt="白花用草帽接住一堆爱心"
  >
    <h2
      class="recap-rise text-default-900 text-2xl font-bold sm:text-3xl"
      style="--i: 1"
    >
      <template v-if="received > 0">
        <AnnualRecapVoice text="{u}收到了" />
        <span class="text-danger-700 mx-2 text-5xl sm:text-6xl">
          <AnnualRecapNumber :value="received" />
        </span>
        份喜欢
      </template>
      <AnnualRecapVoice v-else text="{u}把喜欢都送给了别人" />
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
