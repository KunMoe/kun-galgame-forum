<script setup lang="ts">
import type { ChatAdminLog } from '#shared/types/chat'
import { KUN_CHAT_ADMIN_ACTION_LABEL } from '~/constants/chatGroup'

const props = defineProps<{ id: string }>()

const act = useChatGroupActions()
const person = useChatPerson()

const items = ref<ChatAdminLog['items'] | null>(null)
const cursor = ref<string | undefined>()
const loading = ref(false)

const load = async () => {
  loading.value = true
  const r = await act.adminLog(props.id, cursor.value)
  loading.value = false
  items.value = [...(items.value ?? []), ...(r?.items ?? [])]
  cursor.value = r?.next_cursor
}
onMounted(load)
</script>

<template>
  <KunLoading v-if="!items" />
  <KunNull v-else-if="!items.length" description="还没有管理操作" />
  <div v-else class="flex flex-col gap-1">
    <p v-for="i in items" :key="i.id" class="flex gap-2 py-1.5 text-sm">
      <span class="min-w-0 flex-1 break-words">
        <b>{{ person(i.actor_id).name }}</b>
        {{ KUN_CHAT_ADMIN_ACTION_LABEL[i.action] ?? i.action }}
        <b v-if="i.target_user_id">{{ person(i.target_user_id).name }}</b>
        <span v-if="i.data.staff" class="text-default-500 text-xs">
          （网站管理员）
        </span>
        <span
          v-for="(line, n) in chatAdminActionDetails(i)"
          :key="n"
          class="text-default-600 block"
        >
          {{ line }}
        </span>
      </span>
      <span class="text-default-500 shrink-0 text-xs">
        {{ formatTimeDifference(i.created_at) }}
      </span>
    </p>
    <KunButton
      v-if="cursor"
      variant="light"
      size="sm"
      :loading="loading"
      @click="load"
    >
      加载更多
    </KunButton>
  </div>
</template>
