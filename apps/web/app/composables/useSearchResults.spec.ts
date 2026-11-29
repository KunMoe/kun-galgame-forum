// @vitest-environment nuxt
import { expect, it, vi } from 'vitest'
import { mockNuxtImport } from '@nuxt/test-utils/runtime'
import { ref } from 'vue'
import { useSearchResults } from './useSearchResults'

mockNuxtImport('useKunApi', () => () => ({
  data: ref(undefined),
  status: ref('pending'),
  problem: ref(null)
}))

it('is not searching while there is nothing to search for', () => {
  const q = ref('')
  const { searching } = useSearchResults('test', q, vi.fn())
  expect(searching.value).toBe(false)
  q.value = 'soft'
  expect(searching.value).toBe(true)
})
