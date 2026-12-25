<script setup lang="ts">
import type { ChatMember } from '#shared/types/chat'
import { KUN_CHAT_DURATION_OPTIONS } from '~/constants/chatGroup'

const props = defineProps<{
  id: string
  target: { member: ChatMember; kind: 'restrict' | 'ban' } | null
}>()
const emit = defineEmits<{ close: []; done: [until: string] }>()

const act = useChatGroupActions()
const person = useChatPerson()

const duration = ref(0)
const reason = ref('')
const deleteHours = ref(0)
const busy = ref(false)

const deleteOptions = [
  { value: 0, label: '不删除' },
  { value: 1, label: '最近 1 小时' },
  { value: 24, label: '最近 1 天' },
  { value: 168, label: '最近 7 天' }
]

const open = computed({
  get: () => !!props.target,
  set: (v) => {
    if (!v) {
      emit('close')
    }
  }
})
const ban = computed(() => props.target?.kind === 'ban')
const name = computed(() =>
  props.target ? person(props.target.member.user_id).name : ''
)

watch(
  () => props.target,
  () => {
    duration.value = ban.value ? 0 : (KUN_CHAT_DURATION_OPTIONS[0]?.value ?? 0)
    reason.value = ''
    deleteHours.value = 0
  }
)

const submit = async () => {
  if (!props.target) {
    return
  }
  const userId = props.target.member.user_id
  const until = untilFrom(duration.value)
  busy.value = true
  const ok = ban.value
    ? await act.ban(props.id, {
        user_id: userId,
        ...(reason.value.trim() ? { reason: reason.value.trim() } : {}),
        ...(until ? { expires_at: until } : {}),
        ...(deleteHours.value ? { delete_hours: deleteHours.value } : {})
      })
    : await act.restrict(props.id, userId, true, until)
  busy.value = false
  if (ok) {
    emit('done', until ?? '9999-12-31T00:00:00Z')
  }
}
</script>

<template>
  <KunModal
    v-model="open"
    :title="ban ? `封禁 ${name}` : `禁言 ${name}`"
    :description="
      ban
        ? '对方会被移出群聊，并且不能通过任何方式重新加入。'
        : '禁言期间对方不能发消息和回应，退群再加入也不会解除。'
    "
    inner-class-name="w-full max-w-sm"
  >
    <div class="flex flex-col gap-3">
      <KunSelect
        v-model="duration"
        :options="KUN_CHAT_DURATION_OPTIONS"
        label="时长"
      />
      <template v-if="ban">
        <KunSelect
          v-model="deleteHours"
          :options="deleteOptions"
          label="同时删除对方的消息"
        />
        <KunInput
          v-model="reason"
          label="原因（可选，只有管理员能看到）"
          :maxlength="200"
        />
      </template>
      <div class="flex justify-end gap-2">
        <KunButton variant="light" @click="emit('close')">取消</KunButton>
        <KunButton color="danger" :loading="busy" @click="submit">
          {{ ban ? '封禁' : '禁言' }}
        </KunButton>
      </div>
    </div>
  </KunModal>
</template>
