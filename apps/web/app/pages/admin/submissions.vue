<script setup lang="ts">
import type { WorkSubmissionSummary } from '#shared/utils/api/schemas'

definePageMeta({
  middleware: 'permission',
  permissions: ['galgame.claim.review']
})

useKunDisableSeo('Galgame 投稿审核')

const limit = 30

const queue = useTabQuery('pending', 'queue')
const queueState = computed(() =>
  queue.value === 'hidden' ? 'hidden' : 'pending'
)
const queueTabs = [
  { value: 'pending', textValue: '等待审核' },
  { value: 'hidden', textValue: '已下架' }
]

const { items, hasMore, loadingMore, loadMore, problem, pending, refresh } =
  useCursorList<WorkSubmissionSummary>(
    () => `work-submissions:queue:${queueState.value}`,
    (api, cursor, { signal }) =>
      api.GET('/work-submissions', {
        params: { query: { state: [queueState.value], limit, cursor } },
        signal
      })
  )
const { move } = useWorkSubmission()

const displayName = (row: WorkSubmissionSummary): string =>
  row.display_name || `作品 #${row.id}`

const coverImage = (row: WorkSubmissionSummary) =>
  row.work_summary.cover_sfw ?? row.work_summary.cover
const coverOf = (row: WorkSubmissionSummary) => coverImage(row)?.url ?? ''
const coverThumbhash = (row: WorkSubmissionSummary) =>
  coverImage(row)?.thumbhash ?? undefined

const factsOf = (row: WorkSubmissionSummary) =>
  [
    row.work_summary.maker?.display_name,
    row.work_summary.release_date
      ? `${row.work_summary.release_date} 发售`
      : null,
    `作品 ID ${row.id}`
  ].filter(Boolean)

const isActing = ref<Record<string, boolean>>({})

const previewWorkId = ref(0)
const previewState = ref('')
const isPreviewOpen = ref(false)

const openPreview = (row: WorkSubmissionSummary) => {
  previewWorkId.value = Number(row.id)
  previewState.value = row.state
  isPreviewOpen.value = true
}

type ReasonAction = 'declined' | 'hidden'

const REASON_COPY: Record<
  ReasonAction,
  { title: string; description: string; placeholder: string }
> = {
  declined: {
    title: '退回',
    description:
      '提交者会在站内消息里看到你写的原因，可以照着修改后重新提交。请写清楚哪里需要改。',
    placeholder: '例如：封面不是这部作品的；简介是机翻，请改通顺（必填）'
  },
  hidden: {
    title: '下架',
    description:
      '下架后所有人都看不到这个条目，适合重复、违法或恶意提交的内容。原因只留给管理员看，可以不填。',
    placeholder: '原因（可选）'
  }
}

const isReasonModalOpen = ref(false)
const reasonContext = ref<{
  action: ReasonAction
  target: WorkSubmissionSummary
} | null>(null)
const reasonText = ref('')

const reasonCopy = computed(() =>
  reasonContext.value ? REASON_COPY[reasonContext.value.action] : null
)

const openReasonModal = (
  action: ReasonAction,
  target: WorkSubmissionSummary
) => {
  reasonContext.value = { action, target }
  reasonText.value = ''
  isReasonModalOpen.value = true
}

const applyVerdict = async (
  row: WorkSubmissionSummary,
  state: 'live' | 'unban' | ReasonAction,
  note: string
) => {
  isActing.value = { ...isActing.value, [row.id]: true }
  const result = await move(row.id, state, { version: row.claim_version, note })
  isActing.value = { ...isActing.value, [row.id]: false }
  if (!result.ok) {
    reportProblem(result.problem)
    if (result.problem.status === 412) {
      refresh()
    }
    return
  }
  useMessage(
    {
      live: `《${displayName(row)}》已公开`,
      unban: `《${displayName(row)}》已恢复`,
      declined: `已退回《${displayName(row)}》`,
      hidden: `《${displayName(row)}》已下架`
    }[state],
    'success'
  )
  await Promise.all([refresh(), refreshAdminQueueCounts()])
}

const handleApprove = async (row: WorkSubmissionSummary) => {
  const ok = await useComponentMessageStore().alert(
    `通过《${displayName(row)}》？`,
    '通过后这个条目会立即公开，提交者会收到通知和 3 萌萌点奖励。'
  )
  if (ok) {
    await applyVerdict(row, 'live', '')
  }
}

const handleUnban = async (row: WorkSubmissionSummary) => {
  const ok = await useComponentMessageStore().alert(
    `恢复《${displayName(row)}》？`,
    '恢复后这个条目回到下架之前的状态。'
  )
  if (ok) {
    await applyVerdict(row, 'unban', '')
  }
}

const handleConfirmReason = async () => {
  const ctx = reasonContext.value
  if (!ctx) {
    return
  }
  const trimmed = reasonText.value.trim()
  if (ctx.action === 'declined' && !trimmed) {
    useMessage('请写一下退回的原因，提交者才知道怎么改', 'warn')
    return
  }
  isReasonModalOpen.value = false
  await applyVerdict(ctx.target, ctx.action, trimmed)
}
</script>

