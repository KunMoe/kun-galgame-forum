<script setup lang="ts">
import type { ChatScheduledMessage } from '#shared/types/chat'
import { KUN_CHAT_SCHEDULE_FAILURE } from '~/constants/chatGroup'

const props = defineProps<{ id: string }>()
const open = defineModel<boolean>({ default: false })
const emit = defineEmits<{ changed: [n: number] }>()

const act = useChatActions()
const items = ref<ChatScheduledMessage[] | null>(null)
const busy = ref<string | null>(null)

const load = async () => {
  const r = await act.scheduled(props.id)
  items.value = r?.items ?? []
  emit('changed', items.value.length)
}
watch(open, (v) => {
  if (v) {
    items.value = null
    void load()
  }
})

const drop = async (m: ChatScheduledMessage) => {
  busy.value = m.id
  await act.unschedule(m.id)
  busy.value = null
  await load()
}
const now = async (m: ChatScheduledMessage) => {
  busy.value = m.id
  await act.sendScheduled(m.id)
  busy.value = null
  await load()
}
</script>

<template>
  <KunModal v-model="open" title="定时消息" inner-class-name="w-full max-w-md">
    <div class="max-h-[60dvh] overflow-y-auto">
      <KunLoading v-if="!items" />
      <KunNull v-else-if="!items.length" description="没有等待发送的消息" />
      <div
        v-for="m in items"
        v-else
        :key="m.id"
        class="border-default-200 mb-2 flex flex-col gap-2 rounded-lg border p-3"
      >
        <p class="line-clamp-3 text-sm break-words">
          {{ m.text || '图片' }}
        </p>
        <p
          :class="
            cn('text-xs', m.failed_reason ? 'text-danger' : 'text-default-500')
          "
        >
          {{
            m.failed_reason
              ? `没有发出：${KUN_CHAT_SCHEDULE_FAILURE[m.failed_reason] ?? '发送失败'}`
              : `${formatDate(m.send_at, { isPrecise: true })} 发送`
          }}
        </p>
        <div class="flex justify-end gap-2">
          <KunButton
            size="sm"
            variant="light"
            color="danger"
            :disabled="busy === m.id"
            @click="drop(m)"
          >
            删除
          </KunButton>
          <KunButton
            size="sm"
            variant="flat"
            color="primary"
            :loading="busy === m.id"
            @click="now(m)"
          >
            现在发送
          </KunButton>
        </div>
      </div>
    </div>
  </KunModal>
</template>
