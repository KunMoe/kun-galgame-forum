<script setup lang="ts">
import type { ChatMember } from '#shared/types/chat'
import { KUN_CHAT_TAG_LIMIT } from '~/constants/chatGroup'

const props = defineProps<{
  id: string
  member: Pick<ChatMember, 'user_id' | 'tag'> | null
}>()
const emit = defineEmits<{ close: []; done: [member: ChatMember] }>()

const chat = useChatStore()
const act = useChatGroupActions()
const person = useChatPerson()
const tag = ref('')
const busy = ref(false)

const open = computed({
  get: () => !!props.member,
  set: (v) => {
    if (!v) {
      emit('close')
    }
  }
})
const own = computed(() => props.member?.user_id === chat.model.me)

watch(
  () => props.member,
  (m) => (tag.value = m?.tag ?? '')
)

const save = async () => {
  if (!props.member) {
    return
  }
  busy.value = true
  const r = await act.updateMember(props.id, props.member.user_id, {
    tag: tag.value.trim()
  })
  busy.value = false
  if (r) {
    emit('done', r)
  }
}
</script>

<template>
  <KunModal
    v-model="open"
    :title="
      own ? '我的标签' : member ? `${person(member.user_id).name} 的标签` : ''
    "
    inner-class-name="w-full max-w-sm"
  >
    <form class="flex flex-col gap-4" @submit.prevent="save">
      <KunInput
        v-model="tag"
        label="标签"
        placeholder="例如：翻译、校对"
        :maxlength="KUN_CHAT_TAG_LIMIT"
        description="显示在群消息的名字旁边，留空就是去掉标签"
      />
      <div class="flex justify-end gap-2">
        <KunButton variant="light" @click="emit('close')">取消</KunButton>
        <KunButton color="primary" type="submit" :loading="busy">
          保存
        </KunButton>
      </div>
    </form>
  </KunModal>
</template>
