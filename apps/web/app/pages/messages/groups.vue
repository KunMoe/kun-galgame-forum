<script setup lang="ts">
import { watchDebounced } from '@vueuse/core'
import type { ChatGroupPreview } from '#shared/types/chat'

definePageMeta({ middleware: 'auth' })

if (!useRuntimeConfig().public.chatEnabled) {
  throw createError({ statusCode: 404, statusMessage: 'Page Not Found' })
}
useKunDisableSeo('公开群')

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
onMounted(() => void load())
</script>

<template>
  <div class="mx-auto flex w-full max-w-3xl flex-col gap-4">
    <div class="flex items-center gap-2">
      <KunButton
        :is-icon-only="true"
        variant="light"
        href="/messages"
        aria-label="返回私信"
      >
        <KunIcon name="lucide:arrow-left" class="size-5" />
      </KunButton>
      <h1 class="text-xl font-semibold">公开群</h1>
    </div>
    <KunInput
      v-model="keyword"
      placeholder="搜索群名或简介"
      aria-label="搜索公开群"
    />
    <KunSwitch
      v-if="staff"
      v-model="all"
      color="primary"
      label="显示全部群，包括私密群和已停用的群"
    />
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
</template>
