<script setup lang="ts">
import { settle } from '#shared/utils/api/problem'
import type { TopicSectionRequest } from '#shared/utils/api/schemas'
import { problemMessage } from '#shared/utils/api/message'
import { toKunUser } from '~/utils/userRef'

const props = defineProps<{
  state: TopicSectionRequest['state']
}>()

const api = useApiClient()
const { sectionLabel } = useTopicSections()
const deciding = ref('')

const { data, problem, pending, refresh } = useKunApi(
  () => `admin-section-requests:${props.state}`,
  (client, { signal }) =>
    client.GET('/admin/section-requests', {
      params: { query: { state: props.state } },
      signal
    })
)
const items = computed(() => data.value?.items ?? [])

const decide = async (
  request: TopicSectionRequest,
  state: 'approved' | 'rejected'
) => {
  deciding.value = request.id
  const result = await settle(
    api.PATCH('/admin/section-requests/{section_request_id}', {
      params: { path: { section_request_id: request.id } },
      body: { state }
    })
  )
  deciding.value = ''
  if (!result.ok) {
    reportProblem(result.problem)
    return
  }
  useMessage(
    state === 'approved' ? '话题已移动，已通知作者' : '已拒绝，已通知作者',
    'success'
  )
  await Promise.all([refresh(), refreshAdminQueueCounts()])
}
</script>

<template>
  <div class="space-y-3">
    <KunNull v-if="problem" :description="problemMessage(problem)" />
    <AdminListSkeleton v-else-if="pending" />
    <KunNull
      v-else-if="!items.length"
      :description="state === 'pending' ? '没有待处理的申请' : '还没有记录'"
    />

    <KunCard
      v-for="request in items"
      :key="request.id"
      :is-hoverable="false"
      :is-transparent="false"
      content-class="space-y-2"
    >
      <div class="flex flex-wrap items-center gap-2">
        <KunLink :to="`/topic/${request.topic_id}`" class-name="font-medium">
          {{ request.topic_title || `话题 ${request.topic_id}` }}
        </KunLink>
        <span class="text-default-500 text-sm">
          {{ sectionLabel(request.from_section) }}
          <KunIcon name="lucide:arrow-right" class="mx-1 inline size-3" />
          {{ sectionLabel(request.to_section) }}
        </span>
      </div>
      <p v-if="request.reason" class="text-sm break-words">
        <span class="text-default-500">理由：</span>{{ request.reason }}
      </p>
      <div class="text-default-500 flex flex-wrap items-center gap-3 text-xs">
        <span v-if="request.requester" class="flex items-center gap-1">
          <KunAvatar :user="toKunUser(request.requester)" size="xs" />
          {{ request.requester.name ?? '已注销用户' }}
        </span>
        <span v-else class="flex items-center gap-1">
          <KunIcon name="lucide:bot" class="size-3.5" />
          AI 复查时认为放错了分区
        </span>
        <span>申请于 <KunTime :time="request.created_at" /></span>
        <span v-if="request.decided_at">
          处理于 <KunTime :time="request.decided_at" />
        </span>
      </div>
      <div v-if="request.state === 'pending'" class="flex justify-end gap-2">
        <KunButton
          size="sm"
          variant="light"
          color="danger"
          :disabled="!!deciding"
          @click="decide(request, 'rejected')"
        >
          拒绝，不移动
        </KunButton>
        <KunButton
          size="sm"
          color="primary"
          :loading="deciding === request.id"
          :disabled="!!deciding"
          @click="decide(request, 'approved')"
        >
          同意，移动话题
        </KunButton>
      </div>
    </KunCard>
  </div>
</template>
