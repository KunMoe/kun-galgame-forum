// @vitest-environment nuxt
import { afterEach, expect, it, vi } from 'vitest'

afterEach(() => {
  vi.unstubAllGlobals()
})

it('is still in place after Nuxt has set the router up', async () => {
  const observe = vi.fn()
  vi.stubGlobal(
    'ResizeObserver',
    class {
      observe = observe
      disconnect = () => {}
    }
  )
  const router = useRouter()
  const route = router.currentRoute.value
  const nuxtApp = useNuxtApp()
  const landed = router.options.scrollBehavior!(
    route as never,
    { ...route, path: '/somewhere-else' } as never,
    { left: 0, top: 700 }
  )
  await nuxtApp.callHook('page:loading:end')
  expect(await landed).toEqual({ left: 0, top: 700 })
  expect(observe).toHaveBeenCalledWith(document.documentElement)
  window.dispatchEvent(new Event('wheel'))
})
