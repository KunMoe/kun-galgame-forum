import { existsSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import type { AnnualRecap } from '#shared/utils/api/schemas'
import { ANNUAL_RECAP_PERSONA } from '~/constants/annualRecap'
import { recapFacts, recapOgCard, recapSeo } from './annualRecapSeo'

const now = Date.parse('2027-01-02T00:00:00Z')
const recap = (over: object = {}) =>
  ({
    year: 2026,
    joined_at: '2025-01-02T00:00:00Z',
    persona: 'regular',
    owner: { id: '7', name: '小明' },
    discussion: { topic_count: 0, reply_count: 0, comment_count: 0 },
    games: null,
    ratings: null,
    contribution: null,
    response: null,
    quiz_answers: null,
    checkin: null,
    galgame_index: { index_score: 73, ranking: 1200, recap_count: 2857 },
    ...over
  }) as unknown as AnnualRecap

describe('what a published recap tells search engines', () => {
  it('names the owner and what set their year apart', () => {
    const { title, description } = recapSeo(
      recap({
        checkin: { checkin_count: 59 },
        games: { played_count: 0, collected_count: 1031 }
      }),
      now
    )
    expect(title).toBe('小明 的 2026 年终总结：打卡小怪兽')
    expect(description).toContain('在 2,857 人里排第 1,200')
    expect(description).toContain('收藏了 1,031 部，签到 59 天，陪伴论坛')
    expect(description).not.toMatch(/undefined|null|NaN|[{}]/)
  })

  it('leaves out what did not happen, and always has something to say', () => {
    expect(recapFacts(recap(), now)).toHaveLength(1)
  })

  it('has a preview picture for every persona', () => {
    const images = [
      recapOgCard('cover').ogImage,
      ...Object.keys(ANNUAL_RECAP_PERSONA).map(
        (persona) => recapSeo(recap({ persona }), now).ogImage
      )
    ]
    for (const image of images) {
      expect(existsSync(`public${new URL(image).pathname}`), image).toBe(true)
    }
  })
})
