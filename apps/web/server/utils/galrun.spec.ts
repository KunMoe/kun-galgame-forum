import { describe, expect, it } from 'vitest'
import { galrunGamesOf } from './galrun'

const works = {
  senren: { display_name: '千恋＊万花', vndb: 'v19073' },
  v15105_2: { display_name: '少女骑士物语 Re:tell II', vndb: 'v15105' },
  v15105: { display_name: '少女骑士物语 Re:tell', vndb: 'v15105' },
  v2002: { display_name: '命运石之门', vndb: 'v2002' },
  sg_reboot: {
    display_name: '命运石之门 RE:BOOT',
    vndb: 'v2002',
    kungal: '222214'
  },
  unlisted: { display_name: 'no VNDB entry', vndb: null }
}

describe('galrunGamesOf', () => {
  it('links by slug, which is not always the VNDB id', () => {
    expect(galrunGamesOf(works, '15', 'v19073')).toEqual([
      { name: '千恋＊万花', url: 'https://galrun.com/go/senren' }
    ])
  })

  it('returns every game of one VNDB entry, first part first', () => {
    expect(
      galrunGamesOf(works, '2678', 'v15105').map((game) => game.url)
    ).toEqual([
      'https://galrun.com/go/v15105',
      'https://galrun.com/go/v15105_2'
    ])
  })

  it('matches the whole id', () => {
    expect(galrunGamesOf(works, '1', 'v1510')).toEqual([])
  })

  it('lists a game that names its work id on that page only', () => {
    expect(galrunGamesOf(works, '60', 'v2002')).toEqual([
      { name: '命运石之门', url: 'https://galrun.com/go/v2002' }
    ])
    expect(galrunGamesOf(works, '222214')).toEqual([
      {
        name: '命运石之门 RE:BOOT',
        url: 'https://galrun.com/go/sg_reboot'
      }
    ])
  })

  it('offers nothing on a page without a VNDB id that no game names', () => {
    expect(galrunGamesOf(works, '1')).toEqual([])
  })
})
