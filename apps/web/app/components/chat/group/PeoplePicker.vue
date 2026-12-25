<script setup lang="ts">
import { watchDebounced } from '@vueuse/core'
import { settle } from '#shared/utils/api/problem'
import { toKunUser } from '~/utils/userRef'

const props = defineProps<{ limit: number; label: string }>()
const selected = defineModel<KunUser[]>({ required: true })

const api = useApiClient()
const { id: me } = usePersistUserStore()

const keyword = ref('')
const results = ref<KunUser[]>([])
const searching = ref(false)

watchDebounced(
  keyword,
  async (value) => {
    const q = value.trim()
    if (!q) {
      results.value = []
      return
    }
    searching.value = true
    const r = await settle(
      api.GET('/users', { params: { query: { q, limit: 8 } } })
    )
    searching.value = false
    if (!r.ok) {
      reportProblem(r.problem)
      return
    }
    results.value = r.data.items.map(toKunUser).filter((u) => u.id !== me)
  },
  { debounce: 300, maxWait: 1000 }
)

const add = (user: KunUser) => {
  keyword.value = ''
  results.value = []
  if (selected.value.some((u) => u.id === user.id)) {
    return
  }
  if (selected.value.length >= props.limit) {
    useMessage(`一次最多选择 ${props.limit} 人`, 'warn')
    return
  }
  selected.value = [...selected.value, user]
}

const remove = (id: number) =>
  (selected.value = selected.value.filter((u) => u.id !== id))
</script>

<template>
  <div class="space-y-2">
    <div v-if="selected.length" class="flex flex-wrap gap-2">
      <KunChip
        v-for="user in selected"
        :key="user.id"
        color="primary"
        variant="flat"
        size="sm"
        :closable="true"
        @close="remove(user.id)"
      >
        <template #start>
          <KunAvatar :user="user" size="xs" :is-navigation="false" />
        </template>
        {{ user.name }}
      </KunChip>
    </div>

    <KunInput v-model="keyword" :label="label" placeholder="搜索用户名" />

    <p v-if="searching" class="text-default-500 text-sm">搜索中...</p>
    <div
      v-else-if="results.length"
      class="border-default-200 max-h-48 overflow-y-auto rounded-lg border"
    >
      <button
        v-for="user in results"
        :key="user.id"
        type="button"
        class="hover:bg-default-100 flex w-full items-center gap-2 px-3 py-2 text-left text-sm transition-colors"
        @click="add(user)"
      >
        <KunAvatar :user="user" size="xs" :is-navigation="false" />
        {{ user.name }}
      </button>
    </div>
  </div>
</template>
