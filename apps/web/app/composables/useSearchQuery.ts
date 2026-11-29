import { watchDebounced } from '@vueuse/core'

const searchField: QueryField<string> = {
  parse: (raw) => (raw ?? '').trim(),
  format: (value) => value
}

// `keyword` is what the box shows, `q` is the search in the URL, written once
// the reader stops typing. As component-local refs both died with the page:
// opening a search result and pressing back landed on the unsearched list.
export const useSearchQuery = () => {
  const { q } = useQueryState({ q: searchField })
  const keyword = ref(q.value)
  let written = q.value
  let leaving = false

  // Until the next page's code has loaded, a write here is a newer navigation
  // and cancels the one to it: the result just clicked never opened.
  onBeforeRouteLeave(() => {
    leaving = true
  })
  watch(keyword, () => {
    leaving = false
  })
  watchDebounced(
    keyword,
    (value) => {
      const next = value.trim()
      if (!leaving && next !== written) {
        written = next
        q.value = next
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

  return { keyword, q }
}
