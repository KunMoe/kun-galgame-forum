import { describe, expect, it } from 'vitest'
import { workAiUse } from './workAiUse'

const tags = (...ids: string[]) => ids.map((id) => ({ id }))

describe('workAiUse', () => {
  it('says nothing about a work without an AI tag', () => {
    expect(workAiUse(tags('1', '714', '2'))).toBeNull()
  })

  it('tells a whole declaration from a partial one', () => {
    expect(workAiUse(tags('5725'))).toEqual({ tagId: '5725', label: 'AI 生成' })
    expect(workAiUse(tags('8603'))).toEqual({
      tagId: '8603',
      label: '部分使用 AI'
    })
  })

  it('names the parts that are known', () => {
    expect(workAiUse(tags('5924', '715'))?.label).toBe('AI 生成 · 图像、音乐')
  })

  it('keeps the partial declaration when the general tag is there too', () => {
    expect(workAiUse(tags('5725', '8603', '715'))).toEqual({
      tagId: '8603',
      label: '部分使用 AI · 图像'
    })
  })
})
