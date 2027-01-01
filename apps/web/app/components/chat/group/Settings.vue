<script setup lang="ts">
import type {
  ChatConversation,
  ChatGroupPermissions,
  ChatGroupSettingsPatch,
  ChatGroupVisibility
} from '#shared/types/chat'
import {
  KUN_CHAT_PERMISSION_ITEMS,
  KUN_CHAT_SLOW_MODE_OPTIONS,
  KUN_CHAT_TTL_OPTIONS
} from '~/constants/chatGroup'
import { chatProblemMessage } from '#shared/utils/api/chat'
import { chatCommands, chatMayAdmin } from '~/utils/chatGroupModel'

const props = defineProps<{ conversation: ChatConversation }>()

const act = useChatGroupActions()
const chatAct = useChatActions()
const busy = ref(false)

const group = computed(() => props.conversation.group)
const commands = computed(() => chatCommands(props.conversation.me))
const locked = computed(
  () =>
    busy.value ||
    !chatMayAdmin(props.conversation.me, 'change_info') ||
    (!!group.value?.suspended && !props.conversation.me.staff)
)

const save = async (patch: ChatGroupSettingsPatch) => {
  busy.value = true
  await act.update(props.conversation.id, patch)
  busy.value = false
}

const setTTL = async (seconds: number) => {
  const r = await chatAct.setTTL(props.conversation.id, seconds)
  if (!r.ok) {
    useMessage(chatProblemMessage(r.problem), 'warn')
  }
}

const setPermission = (key: keyof ChatGroupPermissions, on: boolean) =>
  save({ permissions: { [key]: on } })

const setVisibility = async (visibility: ChatGroupVisibility) => {
  if (visibility === 'private' && group.value?.handle) {
    const sure = await useComponentMessageStore().alert(
      '把这个群设为私密？',
      `群链接 ${chatGroupUrl(group.value.handle)} 会立即失效，别的群也可以用走这个名字。`
    )
    if (!sure) {
      return
    }
  }
  if (visibility === 'public') {
    const sure = await useComponentMessageStore().alert(
      '把这个群设为公开？',
      group.value?.history_visible_to_new_members
        ? '所有登录用户都能搜到并加入，而且加入后能看到群里以前的全部消息。不想公开以前的消息，请先关闭「新成员可以看到以前的消息」。'
        : '所有登录用户都能搜到并加入。'
    )
    if (!sure) {
      return
    }
  }
  await save({ visibility })
}
</script>

<template>
  <div v-if="group" class="flex flex-col gap-6">
    <KunInfo
      v-if="group.suspended"
      color="danger"
      title="这个群已被停用"
      description="群聊只能查看和退出，设置不能修改。"
    />

    <section class="flex flex-col gap-3">
      <h3 class="font-medium">加入方式</h3>
      <KunSwitch
        :model-value="group.visibility === 'public'"
        :disabled="locked || !commands"
        color="primary"
        label="公开群"
        :description="
          commands ? '所有登录用户都能搜到并加入' : '只有群主可以修改这一项'
        "
        @update:model-value="
          (v: boolean) => setVisibility(v ? 'public' : 'private')
        "
      />
      <ChatGroupHandle
        v-if="group.visibility === 'public' && commands"
        :conversation="conversation"
        :disabled="locked"
      />
      <KunSwitch
        v-if="group.visibility === 'public'"
        :model-value="group.join_requires_approval"
        :disabled="locked"
        color="primary"
        label="加入需要管理员审核"
        @update:model-value="
          (v: boolean) => save({ join_requires_approval: v })
        "
      />
      <KunSwitch
        :model-value="group.history_visible_to_new_members"
        :disabled="locked"
        color="primary"
        label="新成员可以看到以前的消息"
        description="只影响之后加入的人"
        @update:model-value="
          (v: boolean) => save({ history_visible_to_new_members: v })
        "
      />
    </section>

    <section class="flex flex-col gap-3">
      <h3 class="font-medium">普通成员可以</h3>
      <KunSwitch
        v-for="item in KUN_CHAT_PERMISSION_ITEMS"
        :key="item.key"
        :model-value="group.permissions[item.key]"
        :disabled="locked"
        color="primary"
        :label="item.label"
        @update:model-value="(v: boolean) => setPermission(item.key, v)"
      />
    </section>

    <section class="flex flex-col gap-3">
      <h3 class="font-medium">发言限制</h3>
      <KunSwitch
        :model-value="group.new_member_limits"
        :disabled="locked"
        color="primary"
        label="新成员入群 10 分钟内不能发图片和链接"
        @update:model-value="(v: boolean) => save({ new_member_limits: v })"
      />
      <KunSelect
        :model-value="group.slow_mode_seconds"
        :options="KUN_CHAT_SLOW_MODE_OPTIONS"
        :disabled="locked"
        label="慢速模式：每位成员两条消息之间的最短间隔"
        @update:model-value="(v) => save({ slow_mode_seconds: Number(v) })"
      />
      <KunSelect
        :model-value="conversation.message_ttl_seconds ?? 0"
        :options="KUN_CHAT_TTL_OPTIONS"
        :disabled="locked"
        label="自动删除：之后发出的消息多久后消失"
        @update:model-value="(v) => setTTL(Number(v))"
      />
    </section>
  </div>
  <KunLoading v-else />
</template>
