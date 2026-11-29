import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import {
  createMemoryHistory,
  createRouter,
  type RouterScrollBehavior
} from 'vue-router'
import { restoreScrollAsPageGrows } from './scrollRestore'

const { isHistoryPop } = vi.hoisted(() => ({ isHistoryPop: vi.fn() }))
vi.mock('./historyPop', () => ({ isHistoryPop }))

const VIEWPORT = 900
const saved = { left: 0, top: 700 }

let pageHeight = VIEWPORT
let position = 0
const scrollTo = vi.fn(({ top }: { top: number }) => {
  position = Math.min(top, pageHeight - VIEWPORT)
})

const observers: FakeObserver[] = []
class FakeObserver {
  connected = false
  constructor(readonly callback: () => void) {
    observers.push(this)
  }
  observe = (el: Element) => {
    this.connected = el === document.documentElement
  }
  unobserve = () => {}
  disconnect = () => {
    this.connected = false
  }
}

const growTo = (height: number) => {
  pageHeight = height
  observers.filter((o) => o.connected).forEach((o) => o.callback())
}

const stub = { template: '<div />' }
const keepSaved: RouterScrollBehavior = (_to, _from, kept) => kept ?? false

const setup = async (original: RouterScrollBehavior = keepSaved) => {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: ['/list', '/work'].map((path) => ({ path, component: stub }))
  })
  router.options.scrollBehavior = original
  restoreScrollAsPageGrows(router)
  await router.push('/work')
  await router.push('/list')
  await vi.advanceTimersByTimeAsync(0)
  scrollTo.mockClear()
  const back = (kept: Partial<typeof saved> | null = saved) =>
    router.options.scrollBehavior!(
      router.resolve('/list') as never,
      router.resolve('/work') as never,
      kept as typeof saved
    )
  return { router, back }
}

beforeEach(() => {
  vi.useFakeTimers()
  vi.stubGlobal('ResizeObserver', FakeObserver)
  vi.stubGlobal('scrollTo', scrollTo)
  isHistoryPop.mockReturnValue(false)
  pageHeight = VIEWPORT
  position = 0
  const root = document.documentElement
  vi.spyOn(root, 'scrollHeight', 'get').mockImplementation(() => pageHeight)
  vi.spyOn(root, 'clientHeight', 'get').mockReturnValue(VIEWPORT)
})

afterEach(() => {
  vi.runAllTimers()
  vi.useRealTimers()
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
  observers.length = 0
})

