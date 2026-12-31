<script setup lang="ts">
import type { ChatInviteLink } from '#shared/types/chat'
import { KUN_CHAT_DURATION_OPTIONS } from '~/constants/chatGroup'

const props = defineProps<{ id: string }>()

const act = useChatGroupActions()
const person = useChatPerson()

const items = ref<ChatInviteLink[] | null>(null)
const duration = ref(0)
const approval = ref(false)
const limit = ref<number | null>(null)
const busy = ref(false)

const load = async () => {
  const r = await act.links(props.id)
  items.value = r?.items ?? []
}
onMounted(load)

const create = async () => {
  const until = untilFrom(duration.value)
  busy.value = true
  const link = await act.createLink(props.id, {
    requires_approval: approval.value,
    ...(limit.value ? { usage_limit: limit.value } : {}),
    ...(until ? { expires_at: until } : {})
  })
  busy.value = false
  if (link) {
    items.value = [link, ...(items.value ?? [])]
  }
}

const revoke = async (link: ChatInviteLink) => {
  const sure = await useComponentMessageStore().alert(
    '撤销这个邀请链接？',
    '撤销后别人不能再用它加入，已经加入的成员不受影响。'
  )
  if (sure && (await act.revokeLink(props.id, link.id))) {
    items.value = items.value?.filter((l) => l.id !== link.id) ?? null
  }
}

const describe = (l: ChatInviteLink) =>
  [
    l.usage_limit
      ? `已用 ${l.usage_count}/${l.usage_limit} 次`
      : `已用 ${l.usage_count} 次`,
    l.expires_at
      ? `${formatDate(l.expires_at, { isPrecise: true })} 过期`
      : '长期有效',
    l.requires_approval ? '需要审核' : '',
    `由 ${person(l.creator_id).name} 创建`
  ]
    .filter(Boolean)
    .join(' · ')
</script>

<template>
  <div class="flex flex-col gap-4">
    <div class="border-default-200 flex flex-col gap-3 rounded-lg border p-3">
      <div class="flex flex-col gap-3 sm:flex-row">
        <KunSelect
          v-model="duration"
          class-name="flex-1"
          :options="KUN_CHAT_DURATION_OPTIONS"
          label="有效期"
        />
        <KunNumberInput
          v-model="limit"
          class="flex-1"
          label="可用次数"
          placeholder="不限"
          :min="1"
          :max="10000"
        />
      </div>
      <div class="flex items-center justify-between gap-3">
        <KunSwitch v-model="approval" color="primary" label="加入前需要审核" />
        <KunButton color="primary" :loading="busy" @click="create">
          创建链接
        </KunButton>
      </div>
    </div>

    <KunLoading v-if="!items" />
    <KunNull v-else-if="!items.length" description="还没有邀请链接" />
    <ul v-else class="flex flex-col gap-2">
      <li
        v-for="l in items"
        :key="l.id"
        class="border-default-200 flex flex-col gap-2 rounded-lg border p-3"
      >
        <div class="flex items-center gap-2">
          <KunCopy
            :text="chatInviteUrl(l.code)"
            class-name="min-w-0 flex-1"
            size="sm"
          />
          <KunButton
            size="sm"
            variant="light"
            color="danger"
            @click="revoke(l)"
          >
            撤销
          </KunButton>
        </div>
        <p class="text-default-500 text-xs">{{ describe(l) }}</p>
      </li>
    </ul>
  </div>
</template>
