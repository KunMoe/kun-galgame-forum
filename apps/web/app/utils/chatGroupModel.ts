import type {
  ChatAdminRights,
  ChatConversation,
  ChatDialog,
  ChatGroupInfo,
  ChatGroupState,
  ChatGroupUpdate,
  ChatMember,
  ChatMessage,
  ChatReadState,
  ChatRole,
  ChatUpdate
} from '#shared/types/chat'
import {
  chatMuted,
  dropChatSeqs,
  isPendingChatMessage,
  replaceChatMessage,
  upsertChatMessage,
  countAnswer,
  type ChatApplyOutcome,
  type ChatModel,
  type ChatWindow
} from './chatModel'

const seqsOf = (data: Record<string, unknown>): number[] =>
  Array.isArray(data.seqs) ? data.seqs.map(Number) : []

export const isChatGroup = (m: ChatModel, id: string): boolean =>
  !!m.groups[id] || m.conversations[id]?.kind === 'group'

export const isChatAdmin = (role: ChatRole): boolean => role !== 'member'

type Standing = Pick<ChatDialog, 'role' | 'staff' | 'admin_rights'>

export const chatMayAdmin = (
  me: Standing,
  right: keyof ChatAdminRights
): boolean => !!me.staff || me.role === 'owner' || !!me.admin_rights?.[right]

// Above everyone in the group: its owner, or a site administrator.
export const chatCommands = (me: Standing): boolean =>
  !!me.staff || me.role === 'owner'

type Row = Pick<ChatConversation, 'member_count' | 'last_seq' | 'me'>

const rowsOf = (m: ChatModel, id: string): Row[] =>
  [m.groups[id], m.conversations[id]].filter((r) => !!r)

const rowSeq = (m: ChatModel, id: string): number =>
  Math.max(
    m.groups[id]?.last_update_seq ?? 0,
    m.conversations[id]?.group?.last_update_seq ?? 0
  )

const setRowSeq = (m: ChatModel, id: string, seq: number) => {
  const g = m.groups[id]
  if (g) {
    g.last_update_seq = seq
  }
  const info = m.conversations[id]?.group
  if (info) {
    info.last_update_seq = seq
  }
}

export const chatGroupLit = (me: ChatDialog): boolean =>
  me.accepted &&
  !chatMuted({ me }) &&
  (me.unread_mention_count > 0 ||
    me.marked_unread ||
    (me.notification_level === 'all' && me.unread_count > 0))

const loadedMessage = (w: ChatWindow | undefined, seq: number) =>
  w?.items.find((i) => !isPendingChatMessage(i) && i.seq === seq)

const newestLoaded = (w: ChatWindow | undefined) =>
  w && !w.hasNewer
    ? (w.items.filter((i) => !isPendingChatMessage(i)).at(-1) ?? null)
    : null

export const dropChatConversation = (m: ChatModel, id: string) => {
  Reflect.deleteProperty(m.groups, id)
  Reflect.deleteProperty(m.conversations, id)
  Reflect.deleteProperty(m.windows, id)
}

// A group outside the loaded list pages has only its state entry, so its row
// is built from that: fetching it on every push is what the contract forbids.
const conversationFromState = (
  g: ChatGroupState,
  last: ChatMessage
): ChatConversation => ({
  object: 'conversation',
  id: g.conversation_id,
  kind: 'group',
  title: g.title,
  about: null,
  photo_image_hash: null,
  photo_url: g.photo_url,
  peer_id: null,
  member_count: g.member_count,
  last_seq: g.last_seq,
  peer_read_seq: 0,
  created_at: last.created_at,
  me: { ...g.me },
  last_message: last,
  group: null
})

// Sending reads everything, and starts the wait of slow mode.
export const applyOwnGroupMessage = (
  m: ChatModel,
  id: string,
  msg: ChatMessage
) => {
  const info = m.conversations[id]?.group
  for (const row of rowsOf(m, id)) {
    row.last_seq = Math.max(row.last_seq, msg.seq)
    Object.assign(row.me, {
      last_read_seq: Math.max(row.me.last_read_seq, msg.seq),
      unread_count: 0,
      unread_mention_count: 0,
      marked_unread: false
    })
    if (msg.kind === 'message' && info?.slow_mode_seconds) {
      row.me.next_send_at = isChatAdmin(row.me.role)
        ? null
        : new Date(
            Date.parse(msg.created_at) + info.slow_mode_seconds * 1000
          ).toISOString()
    }
  }
}

