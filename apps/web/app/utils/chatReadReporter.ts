export const createChatReadReporter = (
  send: (id: string, seq: number, leaving: boolean) => void,
  every: (id: string) => number
) => {
  const waiting = new Map<string, number>()
  const sentAt = new Map<string, number>()
  const timers = new Map<string, ReturnType<typeof setTimeout>>()

  const flush = (id: string, leaving = false) => {
    const timer = timers.get(id)
    if (timer) {
      clearTimeout(timer)
      timers.delete(id)
    }
    const seq = waiting.get(id)
    if (seq === undefined) {
      return
    }
    waiting.delete(id)
    sentAt.set(id, Date.now())
    send(id, seq, leaving)
  }

  const report = (id: string, seq: number) => {
    waiting.set(id, Math.max(seq, waiting.get(id) ?? 0))
    const wait = (sentAt.get(id) ?? 0) + every(id) - Date.now()
    if (wait <= 0) {
      flush(id)
    } else if (!timers.has(id)) {
      timers.set(
        id,
        setTimeout(() => flush(id), wait)
      )
    }
  }

  const flushAll = (leaving: boolean) => {
    for (const id of [...waiting.keys()]) {
      flush(id, leaving)
    }
  }

  return { report, flush, flushAll }
}
