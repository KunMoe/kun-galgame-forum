import type { WorkTag } from './api/schemas'

const AI_PARTLY_USED = '8603'
const AI_GENERATED = '5725'
const AI_PARTS: Record<string, string> = {
  '715': '图像',
  '5922': '剧情',
  '5924': '音乐'
}

export interface WorkAiUse {
  tagId: string
  label: string
}

export const workAiUse = (tags: Pick<WorkTag, 'id'>[]): WorkAiUse | null => {
  const ids = new Set(tags.map((tag) => tag.id))
  const parts = Object.keys(AI_PARTS).filter((id) => ids.has(id))
  const isPartly = ids.has(AI_PARTLY_USED)
  if (!isPartly && !ids.has(AI_GENERATED) && !parts.length) {
    return null
  }
  const base = isPartly ? '部分使用 AI' : 'AI 生成'
  return {
    tagId: isPartly ? AI_PARTLY_USED : AI_GENERATED,
    label: parts.length
      ? `${base} · ${parts.map((id) => AI_PARTS[id]).join('、')}`
      : base
  }
}
