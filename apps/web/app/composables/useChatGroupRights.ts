import type {
  ChatAdminRights,
  ChatConversation,
  ChatGroupPermissions
} from '#shared/types/chat'
import { chatMayAdmin, isChatAdmin } from '~/utils/chatGroupModel'

// What the caller may do in the open conversation right now. A direct
// conversation allows everything; the server still decides.
export const useChatGroupRights = (
  conversation: Ref<ChatConversation | null>
) => {
  const now = ref(Date.now())
  let clock: ReturnType<typeof setInterval> | null = null

  const me = computed(() => conversation.value?.me)
  const group = computed(() => conversation.value?.group ?? null)
  const admin = computed(
    () => !!me.value && (!!me.value.staff || isChatAdmin(me.value.role))
  )
  const has = (right: keyof ChatAdminRights) =>
    !!me.value && chatMayAdmin(me.value, right)
  // A site administrator keeps every right in a suspended group.
  const suspended = computed(() => !!group.value?.suspended && !me.value?.staff)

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
    if (me.value?.member === false) {
      return '你以网站管理员身份查看这个群，加入后才能发言'
    }
    if (suspended.value) {
      return '这个群已被停用，只能查看和退出'
    }
    if (restricted.value && !me.value?.staff) {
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
    pin: computed(
      () =>
        !suspended.value &&
        (!group.value || has('pin') || group.value.permissions.pin)
    ),
    sendMedia: computed(() => allows('send_media')),
    deleteFor: (own: boolean) =>
      conversation.value?.kind !== 'group' ||
      (!suspended.value && (own || has('delete_messages')))
  })
}
