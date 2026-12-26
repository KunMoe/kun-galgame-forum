import { readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'
import type { AnnualRecap } from '#shared/utils/api/schemas'
import { wrapPosterText } from '~/utils/annualRecapPoster'
import {
  ANNUAL_RECAP_ADDRESSES,
  recapDateText,
  recapGrowthText,
  recapDays,
  recapGamesHeadline,
  recapNightText,
  recapPosterStats,
  recapSeconds,
  recapText,
  recapTextParts
} from './annualRecap'

const recap = (over: Partial<AnnualRecap> = {}) =>
  ({
    joined_at: '2024-01-01T00:00:00Z',
    games: null,
    ratings: null,
    discussion: { topic_count: 0, reply_count: 0, comment_count: 0 },
    contribution: null,
    response: null,
    quiz_answers: null,
    checkin: null,
    galgame_index: { index_score: 0 },
    ...over
  }) as AnnualRecap

const filesIn = (dir: string): string[] =>
  readdirSync(dir, { withFileTypes: true }).flatMap((entry) =>
    entry.isDirectory()
      ? filesIn(join(dir, entry.name))
      : [join(dir, entry.name)]
  )

describe('how the recap addresses its reader', () => {
  it('replaces every {u} and never the same way twice in a row', () => {
    for (let seed = 0; seed < 300; seed++) {
      const names = recapTextParts('{u}和{u}还有{u}', seed)
        .filter((part) => part.isAddress)
        .map((part) => part.text)
      expect(names).toHaveLength(3)
      expect(names[0]).not.toBe(names[1])
      expect(names[1]).not.toBe(names[2])
      expect(recapText('{u}！', seed)).not.toContain('{u}')
    }
  })

  it('uses all three names, and the same ones for the same seed', () => {
    const drawn = Array.from({ length: 300 }, (_, seed) =>
      recapText('{u}', seed)
    )
    expect(new Set(drawn)).toEqual(new Set(ANNUAL_RECAP_ADDRESSES))
    expect(recapText('谢谢{u}', 42)).toBe(recapText('谢谢{u}', 42))
  })

  it('never says 你 or 您', () => {
    const files = [
      ...filesIn('app/components/annual-recap'),
      ...filesIn('app/pages/annual-recap'),
      'app/constants/annualRecap.ts',
      'app/utils/annualRecapPoster.ts'
    ]
    expect(files.length).toBeGreaterThan(15)
    for (const file of files) {
      expect(readFileSync(file, 'utf8'), file).not.toMatch(/[你您]/)
    }
  })
})

describe('recap numbers', () => {
  it('counts whole days and seconds since the account was created', () => {
    const now = Date.parse('2024-01-03T00:00:01Z')
    expect(recapSeconds('2024-01-01T00:00:00Z', now)).toBe(172_801)
    expect(recapDays('2024-01-01T00:00:00Z', now)).toBe(2)
    expect(recapSeconds('2024-01-05T00:00:00Z', now)).toBe(0)
  })

  it('prints days in Beijing time', () => {
    expect(recapDateText('2024-01-02T17:00:00Z')).toBe(' 2024 年 1 月 3 日')
    expect(recapNightText('2026-08-13T20:37:00Z')).toBe('8 月 14 日凌晨 04:37')
  })

  it('leads with the first thing the owner did with games', () => {
    const games = {
      is_private: false,
      played_count: 0,
      finished_count: 0,
      wished_count: 3,
      collected_count: 0,
      liked_work_count: 9,
      favorite_tags: [],
      favorite_maker: null
    }
    expect(recapGamesHeadline(games)).toMatchObject({ value: 3 })
    expect(recapGamesHeadline({ ...games, played_count: 2 })).toMatchObject({
      value: 2
    })
  })
})

describe('growth against last year', () => {
  it('says percent below three times, and times from there on', () => {
    expect(recapGrowthText(196, 100)).toBe('比去年多 96%')
    expect(recapGrowthText(80, 100)).toBe('比去年少 20%')
    expect(recapGrowthText(640, 100)).toBe('去年的 6.4 倍')
  })

  it('says nothing without a whole last year to compare with', () => {
    expect(recapGrowthText(7732, null)).toBe('')
    expect(recapGrowthText(5, 0)).toBe('')
  })
})

describe('the share image', () => {
  const games = { is_private: false, played_count: 12, collected_count: 40 }
  const now = Date.parse('2024-01-11T00:00:00Z')

  it('shows only what is there, at most eight numbers', () => {
    expect(recapPosterStats(recap(), now)).toEqual([
      { label: '陪伴鲲的天数', value: 10 }
    ])
  })

  it('leaves games out for an owner who keeps them private', () => {
    const labels = (isPrivate: boolean) =>
      recapPosterStats(
        recap({
          games: { ...games, is_private: isPrivate } as AnnualRecap['games']
        }),
        now
      ).map((stat) => stat.label)
    expect(labels(false)).toContain('玩过的作品')
    expect(labels(true)).toEqual(['陪伴鲲的天数'])
  })

  it('wraps by width and keeps closing marks off the start of a line', () => {
    const measure = (text: string) => text.length
    expect(wrapPosterText('一二三四五六七', 3, measure)).toEqual([
      '一二三',
      '四五六',
      '七'
    ])
    expect(wrapPosterText('一二三，四五', 3, measure)).toEqual([
      '一二三，',
      '四五'
    ])
  })
})
