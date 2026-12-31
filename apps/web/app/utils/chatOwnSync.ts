import type {
  ChatConversation,
  ChatUpdate,
  ChatUpdatesPage
} from '#shared/types/chat'
import type { ClientProblem } from '#shared/utils/api/problem'
import type { ChatApi } from '#shared/utils/api/chat'
import {
  mergeChatUsers,
  type ChatModel,
  type ChatUpdateExtras
} from './chatModel'

const GAP_WAIT = 500

interface Options {
  api: ChatApi
  model: ChatModel
  apply: (u: ChatUpdate, x: ChatUpdateExtras, known?: Set<string>) => void
  keep: (c: ChatConversation) => void
  reset: () => Promise<void>
  failed: (p: ClientProblem) => void
}

// The caller's own update stream: every direct conversation, and what of the
// groups concerns the caller alone.
export const createChatOwnSync = (o: Options) => {
  const { api, model, apply } = o
  const early = new Map<number, { u: ChatUpdate; x: ChatUpdateExtras }>()
  let seq = 0
  let syncing: Promise<void> | null = null
  let again = false
  let gapTimer: ReturnType<typeof setTimeout> | null = null

  const moveTo = (position: number) => {
    seq = position
    early.clear()
  }

  const sync = (): Promise<void> => {
    if (syncing) {
      again = true
      return syncing
    }
    syncing = (async () => {
      do {
        again = false
        for (;;) {
          const r = await api.get<ChatUpdatesPage>(
            `/updates?after=${seq}&limit=100&groups=true`
          )
          if (!r.ok) {
            o.failed(r.problem)
            return
          }
          if (r.data.too_long) {
            await o.reset()
            break
          }
          mergeChatUsers(model, r.data.users)
          const byKey = new Map(
            r.data.messages.map((m) => [`${m.conversation_id}:${m.seq}`, m])
          )
          const known = new Set(r.data.conversations.map((c) => c.id))
          for (const u of r.data.updates) {
            if (u.update_seq <= seq) {
              continue
            }
            apply(
              u,
              { message: byKey.get(`${u.conversation_id}:${u.data.seq}`) },
              known
            )
            seq = u.update_seq
          }
          for (const c of r.data.conversations) {
            if (
              model.conversations[c.id] ||
              c.last_message ||
              c.kind === 'group'
            ) {
              o.keep(c)
            }
          }
          if (!r.data.has_more) {
            break
          }
        }
      } while (again)
      for (const k of early.keys()) {
        if (k <= seq) {
          early.delete(k)
        }
      }
    })().finally(() => {
      syncing = null
    })
    return syncing
  }

  const drain = () => {
    for (let next = early.get(seq + 1); next; next = early.get(seq + 1)) {
      early.delete(seq + 1)
      apply(next.u, next.x)
      seq = next.u.update_seq
    }
    if (!early.size && gapTimer) {
      clearTimeout(gapTimer)
      gapTimer = null
    }
  }

  const receive = (u: ChatUpdate, x: ChatUpdateExtras) => {
    if (u.update_seq <= seq) {
      return
    }
    if (syncing) {
      again = true
      return
    }
    if (u.update_seq > seq + 1) {
      early.set(u.update_seq, { u, x })
      gapTimer ??= setTimeout(() => {
        gapTimer = null
        early.clear()
        void sync()
      }, GAP_WAIT)
      return
    }
    apply(u, x)
    seq = u.update_seq
    drain()
  }

  return { moveTo, sync, receive }
}
