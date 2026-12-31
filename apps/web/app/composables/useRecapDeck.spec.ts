// @vitest-environment nuxt
import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent, h, nextTick, ref } from 'vue'
import { useRecapDeck } from './useRecapDeck'

type Deck = ReturnType<typeof useRecapDeck>

const mountDeck = async (count = 5, start = 0) => {
  let deck!: Deck
  const wrapper = mount(
    defineComponent({
      setup: () => {
        const root = ref<HTMLElement | null>(null)
        deck = useRecapDeck({ root, count, start })
        return () =>
          h('main', { ref: root }, [h('div', { class: 'inner' }), h('input')])
      }
    }),
    { attachTo: document.body }
  )
  // The listeners go on in a post-flush watcher.
  await nextTick()
  return { deck, wrapper, root: wrapper.element as HTMLElement }
}

let clock = 1000
const wheel = (target: Element, deltaY: number, after = 16) => {
  clock += after
  const event = new WheelEvent('wheel', {
    deltaY,
    bubbles: true,
    cancelable: true
  })
  Object.defineProperty(event, 'timeStamp', { value: clock })
  target.dispatchEvent(event)
  return event
}
const settleTurn = () => vi.advanceTimersByTime(800)

describe('useRecapDeck', () => {
  beforeEach(() => vi.useFakeTimers())
  afterEach(() => {
    vi.useRealTimers()
    document.body.innerHTML = ''
  })

  it('turns one page for one notch and stops at both ends', async () => {
    const { deck, root } = await mountDeck(2)
    wheel(root, -100, 500)
    expect(deck.index.value).toBe(0)
    wheel(root, 100, 500)
    expect(deck.index.value).toBe(1)
    settleTurn()
    wheel(root, 100, 500)
    expect(deck.index.value).toBe(1)
  })

  it('turns one page for a trackpad flick, however long it coasts', async () => {
    const { deck, root } = await mountDeck()
    for (const delta of [6, 24, 60, 80, 66, 52, 40, 31]) {
      wheel(root, delta)
    }
    expect(deck.index.value).toBe(1)
    settleTurn()
    for (const delta of [24, 19, 15, 12, 9, 7, 5, 4, 3, 2, 1, 1, 1]) {
      wheel(root, delta)
    }
    expect(deck.index.value).toBe(1)
    settleTurn()
    wheel(root, 30, 400)
    expect(deck.index.value).toBe(2)
  })

  it('keeps turning for a mouse wheel that is still being turned', async () => {
    const { deck, root } = await mountDeck()
    wheel(root, 100, 500)
    wheel(root, 100, 60)
    wheel(root, 100, 60)
    expect(deck.index.value).toBe(1)
    settleTurn()
    wheel(root, 100, 60)
    expect(deck.index.value).toBe(2)
  })

  it('scrolls a long page inside before it turns', async () => {
    const { deck, root } = await mountDeck()
    const inner = root.querySelector('.inner') as HTMLElement
    inner.style.overflowY = 'auto'
    Object.defineProperty(inner, 'scrollHeight', { value: 900 })
    Object.defineProperty(inner, 'clientHeight', { value: 400 })
    expect(wheel(inner, 100, 500).defaultPrevented).toBe(false)
    expect(deck.index.value).toBe(0)
    inner.scrollTop = 500
    wheel(inner, 40, 30)
    expect(deck.index.value).toBe(0)
    expect(wheel(inner, 100, 500).defaultPrevented).toBe(true)
    expect(deck.index.value).toBe(1)
  })

  it('takes the keys, but not while something is being typed', async () => {
    const { deck, root } = await mountDeck(5, 2)
    const press = (target: Element, key: string) => {
      target.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true }))
      settleTurn()
    }
    press(root, 'ArrowDown')
    expect(deck.index.value).toBe(3)
    press(root.querySelector('input')!, 'ArrowDown')
    expect(deck.index.value).toBe(3)
    press(root, 'Home')
    expect(deck.index.value).toBe(0)
    press(root, 'End')
    expect(deck.index.value).toBe(4)
  })
})
