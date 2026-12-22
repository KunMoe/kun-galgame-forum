import type { WorkTag } from './api/schemas'

// Catalog's two declared-AI tags. 由AI生成的资产 (5725) and its image, story and
// music children are VNDB votes meaning "some or all assets"; the first chip
// read them as AI 生成 on works whose store page says only partly.
const DECLARED_AI = [
  { tagId: '8603', label: '部分使用 AI' },
  { tagId: '8973', label: 'AI 生成' }
]

export const workAiUse = (tags: Pick<WorkTag, 'id'>[]) =>
  DECLARED_AI.find(({ tagId }) => tags.some((tag) => tag.id === tagId)) ?? null
