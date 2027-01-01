<script setup lang="ts">
import { watchDebounced } from '@vueuse/core'
import type { ChatGroupPreview } from '#shared/types/chat'

const open = defineModel<boolean>({ default: false })

const act = useChatGroupActions()
const keyword = ref('')
const items = ref<ChatGroupPreview[] | null>(null)
const cursor = ref<string | undefined>()
const loading = ref(false)
const all = ref(false)
const { roles } = storeToRefs(usePersistUserStore())
const staff = computed(() =>
  roles.value.some((r) => r === 'admin' || r === 'ren')
)

const load = async (more = false) => {
  const q = keyword.value.trim()
  const everyone = all.value
  loading.value = true
  const r = await act.directory({
    ...(q ? { q } : {}),
    ...(all.value ? { all: 'true' } : {}),
    ...(more && cursor.value ? { cursor: cursor.value } : {})
  })
  loading.value = false
  if (q !== keyword.value.trim() || everyone !== all.value) {
    return
  }
  items.value = [...(more ? (items.value ?? []) : []), ...(r?.items ?? [])]
  cursor.value = r?.next_cursor
}
watchDebounced(keyword, () => void load(), { debounce: 300, maxWait: 1000 })
watch(all, () => void load())
watch(open, (v) => {
  if (v) {
    keyword.value = ''
    void load()
  }
})
// Joining or opening a group goes to it.
const route = useRoute()
watch(
  () => route.fullPath,
  () => (open.value = false)
)
</script>

<template>
  <KunModal v-model="open" title="发现群组" inner-class-name="w-full max-w-lg">
    <div class="flex h-[65dvh] max-h-[620px] flex-col gap-3">
      <KunInput
        v-model="keyword"
        placeholder="搜索群名、简介或群链接"
        aria-label="搜索公开群"
      />
      <KunSwitch
        v-if="staff"
        v-model="all"
        color="primary"
        label="显示全部群，包括私密群和已停用的群"
      />
      <div class="flex min-h-0 flex-1 flex-col gap-2 overflow-y-auto">
        <KunLoading v-if="!items" />
        <KunNull
          v-else-if="!items.length"
          :description="keyword.trim() ? '没有找到这样的群' : '还没有公开群'"
        />
        <template v-else>
          <ChatGroupPreviewCard
            v-for="g in items"
            :key="g.conversation_id"
            :group="g"
            :staff="staff"
          />
          <KunButton
            v-if="cursor"
            variant="light"
            :loading="loading"
            @click="load(true)"
          >
            加载更多
          </KunButton>
        </template>
      </div>
    </div>
  </KunModal>
</template>
