import { describe, expect, it } from 'vitest'
import { galrunGamesOf } from './galrun'

const works = {
  senren: { display_name: '千恋＊万花', vndb: 'v19073' },
  v15105_2: { display_name: '少女骑士物语 Re:tell II', vndb: 'v15105' },
  v15105: { display_name: '少女骑士物语 Re:tell', vndb: 'v15105' },
  unlisted: { display_name: 'no VNDB entry', vndb: null }
}

describe('galrunGamesOf', () => {
  it('links by slug, which is not always the VNDB id', () => {
    expect(galrunGamesOf(works, 'v19073')).toEqual([
      { name: '千恋＊万花', url: 'https://galrun.com/go/senren' }
    ])
  })

  it('returns every game of one VNDB entry, first part first', () => {
    expect(galrunGamesOf(works, 'v15105').map((game) => game.url)).toEqual([
      'https://galrun.com/go/v15105',
      'https://galrun.com/go/v15105_2'
    ])
  })

  it('matches the whole id', () => {
    expect(galrunGamesOf(works, 'v1510')).toEqual([])
  })
})
