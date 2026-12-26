// @vitest-environment nuxt
import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent, nextTick } from 'vue'
import { useRecapMusic } from './useRecapMusic'

class FakeAudio {
  static made: FakeAudio[] = []
  isPlaying = false
  loop = false
  volume = 1
  constructor(public src: string) {
    FakeAudio.made.push(this)
  }
  play = () => {
    this.isPlaying = true
    return Promise.resolve()
  }
  pause = () => {
    this.isPlaying = false
  }
}

const start = () => {
  let music!: ReturnType<typeof useRecapMusic>
  const wrapper = mount(
    defineComponent({
      setup: () => {
        music = useRecapMusic()
        return () => null
      }
    })
  )
  return { music, wrapper }
}

const setVisibility = async (state: 'visible' | 'hidden') => {
  Object.defineProperty(document, 'visibilityState', {
    value: state,
    configurable: true
  })
  document.dispatchEvent(new Event('visibilitychange'))
  await nextTick()
}

describe('useRecapMusic', () => {
  beforeEach(() => {
    FakeAudio.made = []
    vi.stubGlobal('Audio', FakeAudio)
  })
  afterEach(() => vi.unstubAllGlobals())

  it('fetches nothing until it is turned on, then loops one player', () => {
    const { music } = start()
    expect(music.isOn.value).toBe(false)
    expect(FakeAudio.made).toHaveLength(0)

    music.toggle()
    music.toggle()
    music.toggle()
    expect(FakeAudio.made).toHaveLength(1)
    expect(FakeAudio.made[0]).toMatchObject({ isPlaying: true, loop: true })
  })

  it('rests while the page is hidden and stops when the recap is left', async () => {
    const { music, wrapper } = start()
    music.toggle()
    const [audio] = FakeAudio.made
    await setVisibility('hidden')
    expect(audio!.isPlaying).toBe(false)
    await setVisibility('visible')
    expect(audio!.isPlaying).toBe(true)

    wrapper.unmount()
    expect(audio!.isPlaying).toBe(false)
  })
})
