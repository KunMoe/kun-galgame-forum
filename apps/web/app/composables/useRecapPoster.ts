import type { AnnualRecap } from '#shared/utils/api/schemas'
import {
  ANNUAL_RECAP_PERSONA,
  recapPosterStats,
  recapText
} from '~/constants/annualRecap'

// Draws the share image as soon as the browser is idle, so it is there before
// its page is, and again when publishing changes the address printed on it.
export const useRecapPoster = (recap: Ref<AnnualRecap>, isOwner: boolean) => {
  const url = ref('')
  const isFailed = ref(false)
  const seed = useRecapSeed()
  let round = 0

  const release = () => {
    if (url.value) {
      URL.revokeObjectURL(url.value)
    }
  }

  const render = async () => {
    const mine = ++round
    isFailed.value = false
    const persona = ANNUAL_RECAP_PERSONA[recap.value.persona]
    try {
      const blob = await drawRecapPoster({
        year: recap.value.year,
        ownerName: recap.value.owner.name ?? '',
        title: persona.title,
        description: recapText(persona.description, seed.value),
        scene: persona.scene,
        figure: persona.figure,
        stats: recapPosterStats(recap.value, Date.now()),
        footer: recapShareLink(recap.value).replace(/^https?:\/\//, '')
      })
      if (mine === round) {
        release()
        url.value = URL.createObjectURL(blob)
      }
    } catch {
      isFailed.value = mine === round && !url.value
    }
  }

  if (isOwner) {
    onMounted(() => {
      const idle =
        window.requestIdleCallback ??
        ((run: () => void) => setTimeout(run, 1200))
      idle(() => void render())
      watch(() => recap.value.share_token, render)
    })
    onBeforeUnmount(() => {
      round++
      release()
    })
  }

  return { url, isFailed, render }
}
