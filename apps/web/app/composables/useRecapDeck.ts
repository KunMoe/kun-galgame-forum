import { useEventListener } from '@vueuse/core'

const TURN_MS = 760
// A trackpad keeps sending wheel events for about a second after the fingers
// leave it. Only a pause, or a push clearly stronger than the last event,
// counts as a new gesture; without this one flick turned three pages.
const GESTURE_GAP_MS = 140
const WHEEL_THRESHOLD = 24
const SWIPE_THRESHOLD = 52

const scrollerAt = (target: EventTarget | null, root: HTMLElement) => {
  let node = target instanceof Element ? target : null
  while (node && node !== root) {
    if (node.scrollHeight > node.clientHeight + 1) {
      const { overflowY } = getComputedStyle(node)
      if (overflowY === 'auto' || overflowY === 'scroll') {
        return node
      }
    }
    node = node.parentElement
  }
  return null
}

const canScroll = (node: Element | null, direction: number) =>
  !!node &&
  (direction > 0
    ? node.scrollTop + node.clientHeight < node.scrollHeight - 1
    : node.scrollTop > 0)

// Pages that turn one at a time and never rest between two. One gesture is one
// page; content taller than its page scrolls inside it first.
export const useRecapDeck = (options: {
  root: Ref<HTMLElement | null>
  count: MaybeRefOrGetter<number>
  start: number
}) => {
  const index = ref(options.start)
  const previous = ref<number | null>(null)
  const direction = ref<1 | -1>(1)
  const drag = ref(0)
  const isTurning = computed(() => previous.value !== null)
  let timer: ReturnType<typeof setTimeout> | undefined

  const go = (to: number) => {
    const count = toValue(options.count)
    if (isTurning.value || to === index.value || to < 0 || to >= count) {
      return false
    }
    direction.value = to > index.value ? 1 : -1
    previous.value = index.value
    index.value = to
    timer = setTimeout(() => {
      previous.value = null
    }, TURN_MS)
    return true
  }
  const next = () => go(index.value + 1)
  const back = () => go(index.value - 1)
  const turn = (by: number) => (by > 0 ? next() : back())

  let lastWheelAt = 0
  let lastDelta = 0
  let gathered = 0
  let isSpent = false
  const onWheel = (event: WheelEvent) => {
    const root = options.root.value
    if (!root || event.ctrlKey) {
      return
    }
    const delta =
      event.deltaMode === 1 ? event.deltaY * 32 : event.deltaY || event.deltaX
    const size = Math.abs(delta)
    const isFresh =
      event.timeStamp - lastWheelAt > GESTURE_GAP_MS ||
      size > Math.abs(lastDelta) * 1.8 + 12 ||
      // A mouse wheel still being turned: its notches do not fade.
      (size >= 50 && size >= Math.abs(lastDelta) && !isTurning.value)
    lastWheelAt = event.timeStamp
    lastDelta = delta
    if (isFresh) {
      gathered = 0
      isSpent = isTurning.value
    }
    if (canScroll(scrollerAt(event.target, root), Math.sign(delta))) {
      isSpent = true
      return
    }
    event.preventDefault()
    if (isSpent || isTurning.value) {
      return
    }
    gathered += delta
    if (Math.abs(gathered) >= WHEEL_THRESHOLD) {
      isSpent = true
      turn(gathered)
    }
  }

  let startY = 0
  let startAt = 0
  let touchScroller: Element | null = null
  let isSwiping: boolean | null = null
  const onTouchStart = (event: TouchEvent) => {
    isSwiping = event.touches.length > 1 ? false : null
    startY = event.touches[0]?.clientY ?? 0
    startAt = event.timeStamp
    touchScroller = options.root.value
      ? scrollerAt(event.target, options.root.value)
      : null
  }
  const onTouchMove = (event: TouchEvent) => {
    const moved = (event.touches[0]?.clientY ?? startY) - startY
    if (isSwiping === null && Math.abs(moved) > 4) {
      isSwiping = !canScroll(touchScroller, -Math.sign(moved))
    }
    if (!isSwiping) {
      return
    }
    event.preventDefault()
    const to = index.value - Math.sign(moved)
    const isEdge = to < 0 || to >= toValue(options.count)
    drag.value = isTurning.value ? 0 : moved * (isEdge ? 0.12 : 0.35)
  }
  const onTouchEnd = (event: TouchEvent) => {
    const moved = (event.changedTouches[0]?.clientY ?? startY) - startY
    const speed = Math.abs(moved) / Math.max(1, event.timeStamp - startAt)
    drag.value = 0
    if (
      isSwiping &&
      (Math.abs(moved) > SWIPE_THRESHOLD ||
        (speed > 0.45 && Math.abs(moved) > 18))
    ) {
      turn(-moved)
    }
    isSwiping = null
  }

  const onKey = (event: KeyboardEvent) => {
    const target = event.target as HTMLElement | null
    if (
      event.defaultPrevented ||
      event.altKey ||
      event.ctrlKey ||
      event.metaKey ||
      target?.closest('input, textarea, select, [role="dialog"]')
    ) {
      return
    }
    const isButton = !!target?.closest('button, a, [role="switch"]')
    const actions: Record<string, () => unknown> = {
      ArrowDown: next,
      ArrowRight: next,
      PageDown: next,
      ArrowUp: back,
      ArrowLeft: back,
      PageUp: back,
      Home: () => go(0),
      End: () => go(toValue(options.count) - 1),
      ...(isButton ? {} : { ' ': event.shiftKey ? back : next })
    }
    const action = actions[event.key]
    if (action) {
      event.preventDefault()
      action()
    }
  }

  useEventListener(options.root, 'wheel', onWheel, { passive: false })
  useEventListener(options.root, 'touchstart', onTouchStart, { passive: true })
  useEventListener(options.root, 'touchmove', onTouchMove, { passive: false })
  useEventListener(options.root, 'touchend', onTouchEnd, { passive: true })
  useEventListener(options.root, 'touchcancel', () => {
    drag.value = 0
    isSwiping = null
  })
  useEventListener('keydown', onKey)
  onBeforeUnmount(() => clearTimeout(timer))

  return { index, previous, direction, drag, isTurning, go, next, back }
}
