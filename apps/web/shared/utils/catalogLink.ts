import type { CatalogLink } from './api/schemas'

const siteLabels: Record<string, string> = {
  official_site: '官方网站',
  twitter: 'X',
  cien: 'Ci-en',
  steam: 'Steam',
  pixiv: 'pixiv',
  vndb: 'VNDB',
  bangumi: 'Bangumi',
  erogamescape: '批评空间',
  dlsite: 'DLsite',
  dmm: 'DMM',
  getchu: 'Getchu',
  howlongtobeat: 'HowLongToBeat'
}

const hostLabels: [string, string][] = [
  ['ci-en.dlsite.com', 'Ci-en'],
  ['wikipedia.org', '维基百科'],
  ['wikidata.org', 'Wikidata'],
  ['youtube.com', 'YouTube'],
  ['nicovideo.jp', 'niconico'],
  ['x.com', 'X'],
  ['twitter.com', 'X'],
  ['pixiv.net', 'pixiv'],
  ['fanbox.cc', 'pixivFANBOX'],
  ['fantia.jp', 'Fantia'],
  ['patreon.com', 'Patreon'],
  ['booth.pm', 'BOOTH'],
  ['melonbooks.co.jp', 'Melonbooks'],
  ['steampowered.com', 'Steam'],
  ['dlsite.com', 'DLsite'],
  ['dmm.co.jp', 'DMM'],
  ['getchu.com', 'Getchu'],
  ['gamefaqs.gamespot.com', 'GameFAQs'],
  ['mobygames.com', 'MobyGames'],
  ['anidb.net', 'AniDB'],
  ['myanimelist.net', 'MyAnimeList'],
  ['bgm.tv', 'Bangumi'],
  ['bangumi.tv', 'Bangumi'],
  ['vndb.org', 'VNDB'],
  ['erogamescape.dyndns.org', '批评空间'],
  ['facebook.com', 'Facebook'],
  ['instagram.com', 'Instagram'],
  ['twitch.tv', 'Twitch'],
  ['soundcloud.com', 'SoundCloud'],
  ['tumblr.com', 'Tumblr'],
  ['itch.io', 'itch.io'],
  ['github.com', 'GitHub']
]

const hostOf = (url: string): string => {
  try {
    return new URL(url).hostname.toLowerCase().replace(/^www\./, '')
  } catch {
    return ''
  }
}

export const catalogLinkLabel = (site: string, url: string): string => {
  const known = siteLabels[site]
  if (known) {
    return known
  }
  const host = hostOf(url)
  if (!host) {
    return site
  }
  const match = hostLabels.find(
    ([suffix]) => host === suffix || host.endsWith(`.${suffix}`)
  )
  return match ? match[1] : host
}

const addressOf = (url: string): string => {
  try {
    const { pathname, search } = new URL(url)
    return `${hostOf(url)}${pathname.replace(/\/$/, '')}${search}`
  } catch {
    return url
  }
}

const isShared = (values: string[], value: string) =>
  values.filter((v) => v === value).length > 1

export const workLinkItems = (
  links: CatalogLink[]
): { url: string; name: string }[] => {
  const named = [
    ...links.filter((l) => l.is_identity),
    ...links.filter((l) => !l.is_identity)
  ].map((l) => ({
    url: l.url,
    name: [catalogLinkLabel(l.site, l.url), l.is_identity && l.page_id]
      .filter(Boolean)
      .join(' ')
  }))
  return named.map(({ url, name }) => {
    const hosts = named.filter((l) => l.name === name).map((l) => hostOf(l.url))
    if (hosts.length === 1) {
      return { url, name }
    }
    const host = hostOf(url)
    const address = !host || isShared(hosts, host) ? addressOf(url) : host
    return { url, name: name === host ? address : `${name} ${address}` }
  })
}
