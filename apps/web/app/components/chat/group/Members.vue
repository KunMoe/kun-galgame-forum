<script setup lang="ts">
import { watchDebounced } from '@vueuse/core'
import type { KunDropdownItem } from '@kungal/ui-vue'
import type { ChatConversation, ChatMember } from '#shared/types/chat'
import {
  KUN_CHAT_INVITE_BATCH,
  KUN_CHAT_ROLE_LABEL
} from '~/constants/chatGroup'
import { chatCommands, chatMayAdmin } from '~/utils/chatGroupModel'

const props = defineProps<{ conversation: ChatConversation }>()

const chat = useChatStore()
const act = useChatGroupActions()
const person = useChatPerson()

const id = computed(() => props.conversation.id)
const me = computed(() => props.conversation.me)
const commands = computed(() => chatCommands(me.value))
const mayInvite = computed(
  () =>
    me.value.member !== false &&
    !props.conversation.group?.suspended &&
    (chatMayAdmin(me.value, 'invite') ||
      !!props.conversation.group?.permissions.invite)
)
const mayTag = (m: ChatMember) =>
  m.user_id === chat.model.me
    ? me.value.role !== 'member' ||
      !!me.value.staff ||
      !!props.conversation.group?.permissions.edit_tag
    : chatMayAdmin(me.value, 'manage_tags')

const keyword = ref('')
const items = ref<ChatMember[]>([])
const cursor = ref<string | undefined>()
const loading = ref(false)
const inviting = ref(false)
const invited = ref<KunUser[]>([])
const punishing = ref<{ member: ChatMember; kind: 'restrict' | 'ban' } | null>(
  null
)

const load = async (more = false) => {
  loading.value = true
  const q = keyword.value.trim()
  const r = await act.members(id.value, {
    ...(q ? { q } : {}),
    ...(more && cursor.value ? { cursor: cursor.value } : {})
  })
  loading.value = false
  if (!r || q !== keyword.value.trim()) {
    return
  }
  items.value = more ? [...items.value, ...r.items] : r.items
  cursor.value = r.next_cursor
}
watchDebounced(keyword, () => void load(), { debounce: 300, maxWait: 1000 })
onMounted(() => void load())

const restricted = (m: ChatMember) =>
  !!m.restricted_until && Date.parse(m.restricted_until) > Date.now()

const menu = (m: ChatMember): KunDropdownItem[] => {
  const out: KunDropdownItem[] = []
  const mine = m.user_id === chat.model.me
  if (!mine && m.role !== 'member' && !commands.value) {
    return out
  }
  if (mayTag(m)) {
    out.push({ key: 'tag', label: '设置标签', icon: 'lucide:tag' })
  }
  if (mine) {
    return out
  }
  if (m.role === 'admin') {
    out.push(
      { key: 'rights', label: '管理员权限', icon: 'lucide:shield' },
      { key: 'demote', label: '取消管理员', icon: 'lucide:shield-off' }
    )
  } else if (m.role === 'member' && chatMayAdmin(me.value, 'add_admins')) {
    out.push({ key: 'rights', label: '设为管理员', icon: 'lucide:shield' })
  }
  if (commands.value && m.role !== 'owner') {
    out.push({ key: 'transfer', label: '转让群主', icon: 'lucide:crown' })
  }
  if (!chatMayAdmin(me.value, 'ban_members')) {
    return out
  }
  if (m.role === 'member') {
    out.push(
      restricted(m)
        ? { key: 'unrestrict', label: '解除禁言', icon: 'lucide:mic' }
        : { key: 'restrict', label: '禁言', icon: 'lucide:mic-off' }
    )
  }
  out.push(
    {
      key: 'remove',
      label: '移出群聊',
      icon: 'lucide:user-minus',
      color: 'danger'
    },
    { key: 'ban', label: '封禁', icon: 'lucide:ban', color: 'danger' }
  )
  return out
}

const drop = (userId: string) =>
  (items.value = items.value.filter((m) => m.user_id !== userId))

const patch = (userId: string, change: Partial<ChatMember>) =>
  (items.value = items.value.map((m) =>
    m.user_id === userId ? { ...m, ...change } : m
  ))

const tagging = ref<ChatMember | null>(null)
const appointing = ref<ChatMember | null>(null)
const changed = (m: ChatMember | null) => {
  if (m) {
    patch(m.user_id, m)
  }
  tagging.value = null
  appointing.value = null
}

