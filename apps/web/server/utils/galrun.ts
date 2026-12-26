export type GalrunWork = { display_name: string; vndb: string | null }

export const GALRUN_ORIGIN = 'https://galrun.com'

// One work can be several games there: v15105 is one page here (Re:tell Ⅰ+Ⅱ)
// and two entries in their list.
export const galrunGamesOf = (
  works: Record<string, GalrunWork>,
  vndbId: string
) =>
  Object.entries(works)
    .filter(([, work]) => work.vndb === vndbId)
    .map(([slug, work]) => ({
      name: work.display_name,
      url: `${GALRUN_ORIGIN}/go/${encodeURIComponent(slug)}`
    }))
    .sort((a, b) => a.name.localeCompare(b.name))
