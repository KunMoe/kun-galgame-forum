import { useLocalStorage } from '@vueuse/core'

const KEPT = 14

export const useChatRecentReactions = () => {
  const keys = useLocalStorage<string[]>('kun-chat-recent-reactions', [])
  const use = (key: string | null) => {
    if (key) {
      keys.value = [key, ...keys.value.filter((k) => k !== key)].slice(0, KEPT)
    }
  }
  return { keys, use }
}
