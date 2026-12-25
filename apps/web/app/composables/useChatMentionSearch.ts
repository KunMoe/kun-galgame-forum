import type { ChatMemberPage, ChatUser } from '#shared/types/chat'
import { mergeChatUsers } from '~/utils/chatModel'

const WAIT = 250
const LOCAL_LIMIT = 8

export const useChatMentionSearch = (id: () => string) => {
  const api = useChatApi()
  const chat = useChatStore()
  const items = ref<ChatUser[]>([])
  const loading = ref(false)
  let timer: ReturnType<typeof setTimeout> | null = null
  let latest: string | null = null

  // The newest senders on screen come first and cost no request.
  const onScreen = (q: string): ChatUser[] => {
    const seen = new Set<string>()
    const needle = q.toLowerCase()
    for (const m of [...(chat.model.windows[id()]?.items ?? [])].reverse()) {
      const u = chat.model.users[m.sender_id]
      if (
        u &&
        !u.deleted &&
        u.id !== chat.model.me &&
        u.name.toLowerCase().includes(needle)
      ) {
        seen.add(u.id)
      }
      if (seen.size === LOCAL_LIMIT) {
        break
      }
    }
    return [...seen].map((x) => chat.model.users[x]!)
  }

  const ask = async (q: string) => {
    const r = await api.get<ChatMemberPage>(
      `/conversations/${id()}/members?${q ? new URLSearchParams({ q }) : 'limit=20'}`
    )
    if (latest !== q) {
      return
    }
    loading.value = false
    if (!r.ok) {
      return
    }
    mergeChatUsers(chat.model, r.data.users)
    const held = new Set(items.value.map((u) => u.id))
    items.value = [
      ...items.value,
      ...r.data.items
        .filter((m) => m.user_id !== chat.model.me && !held.has(m.user_id))
        .flatMap((m) => chat.model.users[m.user_id] ?? [])
    ]
  }

  const search = (query: string | null) => {
    if (timer) {
      clearTimeout(timer)
      timer = null
    }
    latest = query
    if (query === null) {
      items.value = []
      loading.value = false
      return
    }
    items.value = onScreen(query)
    loading.value = true
    timer = setTimeout(() => void ask(query), WAIT)
  }

  onScopeDispose(() => search(null))

  return { items, loading, search }
}
