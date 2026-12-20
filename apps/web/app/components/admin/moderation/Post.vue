<script setup lang="ts">
import { useElementSize } from '@vueuse/core'
import type { ContentDocument, UserRef } from '#shared/utils/api/schemas'
import { TRUST_SUBJECT_STATE } from '~/constants/trust'
import { toKunUser } from '~/utils/userRef'

const COLLAPSED_HEIGHT = 160

const props = withDefaults(
  defineProps<{
    label: string
    title?: string
    document: ContentDocument
    state: keyof typeof TRUST_SUBJECT_STATE
    author?: UserRef | null
    authoredAt?: string | null
    path?: string | null
    highlight?: boolean
    collapsible?: boolean
  }>(),
  {
    title: '',
    author: null,
    authoredAt: null,
    path: null,
    highlight: false,
    collapsible: false
  }
)

const body = useTemplateRef('body')
const { height } = useElementSize(body)
const isExpanded = ref(false)
const isTall = computed(
  () => props.collapsible && height.value > COLLAPSED_HEIGHT
)
const isClipped = computed(() => isTall.value && !isExpanded.value)
const isEmpty = computed(() => !props.document.children.length)
</script>

<template>
  <section
    :class="
      cn(
        'rounded-lg border p-3',
        highlight ? 'border-danger/40 bg-danger/5' : 'border-default-200'
      )
    "
  >
    <header class="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs">
      <span
        :class="
          cn(
            'font-semibold',
            highlight ? 'text-danger-600' : 'text-default-500'
          )
        "
      >
        {{ label }}
      </span>
      <KunChip
        v-if="state !== 'visible'"
        size="xs"
        variant="flat"
        :color="TRUST_SUBJECT_STATE[state].color"
      >
        {{ TRUST_SUBJECT_STATE[state].label }}
      </KunChip>
      <UserHoverCard v-if="author" :user-id="author.id">
        <KunUserChip :user="toKunUser(author)" size="xs" />
      </UserHoverCard>
      <KunTime
        v-if="authoredAt"
        :time="authoredAt"
        type="datetime"
        show-year
        class="text-default-400"
      />
      <KunLink
        v-if="path"
        :to="path"
        target="_blank"
        class-name="ml-auto inline-flex items-center gap-1 text-xs"
      >
        打开原页面
        <KunIcon name="lucide:external-link" class="size-3" />
      </KunLink>
    </header>

    <p v-if="title" class="mt-2 font-medium break-words">{{ title }}</p>

    <p v-if="isEmpty" class="text-default-400 mt-2 text-sm">（没有正文）</p>
    <div v-else :class="cn('mt-2 overflow-hidden', isClipped && 'max-h-40')">
      <div ref="body">
        <ContentDocument :document="document" compact />
      </div>
    </div>
    <KunButton
      v-if="isTall"
      size="xs"
      variant="light"
      color="primary"
      class-name="mt-1"
      @click="isExpanded = !isExpanded"
    >
      <KunIcon
        :name="isExpanded ? 'lucide:chevron-up' : 'lucide:chevron-down'"
      />
      {{ isExpanded ? '收起' : '展开全文' }}
    </KunButton>
  </section>
</template>
