<script setup lang="ts">
import type { ReviewItemSummary } from '#shared/utils/api/schemas'
import {
  TRUST_REVIEW_STATE,
  TRUST_SUBJECT_STATE,
  trustKindLabel,
  trustOrigin
} from '~/constants/trust'
import { toKunUser } from '~/utils/userRef'

const props = defineProps<{
  item: ReviewItemSummary
  selected: boolean
}>()

defineEmits<{ select: [] }>()

const preview = computed(() => props.item.subject_preview)
const origin = computed(() => trustOrigin(props.item.opened_by))
const state = computed(() => TRUST_REVIEW_STATE[props.item.state])

const headline = computed(() => {
  const p = preview.value
  if (!p) {
    return (
      props.item.context_note ||
      `${trustKindLabel(props.item.subject_kind)} #${props.item.subject_id}`
    )
  }
  if (p.state === 'gone') {
    return '这条内容已经不存在了'
  }
  return (
    p.excerpt ||
    p.title ||
    `${trustKindLabel(props.item.subject_kind)} #${props.item.subject_id}`
  )
})
</script>

<template>
  <button
    type="button"
    :aria-current="selected ? 'true' : undefined"
    :class="
      cn(
        'block w-full rounded-lg border p-3 text-left transition-colors',
        selected
          ? 'border-primary bg-primary/10'
          : 'border-default-200 hover:bg-default-100'
      )
    "
    @click="$emit('select')"
  >
    <div class="flex items-center gap-1.5">
      <KunChip size="xs" color="secondary" variant="flat">
        {{ trustKindLabel(item.subject_kind) }}
      </KunChip>
      <KunChip
        v-if="preview && preview.state !== 'visible'"
        size="xs"
        variant="flat"
        :color="TRUST_SUBJECT_STATE[preview.state].color"
      >
        {{ TRUST_SUBJECT_STATE[preview.state].label }}
      </KunChip>
      <KunChip
        v-if="item.state !== 'pending'"
        size="xs"
        variant="flat"
        :color="state.color"
      >
        {{ state.label }}
      </KunChip>
      <KunTime
        :time="item.created_at"
        type="auto"
        class="text-default-400 ml-auto shrink-0 text-xs"
      />
    </div>

    <p
      v-if="preview?.title && preview.excerpt"
      class="mt-1.5 line-clamp-1 text-sm font-medium break-all"
    >
      {{ preview.title }}
    </p>
    <p
      :class="
        cn(
          'mt-1 line-clamp-2 text-sm break-all',
          preview?.state === 'gone' ? 'text-default-400' : 'text-default-700'
        )
      "
    >
      {{ headline }}
    </p>

    <div
      class="text-default-500 mt-2 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs"
    >
      <span class="flex items-center gap-1">
        <KunIcon :name="origin.icon" class="size-3.5" />
        {{ origin.label }}
      </span>
      <template v-if="preview?.creator">
        <span class="text-default-300">·</span>
        <KunUserChip
          :user="toKunUser(preview.creator)"
          size="xs"
          :is-navigation="false"
        />
      </template>
      <span
        v-if="preview?.parent_title"
        class="text-default-400 line-clamp-1 min-w-0 basis-full break-all"
      >
        在「{{ preview.parent_title }}」
      </span>
    </div>
  </button>
</template>