<template>
  <div class="w-full space-y-4">
    <KunHeader
      name="Galgame 投稿审核"
      description="用户提交的新 Galgame 会在这里等待审核。先点「预览」看一下内容，没问题就通过；需要修改就退回并写明原因；重复或恶意的提交可以直接下架。"
    />

    <KunTab v-model="queue" :items="queueTabs" variant="underlined" />

    <KunInfo
      v-if="problem"
      color="danger"
      title="加载失败"
      description="没能读取审核列表，请稍后刷新重试。"
    />

    <EditGalgameClaimRowSkeleton v-else-if="pending" />

    <div v-else-if="items.length" class="flex flex-col gap-3">
      <div
        v-for="row in items"
        :key="row.id"
        class="border-default-200 flex flex-col gap-3 rounded-lg border p-3 sm:flex-row sm:items-center"
      >
        <div
          v-if="coverOf(row)"
          class="w-17 shrink-0 overflow-hidden rounded-md"
        >
          <KunImage
            :src="coverOf(row)"
            alt=""
            :thumbhash="coverThumbhash(row)"
            aspect-ratio="5 / 7"
          />
        </div>
        <div
          v-else
          class="bg-default-100 flex aspect-[5/7] w-17 shrink-0 items-center justify-center rounded-md"
        >
          <KunIcon name="lucide:image-off" class="text-default-400" />
        </div>

        <div class="min-w-0 flex-1 space-y-1">
          <div class="flex flex-wrap items-center gap-2">
            <h3 class="truncate text-lg font-medium">
              {{ displayName(row) }}
            </h3>
            <KunChip
              size="xs"
              variant="flat"
              :color="galgameClaimStateBadge(row.state).color"
            >
              {{ galgameClaimStateBadge(row.state).label }}
            </KunChip>
            <KunChip
              v-if="row.work_summary.is_nsfw"
              size="xs"
              variant="flat"
              color="danger"
            >
              NSFW
            </KunChip>
          </div>
          <p class="text-default-500 text-sm">
            {{ factsOf(row).join(' · ') }}
          </p>
        </div>

        <div class="flex shrink-0 flex-wrap gap-2">
          <KunButton size="sm" variant="flat" @click="openPreview(row)">
            <KunIcon name="lucide:eye" />
            预览
          </KunButton>
          <KunButton
            v-if="queueState === 'hidden'"
            size="sm"
            color="success"
            :loading="isActing[row.id]"
            :disabled="isActing[row.id]"
            @click="handleUnban(row)"
          >
            恢复
          </KunButton>
          <template v-else>
            <KunButton
              size="sm"
              color="success"
              :loading="isActing[row.id]"
              :disabled="isActing[row.id]"
              @click="handleApprove(row)"
            >
              <KunIcon name="lucide:check" />
              通过
            </KunButton>
            <KunButton
              size="sm"
              color="warning"
              variant="flat"
              :disabled="isActing[row.id]"
              @click="openReasonModal('declined', row)"
            >
              退回修改
            </KunButton>
            <KunButton
              size="sm"
              color="danger"
              variant="light"
              :disabled="isActing[row.id]"
              @click="openReasonModal('hidden', row)"
            >
              下架
            </KunButton>
          </template>
        </div>
      </div>
    </div>

    <KunNull
      v-else
      :description="
        queueState === 'pending' ? '没有等待审核的投稿' : '没有被下架的条目'
      "
    />

    <KunButton
      v-if="hasMore"
      variant="flat"
      :loading="loadingMore"
      @click="loadMore"
    >
      加载更多
    </KunButton>

    <GalgamePreviewModal
      v-if="previewWorkId"
      v-model="isPreviewOpen"
      :work-id="previewWorkId"
      :claim-state="previewState"
    />

    <KunModal
      v-model="isReasonModalOpen"
      inner-class-name="w-full max-w-lg"
      :is-dismissable="false"
    >
      <div v-if="reasonContext && reasonCopy" class="space-y-4">
        <h3 class="text-xl font-medium">
          {{ reasonCopy.title }}《{{ displayName(reasonContext.target) }}》
        </h3>
        <p class="text-default-500 text-sm">{{ reasonCopy.description }}</p>

        <KunTextarea
          v-model="reasonText"
          :placeholder="reasonCopy.placeholder"
          :rows="4"
          :maxlength="1007"
          show-char-count
          :required="reasonContext.action === 'declined'"
        />

        <div class="flex justify-end gap-2">
          <KunButton variant="light" @click="isReasonModalOpen = false">
            取消
          </KunButton>
          <KunButton
            :color="reasonContext.action === 'declined' ? 'warning' : 'danger'"
            @click="handleConfirmReason"
          >
            确认{{ reasonCopy.title }}
          </KunButton>
        </div>
      </div>
    </KunModal>
  </div>
</template>
