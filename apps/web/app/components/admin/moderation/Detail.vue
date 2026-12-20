<script setup lang="ts">
import type { ReviewAuthor, ReviewItem } from '#shared/utils/api/schemas'
import {
  TRUST_REVIEW_STATE,
  trustKindLabel,
  trustSubjectHref
} from '~/constants/trust'
import { toKunUser } from '~/utils/userRef'

const props = defineProps<{ item: ReviewItem }>()

const emit = defineEmits<{
  back: []
  updated: [item: ReviewItem]
  decided: [item: ReviewItem]
  showAuthorHistory: [author: ReviewAuthor]
}>()

const decision = useTemplateRef('decision')
defineExpose({
  submit: () => decision.value?.submit(),
  canSubmit: computed(() => decision.value?.canSubmit ?? false)
})

const isOpen = computed(
  () => props.item.state === 'pending' || props.item.state === 'claimed'
)

const href = computed(
  () =>
    props.item.subject?.page_path ??
    props.item.reports.find((r) => r.subject_url)?.subject_url ??
    trustSubjectHref(props.item.subject_kind, props.item.subject_id)
)
</script>

<template>
  <article class="space-y-5">
    <header class="flex flex-wrap items-center gap-2">
      <KunButton
        size="sm"
        variant="light"
        class-name="@3xl/kun-split:hidden"
        @click="emit('back')"
      >
        <KunIcon name="lucide:arrow-left" />
        返回列表
      </KunButton>
      <KunChip color="secondary" variant="flat">
        {{ trustKindLabel(item.subject_kind) }}
      </KunChip>
      <KunChip :color="TRUST_REVIEW_STATE[item.state].color" variant="flat">
        {{ TRUST_REVIEW_STATE[item.state].label }}
      </KunChip>
      <span class="text-default-400 text-xs">
        <KunTime :time="item.created_at" type="datetime" show-year />
        进入审核
      </span>
      <KunButton
        v-if="href"
        size="sm"
        variant="flat"
        :href="href"
        target="_blank"
        class-name="ml-auto"
      >
        <KunIcon name="lucide:external-link" />
        打开原页面
      </KunButton>
    </header>

    <section class="space-y-2">
      <h3 class="text-default-600 text-sm font-semibold">内容</h3>
      <AdminModerationSubject
        :kind="item.subject_kind"
        :subject="item.subject"
        :author="item.subject_preview?.creator"
        :href="href"
      />
    </section>

    <section class="space-y-2">
      <h3 class="text-default-600 text-sm font-semibold">为什么进入审核</h3>
      <AdminModerationReports :item="item" />
    </section>

    <section v-if="item.subject_author" class="space-y-2">
      <h3 class="text-default-600 text-sm font-semibold">
        {{ item.subject_kind === 'user' ? '这个用户' : '谁发的' }}
      </h3>
      <AdminModerationAuthor
        :author="item.subject_author"
        :is-user-subject="item.subject_kind === 'user'"
        @show-history="emit('showAuthorHistory', item.subject_author)"
      />
    </section>

    <section
      v-if="isOpen"
      class="border-default-200 space-y-2 rounded-xl border p-4"
    >
      <h3 class="text-base font-semibold">你的判断</h3>
      <AdminModerationDecision
        ref="decision"
        :item="item"
        @updated="emit('updated', $event)"
        @decided="emit('decided', $event)"
      />
    </section>

    <section
      v-else
      class="bg-default-100 flex flex-wrap items-center gap-2 rounded-xl p-4 text-sm"
    >
      <KunIcon name="lucide:circle-check-big" class="text-default-500 size-4" />
      <span>这一条已经处理完了，结果是</span>
      <KunChip :color="TRUST_REVIEW_STATE[item.state].color" size="sm">
        {{ TRUST_REVIEW_STATE[item.state].label }}
      </KunChip>
      <template v-if="item.decider">
        <span class="text-default-500">处理人</span>
        <UserHoverCard :user-id="item.decider.id">
          <KunUserChip :user="toKunUser(item.decider)" size="xs" />
        </UserHoverCard>
      </template>
      <KunTime
        v-if="item.decided_at"
        :time="item.decided_at"
        type="datetime"
        show-year
        class="text-default-400 text-xs"
      />
    </section>
  </article>
</template>
