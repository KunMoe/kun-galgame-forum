import { describe, expect, it } from 'vitest'
import type {
  ChatConversation,
  ChatGroupState,
  ChatGroupUpdate,
  ChatMessage
} from '#shared/types/chat'
import {
  detail,
  dialog,
  GROUP,
  groupState,
  info,
  ME,
  message,
  sent,
  update
} from '~~/tests/fixtures/chatGroup'
import type { ChatModel } from './chatModel'
import {
  applyGroupRead,
  applyGroupRow,
  applyGroupWindow,
  applyOwnGroupMessage,
  applyOwnGroupUpdate,
  chatCommands,
  chatGroupLit,
  chatMayAdmin,
  mergeGroupConversation,
  mergeGroupStates,
  readGroupLocally
} from './chatGroupModel'

const modelWith = (
  o: {
    group?: Partial<ChatGroupState>
    conv?: Partial<ChatConversation> | null
    items?: ChatMessage[]
  } = {}
): ChatModel => ({
  me: ME,
  groups: { [GROUP]: groupState(o.group) },
  conversations:
    o.conv === null ? {} : { [GROUP]: { ...detail(), ...(o.conv ?? {}) } },
  windows: o.items
    ? {
        [GROUP]: {
          items: o.items,
          hasOlder: false,
          hasNewer: false,
          synced: 100
        }
      }
    : {},
  users: {}
})

const entry = (m: ChatModel) => m.groups[GROUP]!
const conv = (m: ChatModel) => m.conversations[GROUP]!
const row = (m: ChatModel, u: ChatGroupUpdate) => applyGroupRow(m, GROUP, u)
const win = (m: ChatModel, u: ChatGroupUpdate) => applyGroupWindow(m, GROUP, u)

describe('a group row', () => {
  it('counts what it skipped when updates between are missing', () => {
    const m = modelWith()
    row(m, sent(105, 14))
    expect(entry(m).me.unread_count).toBe(4)
    expect(conv(m).me.unread_count).toBe(4)
    expect(conv(m).last_message?.seq).toBe(14)
  })

  it('takes an update once, whether pushed or replayed', () => {
    const m = modelWith()
    row(m, sent(101, 11))
    row(m, sent(101, 11))
    expect(entry(m).me.unread_count).toBe(1)
  })

  it('does not count a service message', () => {
    const m = modelWith()
    row(
      m,
      sent(101, 11, {
        kind: 'service',
        service_action: { type: 'joined_by_link' }
      })
    )
    expect(entry(m).me.unread_count).toBe(0)
    expect(entry(m).last_seq).toBe(11)
  })

  it('an own message reads everything, mentions included', () => {
    const m = modelWith({
      group: {
        me: dialog({
          unread_count: 5,
          unread_mention_count: 2,
          last_read_seq: 5
        })
      },
      conv: { me: dialog({ unread_count: 5, last_read_seq: 5 }) }
    })
    row(m, sent(101, 11, { sender_id: ME }))
    for (const me of [entry(m).me, conv(m).me]) {
      expect(me).toMatchObject({
        unread_count: 0,
        unread_mention_count: 0,
        last_read_seq: 11
      })
    }
  })

  it('shows a group outside the loaded pages from its state entry', () => {
    const m = modelWith({ conv: null })
    row(m, sent(101, 11))
    expect(conv(m)).toMatchObject({
      kind: 'group',
      title: '大汤锅',
      last_seq: 11
    })
    expect(conv(m).me.unread_count).toBe(1)
  })

  it('leaves the archive on a new message unless muted', () => {
    const quiet = modelWith({ group: { me: dialog({ archived: true }) } })
    row(quiet, sent(101, 11))
    expect(entry(quiet).me.archived).toBe(false)
    const muted = modelWith({
      group: {
        me: dialog({ archived: true, muted_until: '9999-12-31T00:00:00Z' })
      }
    })
    row(muted, sent(101, 11))
    expect(entry(muted).me.archived).toBe(true)
  })

  it('a deletion takes the new last message and the unread it removed', () => {
    const m = modelWith({
      group: { last_seq: 12, me: dialog({ unread_count: 2 }) },
      conv: { last_message: message(12), pinned_messages: [message(12)] }
    })
    row(
      m,
      update(
        101,
        'delete_messages',
        { seqs: [12, 4] },
        { last_message: message(11) }
      )
    )
    expect(entry(m).me.unread_count).toBe(1)
    expect(conv(m).last_message?.seq).toBe(11)
    expect(conv(m).pinned_messages).toEqual([])
  })

  it('a withheld last message falls back to the newest one loaded', () => {
    const m = modelWith({
      conv: { last_message: message(10) },
      items: [message(8), message(9)]
    })
    row(m, update(101, 'delete_messages', { seqs: [10] }, { omitted: true }))
    expect(conv(m).last_message?.seq).toBe(9)
  })

  it('pins the message it carries first, and unpins', () => {
    const m = modelWith({ conv: { pinned_messages: [message(3)] } })
    row(
      m,
      update(
        101,
        'pinned_messages',
        { seqs: [7], pinned: true },
        { message: message(7) }
      )
    )
    expect(conv(m).pinned_seqs).toEqual([7, 3])
    row(m, update(102, 'pinned_messages', { seqs: [3], pinned: false }))
    expect(conv(m).pinned_seqs).toEqual([7])
  })

  it('a role change reaches the admin list and my own role', () => {
    const m = modelWith()
    row(
      m,
      update(101, 'member', {
        user_id: ME,
        action: 'role_changed',
        role: 'admin',
        member_count: 3
      })
    )
    expect(entry(m).me.role).toBe('admin')
    expect(conv(m).members?.map((x) => x.user_id)).toEqual(['9', ME])
    row(
      m,
      update(102, 'member', {
        user_id: ME,
        action: 'role_changed',
        role: 'member',
        member_count: 3
      })
    )
    expect(conv(m).members?.map((x) => x.user_id)).toEqual(['9'])
  })

  it('a dissolved group asks to be dropped', () => {
    const m = modelWith()
    expect(row(m, update(101, 'conversation', { deleted: true }))).toBe(
      'removed'
    )
  })

  it('settings replace the group part and keep the position', () => {
    const m = modelWith()
    row(
      m,
      update(101, 'conversation', {
        title: '新名字',
        group: info({ slow_mode_seconds: 30, last_update_seq: 101 })
      })
    )
    expect(conv(m).title).toBe('新名字')
    expect(entry(m).title).toBe('新名字')
    expect(conv(m).group).toMatchObject({
      slow_mode_seconds: 30,
      last_update_seq: 101
    })
  })
})

