// The year of a recap the signed-in user has not opened, from GET /me.
export const useAnnualRecapInvite = () =>
  useState<number | null>('annual-recap-invite', () => null)
