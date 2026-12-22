// @vitest-environment nuxt
import { beforeEach, describe, expect, it } from 'vitest'
import { mountSuspended } from '@nuxt/test-utils/runtime'
import { KunLightbox } from '@kungal/ui-vue'
import type { WorkScreenshot } from '#shared/utils/api/schemas'
import EntityWorkShots from './EntityWorkShots.vue'

const shot = (
  hash: string,
  site: string,
  sort_order: number,
  sexual: 'safe' | 'explicit' = 'safe'
): WorkScreenshot => ({
  object: 'work_screenshot',
  image: {
    hash,
    url: `https://cdn.test/${hash}.webp`,
    width: 1280,
    height: 720,
    thumbhash: null,
    sexual
  },
  caption: hash,
  site,
  sort_order
})

const many = [
  ...Array.from({ length: 10 }, (_, i) => shot(`v${i}`, 'vndb', i)),
  ...Array.from({ length: 3 }, (_, i) => shot(`g${i}`, 'getchu', 10 + i))
]

const mount = (screenshots: WorkScreenshot[]) =>
  mountSuspended(EntityWorkShots, { props: { screenshots } })

type Mounted = Awaited<ReturnType<typeof mount>>

const tiles = (w: Mounted) => w.findAll('section > div > button')
const lightbox = (w: Mounted) => w.findComponent(KunLightbox)

const setStance = (stance: 'hide' | 'blur' | 'show') => {
  const user = usePersistUserStore()
  user.id = stance === 'hide' ? 0 : 1
  user.setContentStance(stance !== 'hide', stance)
}

describe('EntityWorkShots', () => {
  beforeEach(() => {
    setStance('hide')
    usePersistSettingsStore().showKUNGalgameContentLimit = 'sfw'
  })

  it('previews six from VNDB and the stores and unfolds the rest in place', async () => {
    const wrapper = await mount(many)
    expect(tiles(wrapper).map((t) => t.find('img').attributes('alt'))).toEqual([
      'v0',
      'g0',
      'v1',
      'g1',
      'v2',
      'g2'
    ])
    expect(wrapper.text()).toContain('共 13 张')
    expect(wrapper.text()).toContain('+7')

    await tiles(wrapper)[5]!.trigger('click')
    expect(tiles(wrapper)).toHaveLength(13)
    expect(wrapper.text()).not.toContain('显示全部')
    expect(lightbox(wrapper).props('isOpen')).toBe(false)
  })

  it('pages through every screenshot from a folded preview', async () => {
    const wrapper = await mount(many)
    await tiles(wrapper)[1]!.trigger('click')
    expect(lightbox(wrapper).props('isOpen')).toBe(true)
    expect(lightbox(wrapper).props('initialIndex')).toBe(1)
    expect(lightbox(wrapper).props('images')).toHaveLength(13)
  })

  it('leaves adult screenshots out for a reader who hides them', async () => {
    const wrapper = await mount([
      shot('ok', 'vndb', 0),
      shot('adult', 'vndb', 1, 'explicit')
    ])
    expect(wrapper.html()).not.toContain('adult')
    expect(lightbox(wrapper).props('images')).toHaveLength(1)
  })

  it('veils adult screenshots in the lightbox until the reader asks', async () => {
    setStance('blur')
    const wrapper = await mount([
      shot('ok', 'vndb', 0),
      shot('adult', 'vndb', 1, 'explicit')
    ])
    const veiled = () =>
      lightbox(wrapper)
        .props('images')
        .map((i: { veiled?: boolean }) => !!i.veiled)
    expect(veiled()).toEqual([false, true])

    await wrapper.find('[aria-label^="成人向截图已模糊"]').trigger('click')
    expect(veiled()).toEqual([false, false])
  })
})