describe('a group window', () => {
  const reactions = (user: string, reaction: string | null, counts: string[]) =>
    update(
      101,
      'message_reactions',
      { seq: 10, user_id: user, reaction },
      {
        reactions: counts.map((r) => ({
          reaction: r,
          count: 1,
          reacted: false
        }))
      }
    )

  it('knows its own reaction though a push says reacted: false', () => {
    const m = modelWith({ items: [message(10)] })
    win(m, reactions(ME, 'heart', ['heart']))
    expect(m.windows[GROUP]!.items[0]!.reactions[0]!.reacted).toBe(true)
    win(m, reactions('3', 'fire', ['heart', 'fire']))
    expect(m.windows[GROUP]!.items[0]!.reactions.map((r) => r.reacted)).toEqual(
      [true, false]
    )
    win(m, reactions(ME, null, ['fire']))
    expect(m.windows[GROUP]!.items[0]!.reactions.map((r) => r.reacted)).toEqual(
      [false]
    )
  })

  it('asks for a withheld edit only when that message is loaded', () => {
    const m = modelWith({ items: [message(10)] })
    const edit = (seq: number) =>
      update(101, 'edit_message', { seq }, { omitted: true })
    expect(win(m, edit(10))).toBe(10)
    expect(win(m, edit(4))).toBeNull()
  })
})

describe('the badge', () => {
  it('lights by the rules of the group', () => {
    expect(chatGroupLit(dialog({ unread_count: 1 }))).toBe(true)
    const mentionsOnly = { notification_level: 'mentions' as const }
    expect(chatGroupLit(dialog({ ...mentionsOnly, unread_count: 9 }))).toBe(
      false
    )
    expect(
      chatGroupLit(dialog({ ...mentionsOnly, unread_mention_count: 1 }))
    ).toBe(true)
    expect(
      chatGroupLit(
        dialog({
          unread_mention_count: 1,
          muted_until: '9999-12-31T00:00:00Z'
        })
      )
    ).toBe(false)
  })
})

describe('reading', () => {
  const unread = { last_read_seq: 5, unread_count: 5, unread_mention_count: 2 }

  it('clears the mentions it passes and keeps the ones below', () => {
    const mention = {
      entities: [
        { type: 'mention' as const, offset: 0, length: 2, user_id: ME }
      ]
    }
    const m = modelWith({
      group: { me: dialog(unread) },
      conv: { me: dialog(unread) },
      items: [message(6, mention), message(9), message(10, mention)]
    })
    readGroupLocally(m, GROUP, 8)
    expect(conv(m).me).toMatchObject({
      unread_count: 2,
      unread_mention_count: 1
    })
    readGroupLocally(m, GROUP, 10)
    expect(entry(m).me).toMatchObject({
      unread_count: 0,
      unread_mention_count: 0
    })
  })

  it('takes a cleared mention from an answer behind what was read here', () => {
    const me = dialog({ last_read_seq: 9, unread_mention_count: 1 })
    const m = modelWith({ group: { me }, conv: { me: { ...me } } })
    applyGroupRead(m, GROUP, {
      last_read_seq: 5,
      unread_count: 5,
      unread_mention_count: 0
    })
    expect(conv(m).me).toMatchObject({
      last_read_seq: 9,
      unread_count: 0,
      unread_mention_count: 0
    })
  })
})

