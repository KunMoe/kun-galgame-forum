import type {
  ChatGroupPush,
  ChatGroupUpdate,
  ChatGroupUpdatesPage,
  ChatMessagePage
} from '#shared/types/chat'
import type { ChatApi } from '#shared/utils/api/chat'
import { applyGroupRow, applyGroupWindow } from './chatGroupModel'
import { mergeChatUsers, replaceChatMessage, type ChatModel } from './chatModel'

const GAP_WAIT = 500
// A lost push is missed by everyone looking at the group at once.
const SPREAD = 3000
const POLL_EVERY = 60_000
// A site administrator outside the group gets no pushes from it.
const POLL_OUTSIDE = 5000
const PAGE = 100
const AROUND = 50
// Past this many missed updates a fresh page is cheaper than replaying them.
const REPLAY_LIMIT = 300

interface Options {
  api: ChatApi
  model: ChatModel
  openId: () => string | null
  reload: (id: string) => Promise<void>
  dropped: (id: string, reason: 'dissolved' | 'unavailable') => void
}

export const createChatGroupSync = (o: Options) => {
  const { api, model } = o
  const early = new Map<number, ChatGroupUpdate>()
  const running = new Map<string, Promise<void>>()
  const withheld = new Set<number>()
  let earlyFor: string | null = null
  let gapTimer: ReturnType<typeof setTimeout> | null = null
  let withheldTimer: ReturnType<typeof setTimeout> | null = null
  let pollTimer: ReturnType<typeof setInterval> | null = null

  const forget = () => {
    early.clear()
    withheld.clear()
    for (const t of [gapTimer, withheldTimer]) {
      if (t) {
        clearTimeout(t)
      }
    }
    if (pollTimer) {
      clearInterval(pollTimer)
    }
    gapTimer = withheldTimer = pollTimer = null
  }

  const fetchWithheld = async (id: string) => {
    while (withheld.size && o.openId() === id) {
      const seq = Math.min(...withheld)
      const r = await api.get<ChatMessagePage>(
        `/conversations/${id}/messages?around_seq=${seq}&limit=${AROUND}`
      )
      if (!r.ok) {
        withheld.clear()
        return
      }
      mergeChatUsers(model, r.data.users)
      const w = model.windows[id]
      for (const m of r.data.items) {
        withheld.delete(m.seq)
        if (w) {
          replaceChatMessage(w, m)
        }
      }
      withheld.delete(seq)
    }
  }

  const want = (id: string, seq: number) => {
    if (o.openId() !== id) {
      return
    }
    withheld.add(seq)
    withheldTimer ??= setTimeout(() => {
      withheldTimer = null
      void fetchWithheld(id)
    }, Math.random() * SPREAD)
  }

  const applyToWindow = (id: string, u: ChatGroupUpdate) => {
    const seq = applyGroupWindow(model, id, u)
    if (seq !== null) {
      want(id, seq)
    }
  }

  const drain = (id: string) => {
    if (earlyFor !== id) {
      return
    }
    const w = model.windows[id]
    for (const seq of early.keys()) {
      if (seq <= (w?.synced ?? 0)) {
        early.delete(seq)
      }
    }
    while (w) {
      const next = early.get((w.synced ?? 0) + 1)
      if (!next) {
        break
      }
      early.delete(next.update_seq)
      applyToWindow(id, next)
    }
    if (!early.size && gapTimer) {
      clearTimeout(gapTimer)
      gapTimer = null
    }
  }

  const applyRow = (id: string, u: ChatGroupUpdate): boolean => {
    if (applyGroupRow(model, id, u) === 'removed') {
      o.dropped(id, 'dissolved')
      return false
    }
    return true
  }

  const replay = async (id: string) => {
    for (;;) {
      const w = model.windows[id]
      if (!w) {
        return
      }
      const r = await api.get<ChatGroupUpdatesPage>(
        `/conversations/${id}/updates?after=${w.synced ?? 0}&limit=${PAGE}`
      )
      if (!r.ok) {
        if (r.problem.status === 404) {
          o.dropped(id, 'unavailable')
        }
        return
      }
      if (model.windows[id] !== w) {
        continue
      }
      if (
        r.data.too_long ||
        r.data.last_update_seq - (w.synced ?? 0) > REPLAY_LIMIT
      ) {
        await o.reload(id)
        return
      }
      mergeChatUsers(model, r.data.users)
      for (const u of r.data.updates) {
        if (!applyRow(id, u)) {
          return
        }
        if (u.update_seq > (w.synced ?? 0)) {
          applyToWindow(id, u)
        }
      }
      if (!r.data.has_more) {
        break
      }
    }
    drain(id)
  }

  const catchUp = (id: string): Promise<void> => {
    const held = running.get(id)
    if (held) {
      return held
    }
    const run = replay(id).finally(() => running.delete(id))
    running.set(id, run)
    return run
  }

  const take = (id: string, u: ChatGroupUpdate) => {
    if (!applyRow(id, u)) {
      return
    }
    const w = model.windows[id]
    if (!w || u.update_seq <= (w.synced ?? 0)) {
      return
    }
    if (u.update_seq === (w.synced ?? 0) + 1) {
      applyToWindow(id, u)
      drain(id)
      return
    }
    if (earlyFor !== id) {
      return
    }
    early.set(u.update_seq, u)
    gapTimer ??= setTimeout(
      () => {
        gapTimer = null
        void catchUp(id)
      },
      GAP_WAIT + Math.random() * SPREAD
    )
  }

  const receive = (p: ChatGroupPush) => {
    mergeChatUsers(model, p.users)
    for (const u of p.updates) {
      take(p.conversation_id, u)
    }
  }

  const watchOpen = (id: string | null) => {
    forget()
    earlyFor = id
    if (id) {
      const outside = model.conversations[id]?.me.member === false
      pollTimer = setInterval(
        () => {
          if (document.visibilityState === 'visible') {
            void catchUp(id)
          }
        },
        outside ? POLL_OUTSIDE : POLL_EVERY
      )
    }
  }

  return { receive, catchUp, watchOpen, stop: forget }
}
