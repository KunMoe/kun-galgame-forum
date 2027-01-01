<script setup lang="ts">
import type { ChatGroupVisibility } from '#shared/types/chat'
import {
  KUN_CHAT_GROUP_ABOUT_LIMIT,
  KUN_CHAT_GROUP_TITLE_LIMIT,
  KUN_CHAT_INVITE_BATCH
} from '~/constants/chatGroup'

const open = defineModel<boolean>({ default: false })

const act = useChatGroupActions()
const title = ref('')
const about = ref('')
const visibility = ref<ChatGroupVisibility>('private')
const handle = ref('')
const people = ref<KunUser[]>([])
const busy = ref(false)

const visibilityOptions: {
  label: string
  value: ChatGroupVisibility
  description: string
}[] = [
  {
    label: '私密群',
    value: 'private',
    description: '只能通过成员邀请或邀请链接加入'
  },
  {
    label: '公开群',
    value: 'public',
    description: '所有登录用户都能在公开群里搜到并加入'
  }
]

watch(open, (v) => {
  if (v) {
    title.value = ''
    about.value = ''
    visibility.value = 'private'
    handle.value = ''
    people.value = []
  }
})

const address = computed(() =>
  visibility.value === 'public' ? handle.value.trim() : ''
)

const submit = async () => {
  busy.value = true
  const r = await act.create({
    title: title.value.trim(),
    ...(about.value.trim() ? { about: about.value.trim() } : {}),
    visibility: visibility.value,
    ...(address.value ? { handle: address.value } : {}),
    member_ids: people.value.map((u) => String(u.id))
  })
  busy.value = false
  if (!r) {
    return
  }
  const text = inviteSummary(r.invited)
  if (text) {
    useMessage(text, 'info', 6000)
  }
  open.value = false
  await navigateTo(`/messages/${r.id}`)
}
</script>

<template>
  <KunModal v-model="open" title="新建群聊" inner-class-name="w-full max-w-md">
    <form class="flex flex-col gap-4" @submit.prevent="submit">
      <KunInput
        v-model="title"
        label="群名"
        :maxlength="KUN_CHAT_GROUP_TITLE_LIMIT"
        :required="true"
      />
      <KunTextarea
        v-model="about"
        label="群简介（可选）"
        :maxlength="KUN_CHAT_GROUP_ABOUT_LIMIT"
      />
      <KunRadioGroup
        v-model="visibility"
        :options="visibilityOptions"
        variant="card"
        aria-label="群类型"
      />
      <ChatGroupHandleInput v-if="visibility === 'public'" v-model="handle" />
      <ChatGroupPeoplePicker
        v-model="people"
        :limit="KUN_CHAT_INVITE_BATCH"
        label="邀请成员（可选）"
      />
      <div class="flex justify-end gap-2">
        <KunButton variant="light" @click="open = false">取消</KunButton>
        <KunButton
          color="primary"
          type="submit"
          :loading="busy"
          :disabled="!title.trim() || (!!address && !isChatHandle(address))"
        >
          创建
        </KunButton>
      </div>
    </form>
  </KunModal>
</template>
