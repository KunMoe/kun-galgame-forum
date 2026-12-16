<script setup lang="ts">
import { settle } from '#shared/utils/api/problem'
import { RESOURCE_DELETE_REASON_MAX } from '~/composables/galgame/resourceDelete'

const props = defineProps<{
  modelValue: boolean
  resourceId: string
  isOwner: boolean
}>()

const emits = defineEmits<{
  'update:modelValue': [value: boolean]
  deleted: []
}>()

const api = useApiClient()

const isOpen = computed({
  get: () => props.modelValue,
  set: (value) => emits('update:modelValue', value)
})

const reason = ref('')
const submitting = ref(false)

watch(isOpen, (open) => {
  if (open) {
    reason.value = ''
  }
})

const submit = async () => {
  submitting.value = true
  const trimmed = reason.value.trim()
  const result = await settle(
    api.DELETE('/galgame-resources/{resource_id}', {
      params: {
        path: { resource_id: props.resourceId },
        query: trimmed ? { reason: trimmed } : {}
      }
    })
  )
  submitting.value = false
  if (!result.ok) {
    reportProblem(result.problem)
    return
  }
  useMessage('删除资源成功', 'success')
  isOpen.value = false
  emits('deleted')
}
</script>

<template>
  <KunModal v-model="isOpen" inner-class-name="max-w-lg" title="删除资源">
    <form class="space-y-4" @submit.prevent>
      <p class="text-default-600 text-sm">
        <template v-if="isOwner">
          这将会扣除您发布 Galgame 资源获得的 3 萌萌点，此操作不可撤销。
        </template>
        <template v-else>
          这将扣除发布者发布时获得的 3 萌萌点，此操作不可撤销。
          发布者会收到一条站内信，信中不会出现您的名字。
        </template>
      </p>

      <KunTextarea
        v-if="!isOwner"
        v-model="reason"
        label="删除原因（选填）"
        placeholder="例如: 链接失效且无人修复 / 与已有资源重复 / 应版权方要求"
        description="会写进发给发布者的站内信"
        :rows="3"
        auto-grow
        :maxlength="RESOURCE_DELETE_REASON_MAX"
        show-char-count
      />

      <div class="flex justify-end gap-3">
        <KunButton variant="light" @click="isOpen = false">取消</KunButton>
        <KunButton color="danger" :loading="submitting" @click="submit">
          确认删除
        </KunButton>
      </div>
    </form>
  </KunModal>
</template>
