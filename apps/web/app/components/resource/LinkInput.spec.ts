// @vitest-environment nuxt
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime'
import ResourceLinkInput from './LinkInput.vue'

const { message } = vi.hoisted(() => ({ message: vi.fn() }))
mockNuxtImport('useMessage', () => message)

beforeEach(() => message.mockClear())

const paste = async (
  code: string,
  text: string,
  modelValue = 'https://pan.quark.cn/s/old'
) => {
  const wrapper = await mountSuspended(ResourceLinkInput, {
    props: { modelValue, code },
    attachTo: document.body
  })
  const { element } = wrapper.find('textarea')
  element.setSelectionRange(0, element.value.length)
  const event = new Event('paste', { bubbles: true, cancelable: true })
  Object.defineProperty(event, 'clipboardData', {
    value: { getData: () => text }
  })
  element.dispatchEvent(event)
  await nextTick()
  return wrapper
}

describe('ResourceLinkInput', () => {
  it('labels each filled URL with the site netdisk kind', async () => {
    const wrapper = await mountSuspended(ResourceLinkInput, {
      props: {
        modelValue:
          'https://pan.baidu.com/s/aaa, https://pan.quark.cn/s/bbb, https://www.alipan.com/s/ccc'
      }
    })
    const text = wrapper.text()
    expect(text).toContain('百度网盘')
    expect(text).toContain('夸克网盘')
    expect(text).toContain('阿里云盘')
    expect(text).toContain('https://pan.baidu.com/s/aaa')
  })

  it('updates the kind when the link field changes', async () => {
    const wrapper = await mountSuspended(ResourceLinkInput, {
      props: { modelValue: 'https://www.123pan.com/s/xxx' }
    })
    expect(wrapper.text()).toContain('123盘')
    await wrapper.setProps({
      modelValue: 'https://cloud.189.cn/t/yyy'
    })
    expect(wrapper.text()).toContain('天翼云盘')
    expect(wrapper.text()).not.toContain('123盘')
  })

  it('replaces the code along with the link it belonged to', async () => {
    const wrapper = await paste(
      'old1',
      '链接：https://pan.quark.cn/s/new\n提取码：Ab12'
    )
    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([
      'https://pan.quark.cn/s/new'
    ])
    expect(wrapper.emitted('update:code')?.at(-1)).toEqual(['Ab12'])
    expect(message.mock.calls).toEqual([
      ['已自动识别：链接、提取码（夸克网盘）', 'success']
    ])
  })

  it('warns when a paste keeps a typed code that differs', async () => {
    const wrapper = await paste(
      'old1',
      '链接：https://pan.quark.cn/s/new\n提取码：Ab12',
      ''
    )
    expect(wrapper.emitted('update:code')).toBeUndefined()
    expect(message.mock.calls).toEqual([
      ['已自动识别：链接（夸克网盘）', 'success'],
      ['提取码仍是 old1，粘贴的文本里是 Ab12，请确认', 'warn', 6000]
    ])
  })

  it('does not warn when a paste fills the code in', async () => {
    await paste('', '链接：https://pan.quark.cn/s/new\n提取码：Ab12')
    expect(message.mock.calls.map(([, type]) => type)).toEqual(['success'])
  })
})
