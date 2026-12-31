// @vitest-environment nuxt
import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { defineComponent, h, nextTick, provide, ref } from 'vue'
import RecapNumber from '~/components/annual-recap/Number.vue'
import { RECAP_STAGE } from '~/utils/annualRecapPanel'
import { useRecapPage } from './useRecapPage'

const Page = defineComponent({
  setup: () => {
    useRecapPage('response')
    return () => h(RecapNumber, { value: 3540 })
  }
})

describe('useRecapPage', () => {
  it('keeps the numbers of a page while it is being turned away from', async () => {
    const current = ref('response')
    const leaving = ref<string | null>(null)
    const wrapper = mount(
      defineComponent({
        setup: () => {
          provide(RECAP_STAGE, {
            current,
            leaving,
            hasMoved: ref(true),
            isOwner: true,
            music: { isOn: ref(false), toggle: () => undefined },
            next: () => undefined
          })
          return () => h(Page)
        }
      })
    )
    const shown = () => wrapper.find('[aria-hidden]').text()
    expect(shown()).toBe('3,540')

    leaving.value = 'response'
    current.value = 'quiz'
    await nextTick()
    expect(shown()).toBe('3,540')

    // Covered: it counts up again the next time it is opened.
    leaving.value = null
    await nextTick()
    expect(shown()).toBe('0')
  })
})
