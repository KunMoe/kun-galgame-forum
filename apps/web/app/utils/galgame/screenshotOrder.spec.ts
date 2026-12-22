import { describe, expect, it } from 'vitest'
import type { WorkScreenshot } from '#shared/utils/api/schemas'
import { orderPreviewScreenshots } from './screenshotOrder'

const shots = (site: string, count: number, from = 0): WorkScreenshot[] =>
  Array.from({ length: count }, (_, i) => ({
    object: 'work_screenshot',
    image: null,
    caption: `${site}${i}`,
    site,
    sort_order: from + i
  }))

const order = (list: WorkScreenshot[]) =>
  orderPreviewScreenshots(list).map((s) => s.caption)

describe('orderPreviewScreenshots', () => {
  it('alternates VNDB with the other sources, and keeps DLsite and Getchu apart', () => {
    expect(
      order([
        ...shots('vndb', 4),
        ...shots('getchu', 2, 4),
        ...shots('dlsite', 3, 6)
      ])
    ).toEqual([
      'vndb0',
      'dlsite0',
      'vndb1',
      'dlsite1',
      'vndb2',
      'dlsite2',
      'vndb3',
      'getchu0',
      'getchu1'
    ])
  })

  it('keeps the catalog order inside one source', () => {
    expect(order(shots('steam', 3).reverse())).toEqual([
      'steam0',
      'steam1',
      'steam2'
    ])
  })

  it('returns nothing for a work without screenshots', () => {
    expect(order([])).toEqual([])
  })
})
