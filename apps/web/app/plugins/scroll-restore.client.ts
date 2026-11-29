import { restoreScrollAsPageGrows } from '~/utils/scrollRestore'

export default defineNuxtPlugin((nuxtApp) => {
  // Nuxt's router plugin assigns router.options.scrollBehavior at the end of
  // app:created, so a wrapper put in place by this setup is overwritten.
  nuxtApp.hook('app:mounted', () => restoreScrollAsPageGrows(useRouter()))
})
