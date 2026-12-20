<script setup lang="ts">
import { settle } from '#shared/utils/api/problem'
import type { ReviewItem, ReviewItemPatch } from '#shared/utils/api/schemas'
import {
  TRUST_ACTION_EFFECT,
  trustActionsFor,
  type DispositionAction
} from '~/constants/trust'
import { toKunUser } from '~/utils/userRef'

const props = defineProps<{ item: ReviewItem }>()

const emit = defineEmits<{
  updated: [item: ReviewItem]
  decided: [item: ReviewItem]
}>()

const api = useApiClient()
const { reasons, load: loadReasons } = useReportReasons()
onMounted(loadReasons)

const verdict = ref<'violation' | 'fine' | null>(null)
const action = ref<DispositionAction>('hide')
const reasonCode = ref('')
const statement = ref('')
const isWorking = ref(false)

const actions = computed(() => trustActionsFor(props.item.subject_kind))
const chosen = computed(() =>
  actions.value.find((a) => a.value === action.value)
)

const actionOptions = computed(() =>
  actions.value.map((a) => ({
    value: a.value,
    label: a.label,
    icon: a.icon,
    description: `${TRUST_ACTION_EFFECT[a.effect].label}：${a.hint}`
  }))
)

const reasonOptions = computed(() =>
  reasons.value.map((r) => ({ value: r.key, label: r.display_name }))
)

const suggestedReason = computed(() => {
  const tally = new Map<string, number>()
  for (const r of props.item.reports) {
    if (r.report_reason) {
      tally.set(r.report_reason.key, (tally.get(r.report_reason.key) ?? 0) + 1)
    }
  }
  return [...tally].sort((a, b) => b[1] - a[1])[0]?.[0] ?? ''
})

watch(
  () => props.item.id,
  () => {
    verdict.value = null
    action.value = 'hide'
    reasonCode.value = suggestedReason.value
    statement.value = ''
  },
  { immediate: true }
)

const accountAdminURL = computed(
  () => `${useRuntimeConfig().public.oauthAdminUrl}/users`
)

const patch = async (body: ReviewItemPatch) => {
  isWorking.value = true
  const result = await settle(
    api.PATCH('/admin/review-items/{review_item_id}', {
      params: { path: { review_item_id: props.item.id } },
      body
    })
  )
  isWorking.value = false
  if (!result.ok) {
    reportProblem(result.problem)
    return null
  }
  return result.data
}

const claim = async () => {
  const updated = await patch({ state: 'claimed' })
  if (updated) {
    useMessage('已标记为你在处理，其他管理员会看到', 'success')
    emit('updated', updated)
  }
}

const submit = async () => {
  if (verdict.value === 'violation' && !reasonCode.value) {
    useMessage('请选择违规原因', 'warn')
    return
  }
  const note = statement.value.trim()
  const body: ReviewItemPatch =
    verdict.value === 'violation'
      ? {
          state: 'actioned',
          action: action.value,
          reason_code: reasonCode.value,
          ...(note ? { statement: note } : {})
        }
      : { state: 'dismissed' }
  const decided = await patch(body)
  if (decided) {
    useMessage(
      verdict.value === 'violation' ? '已处理' : '已驳回举报',
      'success'
    )
    emit('decided', decided)
  }
}

const submitLabel = computed(() => {
  if (verdict.value === 'fine') {
    return '确认：不违规，驳回举报'
  }
  return `确认：${chosen.value?.label ?? '处理'}`
})

defineExpose({ submit, canSubmit: computed(() => !!verdict.value) })
</script>

<template>
  <div class="space-y-4">
    <div class="flex flex-wrap items-center gap-2 text-sm">
      <template v-if="item.state === 'claimed' && item.claimant">
        <KunIcon name="lucide:user-check" class="text-primary size-4" />
        <UserHoverCard :user-id="item.claimant.id">
          <KunUserChip :user="toKunUser(item.claimant)" size="xs" />
        </UserHoverCard>
        <span class="text-default-500">正在处理这一条</span>
      </template>
      <template v-else>
        <span class="text-default-500">
          多人同时审核时，可以先标记一下，免得重复处理
        </span>
        <KunButton
          size="xs"
          variant="flat"
          color="primary"
          :loading="isWorking"
          @click="claim"
        >
          <KunIcon name="lucide:hand" />
          我来处理
        </KunButton>
      </template>
    </div>

    <div class="space-y-2">
      <p class="text-sm font-semibold">这条内容违规吗？</p>
      <div class="grid grid-cols-2 gap-2">
        <KunButton
          :variant="verdict === 'violation' ? 'solid' : 'bordered'"
          color="danger"
          full-width
          @click="verdict = 'violation'"
        >
          <KunIcon name="lucide:shield-alert" />
          违规
        </KunButton>
        <KunButton
          :variant="verdict === 'fine' ? 'solid' : 'bordered'"
          color="success"
          full-width
          @click="verdict = 'fine'"
        >
          <KunIcon name="lucide:shield-check" />
          不违规
        </KunButton>
      </div>
    </div>

    <template v-if="verdict === 'violation'">
      <KunRadioGroup
        v-model="action"
        :options="actionOptions"
        label="怎么处理？"
        variant="card"
        color="danger"
      />

      <KunButton
        v-if="action === 'escalate_idp' || action === 'restrict'"
        size="sm"
        variant="flat"
        color="danger"
        :href="accountAdminURL"
        target="_blank"
      >
        <KunIcon name="lucide:external-link" />
        打开 {{ nextmoe.admin }}
      </KunButton>

      <KunSelect
        v-model="reasonCode"
        :options="reasonOptions"
        label="违规原因"
        placeholder="请选择违规原因"
        :description="
          suggestedReason && reasonCode === suggestedReason
            ? '已按举报人选得最多的理由预先选好，可以修改'
            : undefined
        "
      />
      <KunTextarea
        v-model="statement"
        name="statement"
        label="备注（可选）"
        placeholder="写给以后查看这条记录的管理员，作者看不到"
        :rows="2"
        :maxlength="1000"
      />
    </template>

    <p v-else-if="verdict === 'fine'" class="text-default-500 text-sm">
      举报不成立，内容保持原样，作者不会收到任何通知。
    </p>

    <div v-if="verdict" class="flex items-center justify-end gap-2">
      <span class="text-default-400 hidden text-xs sm:inline">
        <KunKbd keys="Mod+Enter" /> 提交
      </span>
      <KunButton
        :color="verdict === 'violation' ? 'danger' : 'success'"
        :loading="isWorking"
        @click="submit"
      >
        {{ submitLabel }}
      </KunButton>
    </div>
  </div>
</template>
