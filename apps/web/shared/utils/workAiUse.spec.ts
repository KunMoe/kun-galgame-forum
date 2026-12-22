import { describe, expect, it } from 'vitest'
import { workAiUse } from './workAiUse'

const tags = (...ids: string[]) => ids.map((id) => ({ id }))

describe('workAiUse', () => {
  it('tells a whole declaration from a partial one', () => {
    expect(workAiUse(tags('1', '8973'))?.label).toBe('AI 生成')
    expect(workAiUse(tags('8603'))?.label).toBe('部分使用 AI')
  })

  it('does not take a VNDB vote for a declaration', () => {
    expect(workAiUse(tags('5725', '715', '5922', '5924'))).toBeNull()
  })
})
