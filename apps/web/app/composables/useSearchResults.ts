import type { ApiClient } from '#shared/utils/api/client'
import { settle, type ApiResult } from '#shared/utils/api/problem'

type Found<T> = { q: string; items: T[] }

// useAsyncData keeps the last key's data until the new one lands, so each
// answer carries the words it answers: without them the previous search was
// drawn, and counted, as the result of the new one.
export const useSearchResults = <T>(
  key: MaybeRefOrGetter<string>,
  q: Ref<string>,
  call: (
    client: ApiClient,
    q: string,
    signal: AbortSignal
  ) => Promise<{ data?: { items: T[] }; error?: unknown; response: Response }>
) => {
  const { data, status, problem } = useKunApi<Found<T>>(
    () => `${toValue(key)}:${q.value}`,
    async (client, { signal }): Promise<ApiResult<Found<T>>> => {
      const asked = q.value
      if (!asked) {
        return { ok: true, data: { q: '', items: [] } }
      }
      const res = await settle(call(client, asked, signal))
      return res.ok
        ? { ok: true, data: { q: asked, items: res.data.items } }
        : res
    }
  )

  return {
    results: computed(() =>
      data.value?.q === q.value ? data.value.items : []
    ),
    searching: computed(() => !!q.value && status.value === 'pending'),
    problem
  }
}
