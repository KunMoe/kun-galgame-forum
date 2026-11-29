import { watchDebounced } from '@vueuse/core'
import { isLeaving } from '~/utils/queryState'

const searchField: QueryField<string> = {
  parse: (raw) => (raw ?? '').trim(),
  format: (value) => value
}

// `keyword` is what the box shows, `q` is the search in the URL, written once
// the reader stops typing. As component-local refs both died with the page:
// opening a search result and pressing back landed on the unsearched list.
export const useSearchQuery = ({
  key = 'q',
  pageKey
}: { key?: string; pageKey?: string } = {}) => {
  const state = useQueryState({ [key]: searchField })
  const q = computed(() => state[key]!.value)
  const writeQuery = useQueryWriter()
  const router = useRouter()
  const route = useRoute()
  const keyword = ref(q.value)
  let written = q.value

  const patchFor = (next: string) => ({
    [key]: next || undefined,
    ...(pageKey ? { [pageKey]: undefined } : {})
  })

  watchDebounced(
    keyword,
    (value) => {
      const next = value.trim()
      if (next !== written && !isLeaving(router, route.path)) {
        written = next
        writeQuery(patchFor(next))
      }
    },
    { debounce: 500, maxWait: 1000 }
  )
  watch(q, (value) => {
    if (value !== written) {
      written = value
      keyword.value = value
    }
  })

  // Words typed less than a debounce before a result was opened never reached
  // the URL, so back showed the list without them. The entry being left takes
  // them without a navigation; its saved scroll position stays with it.
  onBeforeRouteLeave((_to, from) => {
    const next = keyword.value.trim()
    if (next === q.value) {
      return
    }
    const query = Object.fromEntries(
      Object.entries({ ...from.query, ...patchFor(next) }).filter(
        ([, value]) => value !== undefined
      )
    )
    router.options.history.replace(
      router.resolve({ path: from.path, query, hash: from.hash }).fullPath
    )
  })

  return { keyword, q }
}
