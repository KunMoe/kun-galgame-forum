import { describe, expect, it } from 'vitest'
import { ANNUAL_RECAP_PERSONA } from '../../app/constants/annualRecap'
import type { AnnualRecap } from '../../shared/utils/api/schemas'
import { annualRecapToOgCard, RECAP_CARD_HIGHLIGHTS } from './annualRecapOgCard'

const recap = (over: object = {}) =>
  ({
    year: 2026,
    joined_at: '2024-01-01T00:00:00Z',
    persona: 'uploader',
    owner: { id: '7', name: '名'.repeat(120), avatar: null },
    discussion: { topic_count: 999, reply_count: 9999, comment_count: 99999 },
    games: {
      is_private: false,
      played_count: 12345,
      collected_count: 12345,
      favorite_tags: []
    },
    ratings: { rating_count: 1234 },
    contribution: {
      resource_count: 1234,
      download_count: 123456789,
      edit_count: 1,
      quiz_count: 0
    },
    response: {
      received_like_count: 12,
      given_reaction_count: 34,
      received_upvote_count: 0,
      favorited_topic_count: 0
    },
    quiz_answers: { answer_count: 56, correct_count: 1 },
    checkin: { checkin_count: 78 },
    galgame_index: { index_score: 1007 },
    ...over
  }) as unknown as AnnualRecap

// The renderer answers 400 instead of shortening, so a limit passed here is a
// broken picture on every post of that user's link.
describe('annualRecapToOgCard', () => {
  it('stays inside the limits of the recap template', () => {
    for (const persona of Object.keys(ANNUAL_RECAP_PERSONA)) {
      const { template, fields } = annualRecapToOgCard(
        recap({ persona }),
        Date.parse('2027-01-01T00:00:00Z')
      )
      expect(template).toBe('recap')
      expect([...(fields.name as string)].length).toBeLessThanOrEqual(80)
      expect((fields.title as string).length).toBeLessThanOrEqual(12)
      const stats = fields.stats as { label: string; value: string }[]
      expect(stats).toHaveLength(4)
      for (const stat of stats) {
        expect(stat.label.length).toBeLessThanOrEqual(12)
        expect(stat.value.length).toBeLessThanOrEqual(12)
      }
    }
  })

  it('puts what earned the persona right after the index', () => {
    for (const persona of Object.keys(ANNUAL_RECAP_PERSONA)) {
      const { fields } = annualRecapToOgCard(recap({ persona }), Date.now())
      const labels = (fields.stats as { label: string }[]).map((s) => s.label)
      expect(labels.slice(0, 3)).toEqual([
        'Galgame 指数',
        ...RECAP_CARD_HIGHLIGHTS[persona as keyof typeof RECAP_CARD_HIGHLIGHTS]
      ])
    }
  })

  it('leaves the avatar out for a user without one', () => {
    expect(annualRecapToOgCard(recap(), Date.now()).fields.avatar).toBe(
      undefined
    )
  })
})
