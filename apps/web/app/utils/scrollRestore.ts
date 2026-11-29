import type { Router } from 'vue-router'
import { isHistoryPop } from './historyPop'

const GIVE_UP_MS = 10_000
const READER_INPUT = [
  'wheel',
  'touchstart',
  'pointerdown',
  'click',
  'keydown'
] as const

const MODIFIER_KEYS = ['Shift', 'Control', 'Alt', 'Meta']

const isSidewaysWheel = (event: Event) =>
  event instanceof WheelEvent &&
  Math.abs(event.deltaX) >= Math.abs(event.deltaY)

const isModifierKey = (event: Event) =>
  event instanceof KeyboardEvent && MODIFIER_KEYS.includes(event.key)

const startAttempt = () => {
  const attempt = new AbortController()
  const { signal } = attempt
  const timer = setTimeout(() => attempt.abort(), GIVE_UP_MS)
  signal.addEventListener('abort', () => clearTimeout(timer))
  for (const type of READER_INPUT) {
    window.addEventListener(
      type,
      (event) => {
        if (!isSidewaysWheel(event) && !isModifierKey(event)) {
          attempt.abort()
        }
      },
      { capture: true, passive: true, signal }
    )
  }
  return attempt
}

// Scrolling before the page is tall enough lands on its last row, where an
// infinite list sees its sentinel and loads page after page.
const scrollOnceTallEnough = (
  { left = 0, top = 0 }: ScrollToOptions,
  attempt: AbortController
) => {
  const observer = new ResizeObserver(() => {
    const { scrollHeight, clientHeight } = document.documentElement
    if (scrollHeight - clientHeight >= top - 1) {
      window.scrollTo({ left, top })
      attempt.abort()
    }
  })
  attempt.signal.addEventListener('abort', () => observer.disconnect())
  observer.observe(document.documentElement)
}

// Route data is fetched lazily, so on back/forward the router restored the
// position while the page was still one screen of skeletons: opening a game from
// a list and going back landed at the top of the list.
export const restoreScrollAsPageGrows = (router: Router) => {
  const { scrollBehavior } = router.options
  if (!scrollBehavior) {
    return
  }
  let attempt: AbortController | undefined
  router.beforeEach((to, from) => {
    if (to.path !== from.path || isHistoryPop()) {
      attempt?.abort()
    }
  })
  router.options.scrollBehavior = async (to, from, saved) => {
    if (!saved) {
      return scrollBehavior(to, from, saved)
    }
    const current = startAttempt()
    attempt = current
    const position = await scrollBehavior(to, from, saved)
    if (position !== saved) {
      current.abort()
    } else if (!current.signal.aborted) {
      scrollOnceTallEnough(saved, current)
    }
    return position
  }
}