const countNewMessage = (row: Row, u: ChatGroupUpdate) => {
  const seq = Number(u.data.seq)
  const passed = seq - row.last_seq
  if (passed <= 0) {
    return
  }
  row.last_seq = seq
  row.me.unread_count += u.message?.kind === 'message' ? passed : passed - 1
}

const STANDING = new Set(['role_changed', 'rights_changed', 'tag_changed'])

const applyMember = (m: ChatModel, id: string, u: ChatGroupUpdate) => {
  const d = u.data as {
    user_id: string
    action: string
    role: ChatRole
    tag?: string | null
    admin_rights?: ChatAdminRights | null
    member_count: number
    group?: ChatGroupInfo
  }
  const c = m.conversations[id]
  for (const row of rowsOf(m, id)) {
    row.member_count = d.member_count
    if (d.user_id === m.me && STANDING.has(d.action)) {
      row.me.role = d.role
      if (d.tag !== undefined) {
        row.me.tag = d.tag
      }
      if (d.admin_rights !== undefined) {
        row.me.admin_rights = d.admin_rights
      }
    }
  }
  if (STANDING.has(d.action)) {
    for (const i of m.windows[id]?.items ?? []) {
      if (i.sender_id === d.user_id) {
        i.sender_role = d.role
        i.sender_tag = d.tag !== undefined ? d.tag : i.sender_tag
      }
    }
  }
  if (d.action === 'deleted') {
    m.users[d.user_id] = { id: d.user_id, name: '', avatar: '', deleted: true }
  }
  if (c && d.group) {
    c.group = d.group
  }
  if (!c?.members) {
    return
  }
  const held = c.members.find((x) => x.user_id === d.user_id)
  const rest = c.members.filter((x) => x.user_id !== d.user_id)
  if (!STANDING.has(d.action) || !isChatAdmin(d.role)) {
    c.members = d.action === 'joined' ? c.members : rest
    return
  }
  const promoted: ChatMember = held ?? {
    user_id: d.user_id,
    role: d.role,
    joined_at: u.created_at,
    restricted_until: null
  }
  c.members = [
    ...rest,
    {
      ...promoted,
      role: d.role,
      tag: d.tag !== undefined ? d.tag : promoted.tag,
      admin_rights:
        d.admin_rights !== undefined ? d.admin_rights : promoted.admin_rights
    }
  ]
}

const applyInfo = (m: ChatModel, id: string, d: Record<string, unknown>) => {
  const c = m.conversations[id]
  if (c) {
    Object.assign(c, d)
  }
  const g = m.groups[id]
  if (g) {
    const { title, photo_url, member_count } = { ...g, ...d }
    Object.assign(g, { title, photo_url, member_count })
  }
}

const applyPins = (
  c: ChatConversation,
  w: ChatWindow | undefined,
  u: ChatGroupUpdate
) => {
  if (!c.pinned_messages) {
    return
  }
  const seqs = seqsOf(u.data)
  const rest = c.pinned_messages.filter((p) => !seqs.includes(p.seq))
  const msg = u.message ?? loadedMessage(w, seqs[0] ?? 0)
  c.pinned_messages =
    u.data.pinned === true && msg
      ? [{ ...msg, pinned_at: u.created_at }, ...rest]
      : rest
  c.pinned_seqs = c.pinned_messages.map((p) => p.seq)
}

const applyRowDeletion = (m: ChatModel, id: string, u: ChatGroupUpdate) => {
  const seqs = seqsOf(u.data)
  for (const row of rowsOf(m, id)) {
    const unread = seqs.filter((s) => s > row.me.last_read_seq).length
    row.me.unread_count = Math.max(0, row.me.unread_count - unread)
  }
  const c = m.conversations[id]
  if (!c) {
    return
  }
  if (u.last_message || !u.omitted) {
    c.last_message = u.last_message
  } else if (c.last_message && seqs.includes(c.last_message.seq)) {
    c.last_message = newestLoaded(m.windows[id])
  }
  c.pinned_messages = c.pinned_messages?.filter((p) => !seqs.includes(p.seq))
  c.pinned_seqs = c.pinned_seqs?.filter((s) => !seqs.includes(s))
}

export const peerReadTo = (m: ChatModel, id: string, seq: number) => {
  const c = m.conversations[id]
  if (c) {
    c.peer_read_seq = Math.max(c.peer_read_seq, seq)
  }
}

