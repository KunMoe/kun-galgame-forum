import { describe, expect, it } from 'vitest'
import type { CatalogLink } from './api/schemas'
import { workLinkItems } from './catalogLink'

const link = (
  site: string,
  url: string,
  page_id: string | null = null
): CatalogLink => ({ site, url, page_id, is_identity: page_id !== null })

const names = (links: CatalogLink[]) => workLinkItems(links).map((l) => l.name)

describe('workLinkItems', () => {
  it('puts the identity pages first and names them by id', () => {
    expect(
      names([
        link('official_site', 'https://key.visualarts.gr.jp/stella/'),
        link('vndb', 'https://vndb.org/v33175', 'v33175')
      ])
    ).toEqual(['VNDB v33175', '官方网站'])
  })

  it('tells links with one label apart by host', () => {
    expect(
      names([
        link('official_site', 'https://entergram.co.jp/kinkoigt'),
        link('official_site', 'https://www.nekonyansoft.com/shop/product/48')
      ])
    ).toEqual(['官方网站 entergram.co.jp', '官方网站 nekonyansoft.com'])
  })

  it('adds the path when the host is the same too', () => {
    expect(
      names([
        link('twitter', 'https://x.com/sagaplanets'),
        link('twitter', 'https://x.com/entergram/')
      ])
    ).toEqual(['X x.com/sagaplanets', 'X x.com/entergram'])
  })

  it('does not repeat the host for a site known only by its host', () => {
    expect(
      names([
        link('web', 'https://example.com/a'),
        link('web', 'https://example.com/b')
      ])
    ).toEqual(['example.com/a', 'example.com/b'])
  })
})
