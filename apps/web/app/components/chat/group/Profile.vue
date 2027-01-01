<script setup lang="ts">
import type {
  ChatConversation,
  ChatNotificationLevel
} from '#shared/types/chat'
import {
  KUN_CHAT_GROUP_ABOUT_LIMIT,
  KUN_CHAT_GROUP_TITLE_LIMIT,
  KUN_CHAT_ROLE_LABEL
} from '~/constants/chatGroup'
import { chatProblemMessage } from '#shared/utils/api/chat'
import { chatMayAdmin } from '~/utils/chatGroupModel'

const props = defineProps<{ conversation: ChatConversation }>()
const emit = defineEmits<{ close: [] }>()

const chat = useChatStore()
const act = useChatActions()
const groups = useChatGroupActions()

const c = computed(() => props.conversation)
const owner = computed(() => c.value.me.role === 'owner')
const staff = computed(() => !!c.value.me.staff)
const inside = computed(() => c.value.me.member !== false)
const mayEdit = computed(
  () =>
    (staff.value || !c.value.group?.suspended) &&
    (chatMayAdmin(c.value.me, 'change_info') ||
      !!c.value.group?.permissions.edit_info)
)
const mayTag = computed(
  () =>
    inside.value &&
    (c.value.me.role !== 'member' ||
      staff.value ||
      !!c.value.group?.permissions.edit_tag)
)
const address = computed(() =>
  chatGroupUrl(c.value.group?.handle ?? c.value.id)
)
const tagging = ref(false)

const editing = ref(false)
const title = ref('')
const about = ref('')
const busy = ref<'save' | 'photo' | 'leave' | null>(null)
const picker = ref<HTMLInputElement | null>(null)
const reporting = ref(false)

const startEditing = () => {
  title.value = c.value.title ?? ''
  about.value = c.value.about ?? ''
  editing.value = true
}

const save = async () => {
  busy.value = 'save'
  const ok = await groups.update(c.value.id, {
    title: title.value.trim(),
    about: about.value.trim()
  })
  busy.value = null
  if (ok) {
    editing.value = false
  }
}

const changePhoto = async (event: Event) => {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) {
    return
  }
  busy.value = 'photo'
  const r = await act.uploadPhoto(file)
  if (r.ok) {
    await groups.update(c.value.id, { photo_image_hash: r.data.image_hash })
  } else {
    useMessage(chatProblemMessage(r.problem), 'warn')
  }
  busy.value = null
}

const setLevel = (v: ChatNotificationLevel) =>
  act.setDialog(c.value.id, { notification_level: v }).then((r) => {
    if (!r.ok) {
      useMessage(chatProblemMessage(r.problem), 'warn')
    }
  })

const suspend = async () => {
  const on = !c.value.group?.suspended
  const sure = await useComponentMessageStore().alert(
    on ? '停用这个群？' : '恢复这个群？',
    on
      ? '停用后成员只能查看和退出，不能再发消息，也不会出现在公开群列表里。'
      : '成员可以重新发言。'
  )
  if (sure) {
    await groups.suspend(c.value.id, on)
  }
}

const dissolve = async () => {
  const sure = await useComponentMessageStore().alert(
    '以网站管理员身份解散这个群？',
    '群里的所有消息都会被删除，无法恢复。'
  )
  if (sure && (await groups.dissolve(c.value.id))) {
    emit('close')
    await navigateTo('/messages')
  }
}

const goodbye = async () => {
  const sure = owner.value
    ? await useComponentMessageStore().alert(
        '确定解散这个群吗？',
        '群里的所有消息都会被删除，无法恢复。想保留这个群，可以先在成员列表里把群主转让给别人。'
      )
    : await useComponentMessageStore().alert('确定退出这个群吗？')
  if (!sure) {
    return
  }
  busy.value = 'leave'
  const ok = owner.value
    ? await groups.dissolve(c.value.id)
    : await groups.leave(c.value.id)
  busy.value = null
  if (ok) {
    emit('close')
  }
}
</script>

