import type {
  ChatAdminLog,
  ChatBanList,
  ChatConversationDetail,
  ChatCreatedGroup,
  ChatGroupJoin,
  ChatGroupPage,
  ChatGroupPreview,
  ChatGroupSettingsPatch,
  ChatInviteLink,
  ChatInviteLinkList,
  ChatInviteResult,
  ChatJoinRequestList,
  ChatMember,
  ChatMemberPage,
  ChatMemberPatch,
  ChatReadState,
  ChatReportReason,
  ChatUser
} from '#shared/types/chat'
import type { ApiResult } from '#shared/utils/api/problem'
import { chatProblemMessage } from '#shared/utils/api/chat'
import { mergeChatUsers } from '~/utils/chatModel'
import { applyGroupRead } from '~/utils/chatGroupModel'

const query = (params: Record<string, string | undefined>) => {
  const q = new URLSearchParams()
  for (const [k, v] of Object.entries(params)) {
    if (v) {
      q.set(k, v)
    }
  }
  return q.size ? `?${q}` : ''
}

// Each call shows its own failure and answers null, so a caller only handles
// success.
export const useChatGroupActions = () => {
  const api = useChatApi()
  const store = useChatStore()

  const ask = async <T>(call: Promise<ApiResult<T>>): Promise<T | null> => {
    const r = await call
    if (!r.ok) {
      store.failed(r.problem)
      useMessage(chatProblemMessage(r.problem), 'warn')
      return null
    }
    return r.data
  }

  const done = async (call: Promise<ApiResult<unknown>>): Promise<boolean> => {
    const r = await call
    if (!r.ok) {
      store.failed(r.problem)
      useMessage(chatProblemMessage(r.problem), 'warn')
    }
    return r.ok
  }

  const listed = async <T extends { users: ChatUser[] }>(
    call: Promise<ApiResult<T>>
  ) => {
    const data = await ask(call)
    if (data) {
      mergeChatUsers(store.model, data.users)
    }
    return data
  }

  const of = (id: string) => `/conversations/${id}`

  const create = async (
    body: ChatGroupSettingsPatch & { title: string; member_ids: string[] }
  ) => {
    const r = await ask(api.post<ChatCreatedGroup>('/conversations', body))
    if (r) {
      const { invited: _invited, ...conversation } = r
      store.putConversation(conversation)
    }
    return r
  }

  const update = async (id: string, patch: ChatGroupSettingsPatch) => {
    const r = await ask(api.patch<ChatConversationDetail>(of(id), patch))
    if (r) {
      store.putConversation(r)
    }
    return !!r
  }

  const goodbye = async (call: Promise<ApiResult<unknown>>) => {
    const ok = await done(call)
    if (ok) {
      void store.sync()
    }
    return ok
  }

  return {
    create,
    update,
    leave: (id: string) => goodbye(api.post(`${of(id)}/leave`)),
    dissolve: (id: string) => goodbye(api.del(of(id))),
    transfer: (id: string, userId: string) =>
      done(api.put(`${of(id)}/owner`, { user_id: userId })),

    members: (id: string, o: { q?: string; cursor?: string } = {}) =>
      listed(api.get<ChatMemberPage>(`${of(id)}/members${query(o)}`)),
    addMembers: (id: string, userIds: string[]) =>
      ask(
        api.post<{ items: ChatInviteResult[] }>(`${of(id)}/members`, {
          user_ids: userIds
        })
      ),
    updateMember: (id: string, userId: string, body: ChatMemberPatch) =>
      ask(api.patch<ChatMember>(`${of(id)}/members/${userId}`, body)),
    suspend: async (id: string, suspended: boolean) => {
      const ok = await done(api.put(`/groups/${id}/suspension`, { suspended }))
      if (ok) {
        await store.refetch(id)
      }
      return ok
    },
    restrict: (
      id: string,
      userId: string,
      restricted: boolean,
      until?: string
    ) =>
      done(
        api.patch(`${of(id)}/members/${userId}`, {
          restricted,
          ...(until ? { restricted_until: until } : {})
        })
      ),
    removeMember: (id: string, userId: string) =>
      done(api.del(`${of(id)}/members/${userId}`)),

    bans: (id: string) => listed(api.get<ChatBanList>(`${of(id)}/bans`)),
    ban: (
      id: string,
      body: {
        user_id: string
        reason?: string
        expires_at?: string
        delete_hours?: number
      }
    ) => done(api.post(`${of(id)}/bans`, body)),
    unban: (id: string, userId: string) =>
      done(api.del(`${of(id)}/bans/${userId}`)),

    links: (id: string) =>
      listed(api.get<ChatInviteLinkList>(`${of(id)}/invite-links`)),
    createLink: (
      id: string,
      body: {
        title?: string
        requires_approval?: boolean
        usage_limit?: number
        expires_at?: string
      }
    ) => ask(api.post<ChatInviteLink>(`${of(id)}/invite-links`, body)),
    revokeLink: (id: string, linkId: string) =>
      done(api.del(`${of(id)}/invite-links/${linkId}`)),

    requests: (id: string) =>
      listed(api.get<ChatJoinRequestList>(`${of(id)}/join-requests`)),
    decide: (id: string, userId: string, approve: boolean) =>
      done(api.post(`${of(id)}/join-requests/${userId}`, { approve })),

    adminLog: (id: string, cursor?: string) =>
      listed(api.get<ChatAdminLog>(`${of(id)}/admin-log${query({ cursor })}`)),

    directory: (o: { q?: string; cursor?: string; all?: string }) =>
      ask(api.get<ChatGroupPage>(`/groups${query(o)}`)),
    preview: (id: string) => api.get<ChatGroupPreview>(`/groups/${id}`),
    join: (id: string) => ask(api.post<ChatGroupJoin>(`/groups/${id}/join`)),
    invite: (code: string) =>
      api.get<ChatGroupPreview>(`/invites/${encodeURIComponent(code)}`),
    joinInvite: (code: string) =>
      ask(api.post<ChatGroupJoin>(`/invites/${encodeURIComponent(code)}/join`)),

    mentions: (id: string) =>
      ask(api.get<{ seqs: number[] }>(`${of(id)}/mentions`)),
    readMentions: async (id: string, seqs: number[]) => {
      const r = await ask(
        api.post<ChatReadState>(`${of(id)}/mentions/read`, { seqs })
      )
      if (r) {
        applyGroupRead(store.model, id, r)
      }
    },
    readBy: (messageId: string) =>
      listed(api.get<ChatMemberPage>(`/messages/${messageId}/read-by`)),

    report: (id: string, reason: ChatReportReason, note?: string) =>
      done(api.post(`${of(id)}/report`, { reason, ...(note ? { note } : {}) }))
  }
}