// Everything the list and the badge show. It takes the newest update and lets
// gaps be, so it keeps its own position, apart from the window's.
export const applyGroupRow = (
  m: ChatModel,
  id: string,
  u: ChatGroupUpdate
): ChatApplyOutcome => {
  if (u.update_seq <= rowSeq(m, id)) {
    return 'applied'
  }
  if (u.kind === 'conversation' && u.data.deleted === true) {
    return 'removed'
  }
  const g = m.groups[id]
  if (!m.conversations[id] && g && u.kind === 'new_message' && u.message) {
    m.conversations[id] = conversationFromState(g, u.message)
  }
  const c = m.conversations[id]
  const w = m.windows[id]
  switch (u.kind) {
    case 'new_message':
      if (u.message?.sender_id === m.me) {
        applyOwnGroupMessage(m, id, u.message)
      } else {
        for (const row of rowsOf(m, id)) {
          countNewMessage(row, u)
        }
        // Whoever sends has read everything before it.
        peerReadTo(m, id, Number(u.data.seq))
      }
      for (const row of rowsOf(m, id)) {
        if (row.me.archived && !chatMuted(row)) {
          row.me.archived = false
        }
      }
      if (c && u.message) {
        c.last_message = u.message
      }
      break
    case 'edit_message':
      if (c && u.message) {
        const msg = u.message
        if (c.last_message?.seq === msg.seq) {
          c.last_message = msg
        }
        c.pinned_messages = c.pinned_messages?.map((p) =>
          p.seq === msg.seq ? msg : p
        )
      }
      break
    case 'delete_messages':
      applyRowDeletion(m, id, u)
      break
    case 'pinned_messages':
      if (c) {
        applyPins(c, w, u)
      }
      break
    case 'member':
      applyMember(m, id, u)
      break
    case 'conversation':
      applyInfo(m, id, u.data)
      break
    case 'message_reactions':
      break
  }
  setRowSeq(m, id, u.update_seq)
  return 'applied'
}

// Returns the seq of a loaded message whose text the update withheld.
export const applyGroupWindow = (
  m: ChatModel,
  id: string,
  u: ChatGroupUpdate
): number | null => {
  const w = m.windows[id]
  if (!w) {
    return null
  }
  w.synced = u.update_seq
  const seq = Number(u.data.seq)
  switch (u.kind) {
    case 'new_message':
      if (u.message) {
        upsertChatMessage(w, u.message)
        countAnswer(w, u.message)
      }
      return null
    case 'edit_message':
      if (u.message) {
        replaceChatMessage(w, u.message)
        return null
      }
      return u.omitted && loadedMessage(w, seq) ? seq : null
    case 'delete_messages':
      dropChatSeqs(w, seqsOf(u.data))
      return null
    case 'message_reactions': {
      const target = loadedMessage(w, seq)
      if (target) {
        // A push says reacted: false to everybody.
        const mine =
          u.data.user_id === m.me
            ? u.data.reaction
            : target.reactions.find((r) => r.reacted)?.reaction
        target.reactions = (u.reactions ?? []).map((r) => ({
          ...r,
          reacted: r.reaction === mine
        }))
      }
      return null
    }
    case 'pinned_messages': {
      const seqs = seqsOf(u.data)
      for (const i of w.items) {
        if (!isPendingChatMessage(i) && seqs.includes(i.seq)) {
          i.pinned_at = u.data.pinned === true ? u.created_at : null
        }
      }
      return null
    }
    default:
      return null
  }
}

export const applyGroupRead = (
  m: ChatModel,
  id: string,
  r: Pick<
    ChatReadState,
    'last_read_seq' | 'unread_count' | 'unread_mention_count'
  >
) => {
  for (const row of rowsOf(m, id)) {
    if (r.last_read_seq >= row.me.last_read_seq) {
      Object.assign(row.me, {
        last_read_seq: r.last_read_seq,
        unread_count: r.unread_count,
        unread_mention_count: r.unread_mention_count,
        marked_unread: false
      })
    } else {
      // Reading is reported every 15 seconds, so an answer about mentions is
      // usually behind what was read here. Only its mention count can be used.
      row.me.unread_mention_count = Math.min(
        row.me.unread_mention_count,
        r.unread_mention_count
      )
    }
  }
}

const addressedTo = (me: string, msg: ChatMessage) =>
  msg.reply_to?.sender_id === me ||
  msg.entities.some((e) => e.type === 'mention' && e.user_id === me)

