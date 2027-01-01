<script setup lang="ts">
import type { ChatConversation } from '#shared/types/chat'

const props = defineProps<{
  conversation: ChatConversation
  disabled?: boolean
}>()

const act = useChatGroupActions()
const busy = ref(false)
const current = computed(() => props.conversation.group?.handle ?? '')
const draft = ref(current.value)
watch(current, (v) => (draft.value = v))

const wanted = computed(() => draft.value.trim().toLowerCase())
const ready = computed(
  () =>
    wanted.value !== current.value &&
    (!wanted.value || isChatHandle(wanted.value))
)

const save = async () => {
  if (current.value) {
    const sure = await useComponentMessageStore().alert(
      wanted.value ? '更换群链接？' : '取消群链接？',
      `${chatGroupUrl(current.value)} 会立即失效，别的群也可以用走这个名字。`
    )
    if (!sure) {
      return
    }
  }
  busy.value = true
  const ok = await act.update(props.conversation.id, { handle: wanted.value })
  busy.value = false
  if (ok) {
    useMessage(wanted.value ? '群链接已保存' : '群链接已取消', 'success')
  }
}
</script>

<template>
  <form class="flex flex-col gap-2" @submit.prevent="save">
    <ChatGroupHandleInput v-model="draft" :disabled="disabled || busy" />
    <div v-if="!disabled && wanted !== current" class="flex justify-end gap-2">
      <KunButton size="sm" variant="light" @click="draft = current">
        取消
      </KunButton>
      <KunButton
        size="sm"
        color="primary"
        type="submit"
        :loading="busy"
        :disabled="!ready"
      >
        保存链接
      </KunButton>
    </div>
  </form>
</template>
