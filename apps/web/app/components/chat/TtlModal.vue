<script setup lang="ts">
import { chatProblemMessage } from '#shared/utils/api/chat'
import { KUN_CHAT_TTL_OPTIONS } from '~/constants/chatGroup'

const props = defineProps<{ id: string; seconds: number }>()
const open = defineModel<boolean>({ default: false })

const act = useChatActions()
const set = async (seconds: number) => {
  const r = await act.setTTL(props.id, seconds)
  if (!r.ok) {
    useMessage(chatProblemMessage(r.problem), 'warn')
  }
}
</script>

<template>
  <KunModal v-model="open" title="自动删除" inner-class-name="w-full max-w-sm">
    <KunSelect
      :model-value="seconds"
      :options="KUN_CHAT_TTL_OPTIONS"
      label="之后发出的消息多久后消失"
      description="对双方都生效，以前的消息不受影响"
      @update:model-value="(v) => set(Number(v))"
    />
  </KunModal>
</template>
