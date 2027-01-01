import type { ChatInviteResult } from '#shared/types/chat'

const FOREVER = '9999'

export const isForever = (at: string | null): boolean =>
  !!at && at.startsWith(FOREVER)

export const inviteSummary = (items: ChatInviteResult[]): string => {
  const count = (status: ChatInviteResult['status']) =>
    items.filter((i) => i.status === status).length
  const parts = [
    [count('added'), '人已加入'],
    [count('invited'), '人需要自己在消息请求里接受邀请'],
    [count('refused'), '人不接受你的邀请']
  ] as const
  return parts
    .filter(([n]) => n > 0)
    .map(([n, text]) => `${n} ${text}`)
    .join('，')
}

export const untilFrom = (duration: number): string | undefined =>
  duration ? new Date(Date.now() + duration).toISOString() : undefined

export const chatInviteUrl = (code: string): string =>
  `${window.location.origin}/messages/join/${code}`

export const isChatHandle = (v: string): boolean =>
  /^[a-z][a-z0-9_]{2,31}$/i.test(v)

export const chatGroupUrl = (handleOrId: string): string =>
  `${window.location.origin}/groups/${handleOrId}`

export const chatMessageUrl = (id: string, seq: number): string =>
  `${window.location.origin}/messages/${id}?seq=${seq}`
