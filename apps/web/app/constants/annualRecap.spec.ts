import { readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'
import type { AnnualRecap } from '#shared/utils/api/schemas'
import { wrapPosterText } from '~/utils/annualRecapPoster'
import {
  absentLine,
  appLine,
  calendarLine,
  contributionLine,
  daysLine,
  drawLine,
  endingLine,
  feedbackLine,
  gamesLine,
  growthLine,
  indexLine,
  lostLine,
  openSourceLine,
  quizLine,
  ratingsLine,
  responseLine,
  signInLine,
  sisterLine,
  sitesLine,
  talkLine,
  visitorEndingLine
} from './annualRecapLines'
import displayFont from './annualRecapFont.json'
import { RECAP_SCENE, RECAP_SPEAKER } from './annualRecapScene'
import {
  ANNUAL_RECAP_NAMES,
  ANNUAL_RECAP_PERSONA,
  recapCountedText,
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

const scores = (over: object) =>
  ({
    is_private: false,
    played_count: 0,
    finished_count: 0,
    wished_count: 0,
    collected_count: 0,
    liked_work_count: 0,
    favorite_tags: [],
    favorite_maker: null,
    ...over
  }) as NonNullable<AnnualRecap['games']>

// Every branch of every line, so a stray brace or a name in all of them shows.
const allLines = [
  daysLine(1153),
  ...[0, 1, 2].map((i) =>
    sitesLine({ has_visited_moyu: i === 1, has_visited_letmoe: i === 2 })
  ),
  gamesLine(scores({ collected_count: 80 })),
  gamesLine(scores({ collected_count: 3 })),
  gamesLine(scores({ collected_count: 80, played_count: 5 })),
  gamesLine(scores({ played_count: 10, finished_count: 9 })),
  gamesLine(scores({ played_count: 10, finished_count: 1 })),
  gamesLine(scores({ played_count: 4, finished_count: 1, wished_count: 25 })),
  gamesLine(scores({ played_count: 4, finished_count: 1 })),
  ...[8.5, 6, 7.4].map((average_overall) =>
    ratingsLine({
      average_overall,
      site_average_overall: 7.44
    } as NonNullable<AnnualRecap['ratings']>)
  ),
  ...[0, 4, 40, 400].map((posts) => talkLine(posts, '某人')),
  ...[
    [5, 5000],
    [5, 10],
    [0, 0]
  ].map(([resource_count, download_count]) =>
    contributionLine({
      resource_count,
      download_count
    } as NonNullable<AnnualRecap['contribution']>)
  ),
  sisterLine(),
  ...[
    [0, 5],
    [3, 90],
    [300, 5],
    [9, 9]
  ].map(([received_like_count, given_reaction_count]) =>
    responseLine({
      received_like_count,
      given_reaction_count,
      received_upvote_count: 0
    } as NonNullable<AnnualRecap['response']>)
  ),
  ...[9, 6, 2].map((correct_count) =>
    quizLine({ answer_count: 10, correct_count })
  ),
  ...[0, 40, 150].map(calendarLine),
  ...[1, 5, 150, 900, 2000].map((rank) => indexLine(rank, 2118)),
  growthLine(),
  openSourceLine(),
  appLine(),
  ...[null, 60, 120, 200, 312, 777].map(drawLine),
  feedbackLine(),
  endingLine(),
  visitorEndingLine(),
  absentLine(),
  signInLine(),
  lostLine()
]

describe('how the recap addresses its reader', () => {
  it('fills both kinds of name and never repeats one in a row', () => {
    for (let seed = 0; seed < 300; seed++) {
      const names = recapTextParts('{u}和{u}，还有{U}和{U}', seed)
        .filter((part) => part.isAddress)
        .map((part) => part.text)
      expect(names).toHaveLength(4)
      expect(names[0]).not.toBe(names[1])
      expect(names[2]).not.toBe(names[3])
      expect(names[2]).toMatch(/^你这/)
    }
  })

  it('uses every name, and the same ones for the same seed', () => {
    for (const token of ['u', 'U'] as const) {
      const drawn = Array.from({ length: 900 }, (_, seed) =>
        recapText(`{${token}}`, seed)
      )
      expect(new Set(drawn)).toEqual(new Set(ANNUAL_RECAP_NAMES[token]))
    }
    expect(recapText('谢谢{u}', 42)).toBe(recapText('谢谢{u}', 42))
  })

  it('says 你 only inside a name, and 您 never', () => {
    const files = [
      ...filesIn('app/components/annual-recap'),
      ...filesIn('app/pages/annual-recap'),
      'app/constants/annualRecap.ts',
      'app/constants/annualRecapLines.ts',
      'app/constants/annualRecapScene.ts',
      'app/utils/annualRecapPoster.ts'
    ]
    expect(files.length).toBeGreaterThan(25)
    for (const file of files) {
      expect(readFileSync(file, 'utf8'), file).not.toMatch(/你(?!这)|您/)
    }
  })

  it('leaves no token unfilled and names the reader at most twice a line', () => {
    for (const line of allLines) {
      expect(recapText(line, 7)).not.toMatch(/[{}]|undefined|NaN/)
      const names = recapTextParts(line, 7).filter((part) => part.isAddress)
      expect(names.length, line).toBeLessThanOrEqual(2)
    }
    // A name in every line stops being teasing.
    expect(allLines.some((line) => !/\{[uU]\}/.test(line))).toBe(true)
  })
})

describe('the display font', () => {
  it('holds every character it is asked to set', () => {
    const wanted = [
      ...Object.values(RECAP_SCENE).flatMap((s) => [
        s.title,
        s.english,
        s.time
      ]),
      ...Object.values(RECAP_SPEAKER).map((s) => s.name),
      ...Object.values(ANNUAL_RECAP_PERSONA).map((p) => p.title),
      '0123456789,./ 部 Galgame 份评分 份资源 份喜欢 个条目 道题 句 次 天 秒 共',
      '萌萌点 致 偷看 的一年 从头开始 排行榜 回论坛 写给鲲 明年再来 BGM 开 关 称号 2026 年终总结 kungal App'
    ].join('')
    const missing = [...new Set(wanted)].filter(
      (char) => !displayFont.characters.includes(char)
    )
    expect(missing).toEqual([])
  })
})

describe('recap numbers', () => {
  it('says how far the numbers reach until the year is over in Beijing', () => {
    expect(recapCountedText('2026-12-26T11:40:00Z', 2026)).toBe(
      '数据截至 12 月 26 日'
    )
    expect(recapCountedText('2026-12-31T15:59:59Z', 2026)).toBe(
      '数据截至 12 月 31 日'
    )
    expect(recapCountedText('2026-12-31T16:00:00Z', 2026)).toBe('')
  })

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
