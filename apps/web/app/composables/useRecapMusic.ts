import { useDocumentVisibility } from '@vueuse/core'

// Off until the reader asks for it on every visit; the file is only fetched
// then.
export const useRecapMusic = () => {
  const isOn = ref(false)
  const visibility = useDocumentVisibility()
  let audio: HTMLAudioElement | null = null

  const play = async () => {
    if (!audio) {
      audio = new Audio('/annual-recap/bgm.mp3')
      audio.loop = true
      audio.volume = 0.6
    }
    try {
      await audio.play()
    } catch (error) {
      // pause() before the first sound rejects play() too; nothing is wrong.
      if ((error as Error).name !== 'AbortError') {
        isOn.value = false
        useMessage('BGM 放不出来，过一会儿再试', 'error')
      }
    }
  }

  const toggle = () => {
    isOn.value = !isOn.value
    if (isOn.value) {
      void play()
    } else {
      audio?.pause()
    }
  }

  // A phone in a pocket keeps playing otherwise.
  watch(visibility, (state) => {
    if (!isOn.value) {
      return
    }
    if (state === 'hidden') {
      audio?.pause()
    } else {
      void play()
    }
  })

  onBeforeUnmount(() => {
    audio?.pause()
    audio = null
  })

  return { isOn, toggle }
}