describe('restoreScrollAsPageGrows', () => {
  it('lands where the reader was once the list is back', async () => {
    const { back } = await setup()
    expect(await back()).toBe(saved)
    growTo(VIEWPORT)
    growTo(1823)
    expect(position).toBe(700)
  })

  it('never scrolls to the end of a page that is still too short', async () => {
    const { back } = await setup()
    await back()
    growTo(1200)
    growTo(1500)
    expect(scrollTo).not.toHaveBeenCalled()
  })

  it('leaves the reader alone once it has landed', async () => {
    const { back } = await setup()
    await back()
    growTo(1823)
    growTo(3000)
    expect(scrollTo).toHaveBeenCalledTimes(1)
  })

  it.each([
    [VIEWPORT + 698, 0],
    [VIEWPORT + 699, 1],
    [VIEWPORT + 700, 1]
  ])('at a page height of %i scrolls %i time', async (height, times) => {
    const { back } = await setup()
    await back()
    growTo(height)
    expect(scrollTo).toHaveBeenCalledTimes(times)
  })

  it('fills in a missing axis', async () => {
    const { back } = await setup()
    await back({ left: 30 })
    growTo(VIEWPORT)
    expect(scrollTo).toHaveBeenLastCalledWith({ left: 30, top: 0 })
    await back({ top: 700 })
    growTo(1823)
    expect(scrollTo).toHaveBeenLastCalledWith({ left: 0, top: 700 })
  })

  const inputs = [
    new WheelEvent('wheel', { deltaY: 40 }),
    new Event('touchstart'),
    new Event('pointerdown'),
    new Event('click'),
    new KeyboardEvent('keydown', { key: 'PageDown' })
  ]

  it.each(inputs)('stops for the reader’s input %#', async (event) => {
    const { back } = await setup()
    await back()
    window.dispatchEvent(event)
    growTo(1823)
    expect(scrollTo).not.toHaveBeenCalled()
  })

  it.each(['Shift', 'Control', 'Alt', 'Meta'])(
    'goes on after a lone %s key',
    async (key) => {
      const { back } = await setup()
      await back()
      window.dispatchEvent(new KeyboardEvent('keydown', { key }))
      growTo(1823)
      expect(position).toBe(700)
    }
  )

  it('stops for another page opened before the router has scrolled', async () => {
    let finish = () => {}
    const { router, back } = await setup((_to, _from, kept) =>
      kept
        ? new Promise((resolve) => {
            finish = () => resolve(kept)
          })
        : false
    )
    const landed = back()
    await router.push('/work')
    finish()
    await landed
    growTo(1823)
    expect(scrollTo).not.toHaveBeenCalled()
  })

  it('hands a push to the router’s own scrollBehavior', async () => {
    const { back } = await setup(() => ({ left: 0, top: 0 }))
    expect(await back(null)).toEqual({ left: 0, top: 0 })
  })

  it('stops for input that arrives before the router has scrolled', async () => {
    let finish = () => {}
    const { back } = await setup(
      (_to, _from, kept) =>
        new Promise((resolve) => {
          finish = () => resolve(kept!)
        })
    )
    const landed = back()
    window.dispatchEvent(new WheelEvent('wheel', { deltaY: 40 }))
    finish()
    expect(await landed).toBe(saved)
    growTo(1823)
    expect(scrollTo).not.toHaveBeenCalled()
  })

  it('stops for input a component keeps from bubbling', async () => {
    const button = document.body.appendChild(document.createElement('button'))
    button.addEventListener('pointerdown', (e) => e.stopPropagation())
    const { back } = await setup()
    await back()
    button.dispatchEvent(new Event('pointerdown', { bubbles: true }))
    button.remove()
    growTo(1823)
    expect(scrollTo).not.toHaveBeenCalled()
  })

  it.each([
    [-8, 0, 1],
    [8, 8, 1],
    [-8, 9, 0],
    [0, -8, 0]
  ])(
    'a wheel of %i by %i leaves %i scroll to do',
    async (deltaX, deltaY, times) => {
      const { back } = await setup()
      await back()
      window.dispatchEvent(new WheelEvent('wheel', { deltaX, deltaY }))
      growTo(1823)
      expect(scrollTo).toHaveBeenCalledTimes(times)
    }
  )

  it.each([
    [9_999, 1],
    [10_000, 0]
  ])('after %i ms leaves %i scroll to do', async (ms, times) => {
    const { back } = await setup()
    await back()
    vi.advanceTimersByTime(ms)
    growTo(1823)
    expect(scrollTo).toHaveBeenCalledTimes(times)
  })

  it('stops when the reader moves to another page', async () => {
    const { router, back } = await setup()
    await back()
    await router.push('/work')
    growTo(1823)
    expect(scrollTo).not.toHaveBeenCalled()
  })

  it('stops when the reader goes back again on the same path', async () => {
    const { router, back } = await setup()
    await back()
    isHistoryPop.mockReturnValue(true)
    await router.replace('/list?page=2')
    growTo(1823)
    expect(scrollTo).not.toHaveBeenCalled()
  })

  it('goes on when the page only rewrites its query', async () => {
    const { router, back } = await setup()
    await back()
    await router.replace('/list?page=2')
    growTo(1823)
    expect(position).toBe(700)
  })

  it.each([
    ['a push', null, keepSaved],
    ['a position the router replaced', saved, () => ({ left: 0, top: 5 })],
    ['a refusal to scroll', saved, () => false as const]
  ])('does not follow %s', async (_name, kept, original) => {
    const { back } = await setup(original)
    await back(kept)
    growTo(1823)
    expect(scrollTo).not.toHaveBeenCalled()
    expect(vi.getTimerCount()).toBe(0)
  })

  it('leaves no listener, observer or timer behind', async () => {
    const add = vi.spyOn(window, 'addEventListener')
    const { back } = await setup()
    await back()
    growTo(1823)
    const signals = add.mock.calls.map(
      ([, , options]) => (options as AddEventListenerOptions).signal
    )
    expect(signals).toHaveLength(5)
    expect(signals.every((signal) => signal?.aborted)).toBe(true)
    expect(observers.some((o) => o.connected)).toBe(false)
    expect(vi.getTimerCount()).toBe(0)
  })

  it('leaves a router without scrollBehavior alone', () => {
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [{ path: '/', component: stub }]
    })
    restoreScrollAsPageGrows(router)
    expect(router.options.scrollBehavior).toBeUndefined()
  })
})
