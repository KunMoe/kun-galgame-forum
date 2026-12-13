import type { ListLibraryWorksQuery } from '#shared/utils/api/schemas'
import { PLATFORM_OPTIONS } from '#shared/utils/galgameResourceVocab'
import { KUN_GALGAME_ORIGINAL_LANGUAGE_OPTIONS } from '~/constants/galgame'
import { TAG_FILTER_MAX } from '~/components/search/items'

type Platform = NonNullable<ListLibraryWorksQuery['platforms']>[number]
type OriginalLanguage = NonNullable<
  ListLibraryWorksQuery['original_languages']
>[number]

const PLATFORMS = new Set<string>(PLATFORM_OPTIONS.map((o) => o.value))
const LANGUAGES = new Set<string>(
  KUN_GALGAME_ORIGINAL_LANGUAGE_OPTIONS.map((o) => o.value)
)

export const librarySortToken = (
  field: string,
  order: string
): NonNullable<ListLibraryWorksQuery['sort']> => {
  if (
    field === 'release_date' ||
    field === 'released_desc' ||
    field === 'released_asc'
  ) {
    return order === 'asc' || field === 'released_asc'
      ? 'released_asc'
      : 'released_desc'
  }
  if (field === 'time' || field === 'updated' || field === 'updated_desc') {
    return 'updated_desc'
  }
  if (field === 'relevance' || field === 'relevance_desc') {
    return 'relevance_desc'
  }
  return 'popularity_desc'
}

// popularity is a catalog sort and the local list cannot answer it, so only the
// library page may ask for it as its default.
const LIBRARY_FILTER_SCHEMA = {
  page: queryPage(),
  sortField: queryString('popularity'),
  sortOrder: queryEnum(['desc', 'asc'] as const, 'desc'),
  releasedFrom: queryString(),
  releasedTo: queryString(),
  q: queryString(),
  tags: queryIds(),
  anyTags: queryIds(),
  noneTags: queryIds(),
  tagTree: queryEnum(['', '1'] as const, ''),
  company: queryIds(),
  platforms: queryList((item) =>
    PLATFORMS.has(item) ? (item as Platform) : undefined
  ),
  langs: queryList((item) =>
    LANGUAGES.has(item) ? (item as OriginalLanguage) : undefined
  ),
  playtime: queryString()
}

export type LibraryFilters = QueryValues<typeof LIBRARY_FILTER_SCHEMA>

export const LIBRARY_TAG_COLUMNS = ['tags', 'anyTags', 'noneTags'] as const
export type LibraryTagColumn = (typeof LIBRARY_TAG_COLUMNS)[number]

export const useLibraryFilters = () => {
  const filters = useQueryState(LIBRARY_FILTER_SCHEMA, { pageKey: 'page' })

  const toggleTag = (column: LibraryTagColumn, id: number) => {
    const f = filters.state.value
    const next = Object.fromEntries(
      LIBRARY_TAG_COLUMNS.map((c) => [c, f[c].filter((tag) => tag !== id)])
    ) as Record<LibraryTagColumn, number[]>
    if (!f[column].includes(id)) {
      next[column] = [...next[column], id].slice(0, TAG_FILTER_MAX)
    }
    filters.set(next)
  }

  return { ...filters, limit: 24, toggleTag }
}

export const useLibraryWorksQuery = () => {
  const filters = useLibraryFilters()
  const { allowsNsfw } = useContentStance()
  const { excludeQuery } = useTagBlocks()
  const { showKUNGalgameAllOriginalLanguages } = storeToRefs(
    usePersistSettingsStore()
  )

  const query = computed<ListLibraryWorksQuery>(() => {
    const f = filters.state.value
    const playtime = parseCountRange(f.playtime)
    const ids = (list: number[]) => list.map(String)
    return {
      page: f.page,
      limit: filters.limit,
      sort: librarySortToken(f.sortField, f.sortOrder),
      ...(f.releasedFrom ? { released_from: f.releasedFrom } : {}),
      ...(f.releasedTo ? { released_to: f.releasedTo } : {}),
      ...(f.q ? { q: f.q } : {}),
      ...(f.tags.length ? { tag_ids: ids(f.tags) } : {}),
      ...(f.anyTags.length ? { any_tag_ids: ids(f.anyTags) } : {}),
      ...(f.noneTags.length ? { none_tag_ids: ids(f.noneTags) } : {}),
      ...(f.tagTree ? { include_tag_descendants: true } : {}),
      ...(f.company.length === 1 ? { company_id: String(f.company[0]) } : {}),
      ...(f.company.length > 1 ? { company_ids: ids(f.company) } : {}),
      ...(f.platforms.length ? { platforms: f.platforms } : {}),
      ...(f.langs.length ? { original_languages: f.langs } : {}),
      ...(playtime.min ? { min_playtime_minutes: playtime.min } : {}),
      ...(playtime.max ? { max_playtime_minutes: playtime.max } : {}),
      include_nsfw: allowsNsfw.value,
      include_all_original_languages: showKUNGalgameAllOriginalLanguages.value,
      ...excludeQuery.value
    }
  })

  return { ...filters, query }
}
