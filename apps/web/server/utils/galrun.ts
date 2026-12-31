export type GalrunWork = {
  display_name: string
  vndb: string | null
  kungal?: string
}

export const GALRUN_ORIGIN = 'https://galrun.com'

// One work can be several games there: v15105 is one page here (Re:tell Ⅰ+Ⅱ)
// and two entries in their list. The reverse happens too: v2002 is two pages
// here, and RE:BOOT was offered on the 2009 original's page until their list
// named its work id in `kungal`.
export const galrunGamesOf = (
  works: Record<string, GalrunWork>,
  workId: string,
  vndbId?: string
) =>
  Object.entries(works)
    .filter(([, work]) =>
      work.kungal ? work.kungal === workId : !!vndbId && work.vndb === vndbId
    )
    .map(([slug, work]) => ({
      name: work.display_name,
      url: `${GALRUN_ORIGIN}/go/${encodeURIComponent(slug)}`
    }))
    .sort((a, b) => a.name.localeCompare(b.name))
