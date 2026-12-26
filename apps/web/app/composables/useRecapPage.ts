import type { RecapSceneName } from '~/constants/annualRecapScene'

// What a page animates by. The page being turned away from stays seen until the
// turn has covered it: its numbers used to fall back to 0 in plain view.
export const useRecapPage = (name: RecapSceneName) => {
  const { current, leaving, hasMoved } = inject(RECAP_STAGE)!
  const seen = computed(() => current.value === name || leaving.value === name)
  const armed = ref(hasMoved.value || !seen.value)
  provide(RECAP_PANEL, { armed, seen })
  return { armed, seen }
}
