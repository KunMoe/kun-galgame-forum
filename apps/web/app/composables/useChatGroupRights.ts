import type { ChatConversation, ChatGroupPermissions } from '#shared/types/chat'
import { isChatAdmin } from '~/utils/chatGroupModel'

// What the caller may do in the open conversation right now. A direct
// conversation allows everything; the server still decides.
export const useChatGroupRights = (
  conversation: Ref<ChatConversation | null>
) => {
  const now = ref(Date.now())
  let clock: ReturnType<typeof setInterval> | null = null

  const me = computed(() => conversation.value?.me)
  const group = computed(() => conversation.value?.group ?? null)
  const admin = computed(() => !!me.value && isChatAdmin(me.value.role))

  const waitSeconds = computed(() => {
    const at = me.value?.next_send_at
    return at ? Math.max(0, Math.ceil((Date.parse(at) - now.value) / 1000)) : 0
  })
  const restricted = computed(() => {
    const until = me.value?.restricted_until
    return !!until && Date.parse(until) > now.value
  })

  const stop = () => {
    if (clock) {
      clearInterval(clock)
      clock = null
    }
  }
  watch(
    () => [me.value?.next_send_at, me.value?.restricted_until],
    () => {
      now.value = Date.now()
      if (waitSeconds.value || restricted.value) {
        clock ??= setInterval(() => {
          now.value = Date.now()
          if (!waitSeconds.value && !restricted.value) {
            stop()
          }
        }, 1000)
      }
    },
    { immediate: true }
  )
  onScopeDispose(stop)

  const allows = (key: keyof ChatGroupPermissions) =>
    !group.value || admin.value || group.value.permissions[key]

  const blocked = computed(() => {
    if (group.value?.suspended) {
      return '这个群已被停用，只能查看和退出'
    }
    if (restricted.value) {
      const until = me.value?.restricted_until ?? null
      return isForever(until)
        ? '你已被管理员禁言'
        : `你已被禁言至 ${formatDate(until!, { isPrecise: true })}`
    }
    return allows('send') ? '' : '这个群只有管理员可以发言'
  })

  return reactive({
    blocked,
    waitSeconds,
    write: computed(() => !blocked.value),
    pin: computed(() => !group.value?.suspended && allows('pin')),
    sendMedia: computed(() => allows('send_media')),
    deleteFor: (own: boolean) =>
      conversation.value?.kind !== 'group' ||
      (!group.value?.suspended && (own || admin.value))
  })
}