<template>
  <div class="flex flex-col gap-5">
    <div class="flex items-center gap-4">
      <KunAvatar
        :user="{
          id: 0,
          name: conversation.title ?? '',
          avatar: conversation.photo_url ?? ''
        }"
        size="xl"
        :is-navigation="false"
      />
      <div class="min-w-0 flex-1">
        <p class="truncate text-lg font-semibold">{{ conversation.title }}</p>
        <p class="text-default-500 text-sm">
          {{ conversation.member_count }} 名成员 ·
          {{
            conversation.group?.visibility === 'public' ? '公开群' : '私密群'
          }}
          ·
          {{
            inside
              ? `你是${KUN_CHAT_ROLE_LABEL[conversation.me.role]}`
              : '你没有加入，正以网站管理员身份查看'
          }}
        </p>
      </div>
    </div>

    <form v-if="editing" class="flex flex-col gap-3" @submit.prevent="save">
      <KunInput
        v-model="title"
        label="群名"
        :maxlength="KUN_CHAT_GROUP_TITLE_LIMIT"
        :required="true"
      />
      <KunTextarea
        v-model="about"
        label="群简介"
        :maxlength="KUN_CHAT_GROUP_ABOUT_LIMIT"
      />
      <div class="flex justify-end gap-2">
        <KunButton variant="light" @click="editing = false">取消</KunButton>
        <KunButton
          color="primary"
          type="submit"
          :loading="busy === 'save'"
          :disabled="!title.trim()"
        >
          保存
        </KunButton>
      </div>
    </form>
    <template v-else>
      <p
        class="text-default-600 text-sm break-words whitespace-pre-wrap"
        :class="!conversation.about && 'text-default-500'"
      >
        {{ conversation.about || '这个群还没有简介' }}
      </p>
      <div v-if="mayEdit" class="flex flex-wrap gap-2">
        <KunButton size="sm" variant="flat" @click="startEditing">
          编辑资料
        </KunButton>
        <KunButton
          size="sm"
          variant="flat"
          :loading="busy === 'photo'"
          @click="picker?.click()"
        >
          更换头像
        </KunButton>
        <input
          ref="picker"
          type="file"
          accept="image/*"
          class="hidden"
          aria-label="选择群头像"
          @change="changePhoto"
        />
      </div>
    </template>

    <div
      v-if="conversation.group?.visibility === 'public'"
      class="border-default-200 flex items-center justify-between gap-3 rounded-lg border p-3"
    >
      <div class="min-w-0">
        <p class="text-sm font-medium">群链接</p>
        <p class="text-default-500 text-sm break-all">{{ address }}</p>
      </div>
      <KunCopy :text="address" name="复制" size="sm" variant="flat" />
    </div>

    <div
      v-if="mayTag"
      class="border-default-200 flex items-center justify-between gap-3 rounded-lg border p-3"
    >
      <div class="min-w-0">
        <p class="text-sm font-medium">我的标签</p>
        <p class="text-default-500 truncate text-sm">
          {{ conversation.me.tag || '还没有设置' }}
        </p>
      </div>
      <KunButton size="sm" variant="flat" @click="tagging = true">
        修改
      </KunButton>
    </div>

    <KunSwitch
      v-if="inside"
      :model-value="conversation.me.notification_level === 'mentions'"
      label="只在有人 @ 我或回复我时提醒"
      color="primary"
      @update:model-value="(v: boolean) => setLevel(v ? 'mentions' : 'all')"
    />

    <div
      v-if="staff"
      class="border-default-200 flex flex-col gap-2 rounded-lg border p-3"
    >
      <p class="text-sm font-medium">网站管理</p>
      <p class="text-default-500 text-xs">
        你的权限高于群主，操作会记进群的操作记录。
      </p>
      <div class="flex flex-wrap gap-2">
        <KunButton size="sm" variant="flat" color="warning" @click="suspend">
          {{ conversation.group?.suspended ? '恢复群聊' : '停用群聊' }}
        </KunButton>
        <KunButton
          v-if="!owner"
          size="sm"
          variant="flat"
          color="danger"
          @click="dissolve"
        >
          解散群聊
        </KunButton>
      </div>
    </div>

    <div
      v-if="inside"
      class="border-default-200 flex flex-wrap gap-2 border-t pt-4"
    >
      <KunButton
        size="sm"
        variant="flat"
        color="danger"
        :loading="busy === 'leave'"
        @click="goodbye"
      >
        {{ owner ? '解散群聊' : '退出群聊' }}
      </KunButton>
      <KunButton
        v-if="!owner"
        size="sm"
        variant="light"
        color="danger"
        @click="reporting = true"
      >
        举报群聊
      </KunButton>
    </div>

    <ChatGroupTagModal
      :id="conversation.id"
      :member="
        tagging ? { user_id: chat.model.me, tag: conversation.me.tag } : null
      "
      @done="tagging = false"
      @close="tagging = false"
    />
    <ChatReportModal
      :group-id="reporting ? conversation.id : null"
      :message="null"
      @close="reporting = false"
    />
  </div>
</template>