describe('slow mode', () => {
  it('starts the wait of a plain member and not of an administrator', () => {
    const slow = { group: info({ slow_mode_seconds: 30 }) }
    const m = modelWith({ conv: slow })
    applyOwnGroupMessage(m, GROUP, message(11, { sender_id: ME }))
    expect(conv(m).me.next_send_at).toBe('2026-12-25T08:00:30.000Z')
    const admin = modelWith({
      conv: { ...slow, me: dialog({ role: 'admin' }) }
    })
    applyOwnGroupMessage(admin, GROUP, message(11, { sender_id: ME }))
    expect(conv(admin).me.next_send_at).toBeNull()
  })
})

describe("the caller's own stream", () => {
  const own = (kind: 'mention' | 'dialog', data: Record<string, unknown>) => ({
    object: 'update' as const,
    update_seq: 8,
    kind,
    conversation_id: GROUP,
    data,
    created_at: ''
  })

  it('a mention carries the new number for a group not loaded', () => {
    const m = modelWith({ conv: null })
    expect(
      applyOwnGroupUpdate(m, own('mention', { unread_mention_count: 3 }))
    ).toBe('applied')
    expect(entry(m).me.unread_mention_count).toBe(3)
  })

  it('a dialog change of an unloaded group is applied without a fetch', () => {
    const m = modelWith({ conv: null })
    expect(applyOwnGroupUpdate(m, own('dialog', { archived: true }))).toBe(
      'applied'
    )
    expect(entry(m).me.archived).toBe(true)
  })
})

describe('answers older than the newest push', () => {
  it('a state answer does not take back what a push brought', () => {
    const m = modelWith()
    row(m, sent(101, 11))
    mergeGroupStates(m, [groupState()])
    expect(entry(m).last_seq).toBe(11)
    expect(entry(m).me.unread_count).toBe(1)
  })

  it('a group missing from the answer is gone', () => {
    const m = modelWith()
    mergeGroupStates(m, [])
    expect(m.groups).toEqual({})
  })

  it('a conversation answer adds its details and keeps the newer row', () => {
    const m = modelWith({ conv: null })
    row(m, sent(101, 11))
    const merged = mergeGroupConversation(m, detail())
    expect(merged.last_message?.seq).toBe(11)
    expect(merged.members).toHaveLength(1)
    expect(merged.group?.last_update_seq).toBe(101)
  })
})

describe('standing in the group', () => {
  it('a new tag shows on messages already loaded and on the member', () => {
    const m = modelWith({ items: [message(10, { sender_id: '9' })] })
    const u = update(101, 'member', {
      user_id: '9',
      action: 'tag_changed',
      role: 'owner',
      tag: '翻译',
      member_count: 3
    })
    expect(row(m, u)).toBe('applied')
    expect(m.windows[GROUP]!.items[0]!.sender_tag).toBe('翻译')
    expect(conv(m).members).toHaveLength(1)
    expect(conv(m).members![0]!.tag).toBe('翻译')
  })

  it("the caller's own rights follow the push", () => {
    const m = modelWith()
    const none = {
      change_info: false,
      delete_messages: false,
      ban_members: false,
      invite: false,
      pin: false,
      manage_tags: false,
      add_admins: false
    }
    row(
      m,
      update(101, 'member', {
        user_id: ME,
        action: 'role_changed',
        role: 'admin',
        tag: null,
        admin_rights: { ...none, pin: true },
        member_count: 3
      })
    )
    expect(chatMayAdmin(conv(m).me, 'pin')).toBe(true)
    expect(chatMayAdmin(conv(m).me, 'ban_members')).toBe(false)
    expect(chatCommands(conv(m).me)).toBe(false)
    expect(chatMayAdmin(dialog({ staff: true }), 'ban_members')).toBe(true)
  })

  it('someone else sending has read everything before it', () => {
    const m = modelWith()
    row(m, sent(101, 11))
    expect(conv(m).peer_read_seq).toBe(11)
    row(m, sent(102, 12, { sender_id: ME }))
    expect(conv(m).peer_read_seq).toBe(11)
  })

  it('a group looked at from outside is not kept among the own ones', () => {
    const m = modelWith({ conv: null })
    m.groups = {}
    mergeGroupConversation(
      m,
      detail({ me: dialog({ member: false, staff: true }) })
    )
    expect(m.groups[GROUP]).toBeUndefined()
  })
})
