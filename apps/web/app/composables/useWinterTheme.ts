import { ENABLE_KUN_VISUAL_NOVEL_FORUM_WINTER_THEME } from '~/config/theme'

export const useWinterTheme = () => {
  const cookie = useCookie<boolean>('kungalgame-winter', {
    default: () => true,
    maxAge: 60 * 60 * 24 * 30,
    sameSite: 'lax'
  })
  const preference = useState('kungalgame-winter', () => cookie.value)

  const isWinter = computed(
    () => ENABLE_KUN_VISUAL_NOVEL_FORUM_WINTER_THEME && preference.value
  )

  const toggleWinter = () => {
    preference.value = !preference.value
    cookie.value = preference.value
  }

  return { isWinter, toggleWinter }
}
