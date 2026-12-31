<script setup lang="ts">
import type { ChatBanList } from '#shared/types/chat'

const props = defineProps<{ id: string }>()

const act = useChatGroupActions()
const person = useChatPerson()

const items = ref<ChatBanList['items'] | null>(null)

onMounted(async () => {
  const r = await act.bans(props.id)
  items.value = r?.items ?? []
})

const lift = async (userId: string) => {
  if (await act.unban(props.id, userId)) {
    items.value = items.value?.filter((i) => i.user_id !== userId) ?? null
  }
}
</script>

<template>
  <KunLoading v-if="!items" />
  <KunNull v-else-if="!items.length" description="没有被封禁的人" />
  <ul v-else class="flex flex-col">
    <li
      v-for="i in items"
      :key="i.user_id"
      class="flex items-center gap-3 py-2"
    >
      <KunAvatar :user="person(i.user_id)" size="md" />
      <div class="min-w-0 flex-1">
        <p class="truncate text-sm font-medium">{{ person(i.user_id).name }}</p>
        <p class="text-default-500 text-xs break-words">
          由 {{ person(i.banned_by_id).name }} 封禁 ·
          {{
            i.expires_at
              ? `至 ${formatDate(i.expires_at, { isPrecise: true })}`
              : '永久'
          }}
          <template v-if="i.reason"> · {{ i.reason }}</template>
        </p>
      </div>
      <KunButton size="sm" variant="flat" @click="lift(i.user_id)">
        解除
      </KunButton>
    </li>
  </ul>
</template>
