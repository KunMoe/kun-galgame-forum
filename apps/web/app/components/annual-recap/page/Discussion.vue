<script setup lang="ts">
import type { AnnualRecap } from '#shared/utils/api/schemas'
import { recapNightText, recapPostCount } from '~/constants/annualRecap'
import { TALKATIVE, talkLine } from '~/constants/annualRecapLines'

const props = defineProps<{ recap: AnnualRecap; ownerName: string }>()

const discussion = computed(() => props.recap.discussion)
const posts = computed(() => recapPostCount(discussion.value))
const isTalkative = computed(() => posts.value >= TALKATIVE)
const night = computed(() =>
  discussion.value.latest_night_at
    ? recapNightText(discussion.value.latest_night_at)
    : ''
)
</script>

<template>
  <AnnualRecapScene
    name="discussion"
    :speaker="isTalkative ? 'kun' : 'shirohana'"
    :figure="isTalkative ? 'talk-active' : 'talk-quiet'"
    :figure-alt="
      isTalkative ? '鲲把手拢在嘴边大喊' : '白花用猫咪玩偶挡着嘴偷看'
    "
    :line="talkLine(posts, ownerName)"
    side="right"
  >
    <AnnualRecapBig label="今年一共说了" :value="posts" unit="句" />
    <dl
      v-if="posts > 0"
      class="recap-rise grid grid-cols-3 gap-2.5 md:gap-3"
      style="--i: 2"
    >
      <AnnualRecapStat label="话题" :value="discussion.topic_count" />
      <AnnualRecapStat label="回复" :value="discussion.reply_count" />
      <AnnualRecapStat label="评论" :value="discussion.comment_count" />
    </dl>
    <KunLink
      v-if="discussion.hottest_topic"
      :to="`/topic/${discussion.hottest_topic.topic_id}`"
      color="default"
      underline="none"
      class-name="recap-rise recap-paper recap-paper-link text-foreground block rotate-[0.6deg] rounded-xl p-4 text-left shadow-md transition-colors"
      style="--i: 3"
    >
      <span class="text-default-600 block text-sm">今年最热闹的话题</span>
      <span class="line-clamp-2 font-bold md:text-lg">
        {{ discussion.hottest_topic.title }}
      </span>
      <span class="text-default-600 mt-1 flex items-center gap-4 text-sm">
        <span class="flex items-center gap-1">
          <KunIcon name="lucide:thumbs-up" />
          {{ discussion.hottest_topic.like_count }}
        </span>
        <span class="flex items-center gap-1">
          <KunIcon name="lucide:message-circle" />
          {{ discussion.hottest_topic.reply_count }}
        </span>
      </span>
    </KunLink>
    <p
      v-if="night"
      class="recap-rise recap-paper text-foreground flex -rotate-[0.6deg] items-center gap-3 self-start rounded-xl px-4 py-2.5 shadow-md"
      style="--i: 4"
    >
      <KunIcon name="lucide:moon-star" class="size-6 shrink-0 text-[#1d7be8]" />
      <span>
        <span class="font-bold">{{ night }}</span>
        还在说话。坏孩子，不用睡觉的吗？
      </span>
    </p>
  </AnnualRecapScene>
</template>
