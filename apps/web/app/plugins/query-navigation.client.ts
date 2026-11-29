import { trackNavigations } from '~/utils/queryState'

export default defineNuxtPlugin(() => {
  trackNavigations(useRouter())
})
