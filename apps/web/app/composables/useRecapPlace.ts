// Where the reader was. A cookie rather than local storage: the server then
// renders that page at once instead of showing the cover first.
export const useRecapPlace = (recap: string) => {
  const cookie = useCookie<Record<string, string>>('kungal-annual-recap', {
    default: () => ({}),
    maxAge: 60 * 60 * 24 * 60,
    sameSite: 'lax'
  })
  return {
    name: cookie.value?.[recap] ?? '',
    // One place at a time keeps the cookie from growing with every shared link.
    save: (page: string) => {
      cookie.value = { [recap]: page }
    }
  }
}
