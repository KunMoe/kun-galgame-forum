<script setup lang="ts">
import type { AnnualRecap } from '#shared/utils/api/schemas'
import { responseLine } from '~/constants/annualRecapLines'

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
</script>

<template>
  <AnnualRecapScene
    name="response"
    speaker="shirohana"
    figure="response"
    figure-alt="白花把一封粉色的信举到脸旁边"
    :line="responseLine(response)"
    is-tall
  >
    <AnnualRecapBig
      :label="received > 0 ? '今年收到了' : '今年送出去'"
      :value="received > 0 ? received : response.given_reaction_count"
      unit="份喜欢"
    />
    <dl
      class="recap-rise grid grid-cols-2 gap-2.5 *:last:odd:col-span-2 md:gap-3"
      style="--i: 2"
    >
      <AnnualRecapStat
        v-for="stat in stats"
        :key="stat.label"
        :label="stat.label"
        :value="stat.value"
      />
    </dl>
  </AnnualRecapScene>
</template>