const choose = async (m: ChatMember, key: string) => {
  const name = person(m.user_id).name
  const { alert } = useComponentMessageStore()
  switch (key) {
    case 'tag':
      tagging.value = m
      break
    case 'rights':
      appointing.value = m
      break
    case 'demote':
      changed(await act.updateMember(id.value, m.user_id, { role: 'member' }))
      break
    case 'transfer':
      if (
        (await alert(
          `把群主转让给 ${name}？`,
          me.value.role === 'owner'
            ? '转让后你会成为管理员，只有新群主能再转让回来。'
            : '现在的群主会变成管理员。'
        )) &&
        (await act.transfer(id.value, m.user_id))
      ) {
        await load()
      }
      break
    case 'unrestrict':
      if (await act.restrict(id.value, m.user_id, false)) {
        patch(m.user_id, { restricted_until: null })
      }
      break
    case 'remove':
      if (
        (await alert(
          `把 ${name} 移出群聊？`,
          m.role === 'owner'
            ? '群主会自动转给资历最老的管理员或成员。对方之后仍可以重新加入。'
            : '对方之后仍可以重新加入，想阻止对方回来请使用封禁。'
        )) &&
        (await act.removeMember(id.value, m.user_id))
      ) {
        await load()
      }
      break
    case 'restrict':
    case 'ban':
      punishing.value = { member: m, kind: key }
      break
  }
}

const punished = (until: string) => {
  const p = punishing.value
  if (p?.kind === 'ban') {
    drop(p.member.user_id)
  } else if (p) {
    patch(p.member.user_id, { restricted_until: until })
  }
  punishing.value = null
}

const adding = ref(false)
const invite = async () => {
  adding.value = true
  const r = await act.addMembers(
    id.value,
    invited.value.map((u) => String(u.id))
  )
  adding.value = false
  if (!r) {
    return
  }
  useMessage(inviteSummary(r.items), 'info', 6000)
  invited.value = []
  inviting.value = false
  await load()
}
</script>

<template>
  <div class="flex flex-col gap-3">
    <div class="flex items-center gap-2">
      <KunInput
        v-model="keyword"
        class-name="flex-1"
        placeholder="搜索成员"
        aria-label="搜索成员"
      />
      <KunButton
        v-if="mayInvite"
        variant="flat"
        color="primary"
        @click="inviting = !inviting"
      >
        邀请
      </KunButton>
    </div>

    <div
      v-if="inviting"
      class="border-default-200 flex flex-col gap-3 rounded-lg border p-3"
    >
      <ChatGroupPeoplePicker
        v-model="invited"
        :limit="KUN_CHAT_INVITE_BATCH"
        label="邀请谁加入"
      />
      <div class="flex justify-end">
        <KunButton
          size="sm"
          color="primary"
          :loading="adding"
          :disabled="!invited.length"
          @click="invite"
        >
          发出邀请
        </KunButton>
      </div>
    </div>

    <ul class="flex flex-col">
      <li
        v-for="m in items"
        :key="m.user_id"
        class="flex items-center gap-3 py-2"
      >
        <KunAvatar :user="person(m.user_id)" size="md" />
        <div class="min-w-0 flex-1">
          <p class="truncate text-sm font-medium">
            {{ person(m.user_id).name }}
          </p>
          <p v-if="restricted(m)" class="text-warning-600 text-xs">
            {{
              isForever(m.restricted_until)
                ? '已禁言'
                : `禁言至 ${formatDate(m.restricted_until!, { isPrecise: true })}`
            }}
          </p>
        </div>
        <KunChip
          v-if="m.role !== 'member' || m.tag"
          size="sm"
          variant="flat"
          :color="
            m.role === 'owner'
              ? 'warning'
              : m.role === 'admin'
                ? 'primary'
                : 'default'
          "
        >
          {{ m.tag || KUN_CHAT_ROLE_LABEL[m.role] }}
        </KunChip>
        <KunDropdown
          v-if="menu(m).length"
          :items="menu(m)"
          position="bottom-end"
          @select="(item) => choose(m, item.key)"
        >
          <template #trigger>
            <KunButton
              :is-icon-only="true"
              size="sm"
              variant="light"
              :aria-label="`管理 ${person(m.user_id).name}`"
            >
              <KunIcon name="lucide:ellipsis" class="size-4" />
            </KunButton>
          </template>
        </KunDropdown>
      </li>
    </ul>

    <KunLoading v-if="loading && !items.length" />
    <KunNull v-else-if="!items.length" description="没有找到成员" />
    <KunButton
      v-if="cursor"
      variant="light"
      size="sm"
      :loading="loading"
      @click="load(true)"
    >
      加载更多
    </KunButton>

    <ChatGroupTagModal
      :id="id"
      :member="tagging"
      @done="changed"
      @close="tagging = null"
    />
    <ChatGroupRightsModal
      :id="id"
      :member="appointing"
      :grantable="commands ? null : (me.admin_rights ?? null)"
      @done="changed"
      @close="appointing = null"
    />
    <ChatGroupPunishModal
      :id="id"
      :target="punishing"
      @done="punished"
      @close="punishing = null"
    />
  </div>
</template>
