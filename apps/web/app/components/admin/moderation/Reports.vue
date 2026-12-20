<script setup lang="ts">
import type { ReviewItem } from '#shared/utils/api/schemas'
import { trustOrigin } from '~/constants/trust'
import { toKunUser } from '~/utils/userRef'

const props = defineProps<{ item: ReviewItem }>()

const origin = computed(() => trustOrigin(props.item.opened_by))

const reasonCounts = computed(() => {
  const counts = new Map<string, number>()
  for (const r of props.item.reports) {
    const name = r.report_reason?.display_name ?? '已停用的理由'
    counts.set(name, (counts.get(name) ?? 0) + 1)
  }
  return [...counts].sort((a, b) => b[1] - a[1])
})

const reporterCount = computed(
  () => new Set(props.item.reports.map((r) => r.reporter.id)).size
)

const signals = computed(() => {
  const it = props.item
  const out: { label: string; hint: string }[] = []
  if (it.classifier_score != null) {
    out.push({
      label: `AI 认为有问题的把握 ${Math.round(it.classifier_score * 100)}%`,
      hint: '这是 AI 的判断，只作参考，最终以你的判断为准'
    })
  }
  if (it.severity != null) {
    out.push({
      label: `举报理由的严重程度 ${it.severity}`,
      hint: '数字越大，举报理由越严重（例如违法内容比灌水严重）'
    })
  }
  if (it.report_weight_sum) {
    out.push({
      label: `举报分量 ${it.report_weight_sum.toFixed(1)}`,
      hint: '每个举报人的分量不同：以往举报经常属实的人分量更高。分量越高，这条排得越靠前'
    })
  }
  if (it.reach_count != null) {
    out.push({
      label: `进入审核时约有 ${it.reach_count} 人看过`,
      hint: '看过的人越多，处理越要尽快'
    })
  }
  return out
})
</script>

<template>
  <div class="space-y-3">
    <div class="flex flex-wrap items-center gap-2 text-sm">
      <KunIcon :name="origin.icon" class="text-default-500 size-4" />
      <span class="font-medium">{{ origin.label }}</span>
      <template v-if="item.reports.length">
        <span class="text-default-500">
          · {{ reporterCount }} 人举报了 {{ item.reports.length }} 次
        </span>
        <KunChip
          v-for="[name, count] in reasonCounts"
          :key="name"
          size="xs"
          color="danger"
          variant="flat"
        >
          {{ name }}<template v-if="count > 1"> ×{{ count }}</template>
        </KunChip>
      </template>
    </div>

    <div v-if="signals.length" class="flex flex-wrap gap-1.5">
      <KunTooltip
        v-for="signal in signals"
        :key="signal.label"
        :text="signal.hint"
        position="top"
      >
        <KunChip size="xs" variant="flat">{{ signal.label }}</KunChip>
      </KunTooltip>
    </div>

    <!-- 420 of the 430 review items on prod are ai_text / community_forward:
         they carry no trust_report rows at all and put their evidence in
         context_note. Rendering only `reports` showed 「举报记录（0）」 and
         nothing else for 97.7% of the queue. -->
    <div v-if="item.context_note" class="space-y-1">
      <p class="text-default-500 text-xs">
        {{ item.reports.length ? '补充说明' : '为什么进入审核' }}
      </p>
      <p
        class="bg-default-100 text-default-700 rounded-lg p-2 text-sm break-words whitespace-pre-wrap"
      >
        {{ item.context_note }}
      </p>
    </div>
    <p v-else-if="!item.reports.length" class="text-default-400 text-sm">
      没有附带说明，请直接根据内容判断。
    </p>

    <ul v-if="item.reports.length" class="space-y-2">
      <li
        v-for="r in item.reports"
        :key="r.id"
        class="border-default-200 space-y-1.5 rounded-lg border p-2.5 text-sm"
      >
        <div class="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs">
          <UserHoverCard :user-id="r.reporter.id">
            <KunUserChip :user="toKunUser(r.reporter)" size="xs" />
          </UserHoverCard>
          <span class="text-default-500">举报理由：</span>
          <span class="font-medium">
            {{ r.report_reason?.display_name ?? '已停用的理由' }}
          </span>
          <KunTime
            :time="r.created_at"
            type="auto"
            class="text-default-400 ml-auto"
          />
        </div>
        <p
          v-if="r.note"
          class="text-default-700 break-words whitespace-pre-wrap"
        >
          “{{ r.note }}”
        </p>
        <KunAccordion v-if="r.snapshot" variant="light" size="sm">
          <KunAccordionItem
            :value="r.id"
            title="举报时看到的内容（内容后来被改过时有用）"
            icon="lucide:camera"
          >
            <pre
              class="text-default-600 bg-default-100 max-h-64 overflow-y-auto rounded p-2 text-xs break-words whitespace-pre-wrap"
              >{{ r.snapshot }}</pre
            >
          </KunAccordionItem>
        </KunAccordion>
      </li>
    </ul>
  </div>
</template>
