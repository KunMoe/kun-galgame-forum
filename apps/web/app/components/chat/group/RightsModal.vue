<script setup lang="ts">
import type { ChatAdminRights, ChatMember } from '#shared/types/chat'
import {
  KUN_CHAT_ADMIN_RIGHT_ITEMS,
  KUN_CHAT_DEFAULT_RIGHTS
} from '~/constants/chatGroup'

const props = defineProps<{
  id: string
  member: ChatMember | null
  // The rights the caller may give away; null = all of them.
  grantable: ChatAdminRights | null
}>()
const emit = defineEmits<{ close: []; done: [member: ChatMember] }>()

const act = useChatGroupActions()
const person = useChatPerson()
const rights = ref<ChatAdminRights>({ ...KUN_CHAT_DEFAULT_RIGHTS })
const busy = ref(false)

const appointing = computed(() => props.member?.role !== 'admin')
const open = computed({
  get: () => !!props.member,
  set: (v) => {
    if (!v) {
      emit('close')
    }
  }
})
const may = (key: keyof ChatAdminRights) =>
  !props.grantable || props.grantable[key]

watch(
  () => props.member,
  (m) => {
    if (!m) {
      return
    }
    const from = m.admin_rights ?? KUN_CHAT_DEFAULT_RIGHTS
    rights.value = Object.fromEntries(
      KUN_CHAT_ADMIN_RIGHT_ITEMS.map(({ key }) => [key, from[key] && may(key)])
    ) as unknown as ChatAdminRights
  }
)

const save = async () => {
  if (!props.member) {
    return
  }
  busy.value = true
  const r = await act.updateMember(props.id, props.member.user_id, {
    ...(appointing.value ? { role: 'admin' } : {}),
    admin_rights: rights.value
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
      member
        ? appointing
          ? `设 ${person(member.user_id).name} 为管理员`
          : `${person(member.user_id).name} 的权限`
        : ''
    "
    inner-class-name="w-full max-w-sm"
  >
    <div class="flex flex-col gap-3">
      <KunSwitch
        v-for="item in KUN_CHAT_ADMIN_RIGHT_ITEMS"
        :key="item.key"
        v-model="rights[item.key]"
        color="primary"
        :disabled="!may(item.key)"
        :label="item.label"
      />
      <div class="flex justify-end gap-2 pt-2">
        <KunButton variant="light" @click="emit('close')">取消</KunButton>
        <KunButton color="primary" :loading="busy" @click="save">
          {{ appointing ? '设为管理员' : '保存' }}
        </KunButton>
      </div>
    </div>
  </KunModal>
</template>
