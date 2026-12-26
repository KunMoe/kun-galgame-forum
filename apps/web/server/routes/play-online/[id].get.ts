import {
  GALRUN_ORIGIN,
  galrunGamesOf,
  type GalrunWork
} from '../../utils/galrun'

const getGalrunWorks = defineCachedFunction(
  () =>
    $fetch<Record<string, GalrunWork>>(`${GALRUN_ORIGIN}/assets/works.json`, {
      timeout: 3000,
      retry: 0
    }),
  { name: 'galrun-works', getKey: () => 'all', swr: true, maxAge: 60 * 60 }
)

// Not under server/api: in production /api/* is routed to the Go service, so
// the browser would never reach this handler there.
export default defineEventHandler(async (event) => {
  const { vndb } = getQuery(event)
  return galrunGamesOf(
    await getGalrunWorks(),
    getRouterParam(event, 'id') ?? '',
    typeof vndb === 'string' ? vndb : undefined
  )
})
