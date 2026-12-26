<script setup lang="ts">
import type { AnnualRecap } from '#shared/utils/api/schemas'
import {
  ANNUAL_RECAP_TALKATIVE,
  recapNightText,
  recapPostCount,
  recapTalkTrait
} from '~/constants/annualRecap'

const props = defineProps<{ recap: AnnualRecap; ownerName: string }>()

const discussion = computed(() => props.recap.discussion)
const posts = computed(() => recapPostCount(discussion.value))
const trait = computed(() => recapTalkTrait(posts.value))
const isTalkative = computed(() => posts.value >= ANNUAL_RECAP_TALKATIVE)

const night = computed(() =>
  discussion.value.latest_night_at
    ? recapNightText(discussion.value.latest_night_at)
    : ''
)
</script>

<template>
  <AnnualRecapPanel
    name="discussion"
    :tone="isTalkative ? 'danger' : 'info'"
    :mascot="isTalkative ? 'talk-active' : 'talk-quiet'"
    :mascot-alt="isTalkative ? '鲲拿着大喇叭喊话' : '白花躲在猫咪玩偶后面'"
  >
    <h2
      class="recap-rise text-default-900 text-2xl leading-snug font-bold sm:text-3xl"
      style="--i: 1"
    >
      <AnnualRecapVoice :text="trait.before" />
      <span class="text-primary-700 mx-1 break-words">{{ ownerName }}</span>
      <AnnualRecapVoice :text="trait.after" />
    </h2>
    <dl
      v-if="posts > 0"
      class="recap-rise grid grid-cols-3 gap-3 text-left"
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
      class-name="recap-rise bg-white/60 hover:bg-white/90 dark:bg-white/10 dark:hover:bg-white/20 block rounded-2xl p-4 text-left transition-colors"
      style="--i: 3"
    >
      <span class="text-default-600 block text-sm">今年最热闹的话题</span>
      <span class="text-default-900 line-clamp-2 font-bold">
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
    <p v-if="night" class="recap-rise text-lg" style="--i: 4">
      <span class="text-default-900 font-bold">{{ night }}</span>
      <AnnualRecapVoice text="还在发言，{u}都不用睡觉的吗？" />
    </p>
  </AnnualRecapPanel>
</template>
