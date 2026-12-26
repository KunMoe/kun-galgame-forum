// The newest year the signed-in user has a recap for.
export const useAnnualRecapYear = () => {
  const { data } = useKunApi('annual-recaps', (api, { signal }) =>
    api.GET('/me/annual-recaps', { signal })
  )
  return computed(() => data.value?.items[0]?.year ?? null)
}