export const readGroupLocally = (m: ChatModel, id: string, seq: number) => {
  const w = m.windows[id]
  const rest =
    w && !w.hasNewer
      ? w.items.filter(
          (i) => i.seq > seq && i.kind === 'message' && i.sender_id !== m.me
        )
      : null
  for (const row of rowsOf(m, id)) {
    if (seq < row.me.last_read_seq) {
      continue
    }
    row.me.last_read_seq = seq
    row.me.marked_unread = false
    row.me.unread_count = rest ? rest.length : Math.max(0, row.last_seq - seq)
    if (rest) {
      row.me.unread_mention_count = Math.min(
        row.me.unread_mention_count,
        rest.filter((i) => addressedTo(m.me, i)).length
      )
    }
  }
}

export const setGroupDialog = (
  m: ChatModel,
  id: string,
  patch: Partial<ChatDialog>
) => {
  for (const row of rowsOf(m, id)) {
    Object.assign(row.me, patch)
  }
}

// The caller's own stream also names groups; null means the update is not
// about one and the direct rules apply.
export const applyOwnGroupUpdate = (
  m: ChatModel,
  u: ChatUpdate
): ChatApplyOutcome | null => {
  const id = u.conversation_id
  switch (u.kind) {
    case 'group_joined':
      return 'refetch'
    case 'group_left':
      return 'removed'
    case 'mention':
      setGroupDialog(m, id, {
        unread_mention_count: Number(u.data.unread_mention_count)
      })
      return 'applied'
  }
  if (!isChatGroup(m, id)) {
    return null
  }
  if (u.kind === 'dialog') {
    setGroupDialog(m, id, u.data)
    return 'applied'
  }
  if (u.kind !== 'clear_history') {
    return 'applied'
  }
  if (u.data.removed === true && !m.groups[id]) {
    dropChatConversation(m, id)
    return 'removed'
  }
  const through = Number(u.data.through_seq)
  setGroupDialog(m, id, {
    cleared_through_seq: through,
    unread_count: 0,
    unread_mention_count: 0
  })
  const c = m.conversations[id]
  if (c?.last_message && c.last_message.seq <= through) {
    c.last_message = null
  }
  const w = m.windows[id]
  if (w) {
    w.items = w.items.filter((i) => isPendingChatMessage(i) || i.seq > through)
  }
  return 'applied'
}

export const mergeGroupStates = (m: ChatModel, groups: ChatGroupState[]) => {
  const next: ChatModel['groups'] = {}
  for (const g of groups) {
    const id = g.conversation_id
    const held = m.groups[id]
    const behind =
      held &&
      (held.last_update_seq > g.last_update_seq ||
        held.me.last_read_seq > g.me.last_read_seq)
    next[id] = behind ? held : g
    const c = m.conversations[id]
    if (c && !behind) {
      const { title, photo_url, member_count, last_seq } = g
      Object.assign(c, { title, photo_url, member_count, last_seq })
      c.me = { ...g.me }
    }
  }
  m.groups = next
}

// A response that left the server before the newest push would undo it, so
// only the parts pushes do not carry are taken from it.
export const mergeGroupConversation = (
  m: ChatModel,
  c: ChatConversation
): ChatConversation => {
  const held = m.conversations[c.id]
  const seen = rowSeq(m, c.id)
  if (held && c.group && seen > c.group.last_update_seq) {
    return {
      ...c,
      ...held,
      peer_read_seq: Math.max(c.peer_read_seq, held.peer_read_seq),
      about: c.about,
      group: { ...c.group, last_update_seq: seen },
      members: c.members ?? held.members,
      pinned_seqs: c.pinned_seqs ?? held.pinned_seqs,
      pinned_messages: c.pinned_messages ?? held.pinned_messages
    }
  }
  if (c.me.accepted && c.group && c.me.member !== false) {
    m.groups[c.id] = {
      conversation_id: c.id,
      title: c.title ?? '',
      photo_url: c.photo_url,
      member_count: c.member_count,
      last_update_seq: c.group.last_update_seq,
      last_seq: c.last_seq,
      join_request_count: m.groups[c.id]?.join_request_count ?? 0,
      me: { ...c.me }
    }
  }
  return {
    ...c,
    members: c.members ?? held?.members,
    pinned_seqs: c.pinned_seqs ?? held?.pinned_seqs,
    pinned_messages: c.pinned_messages ?? held?.pinned_messages
  }
}
