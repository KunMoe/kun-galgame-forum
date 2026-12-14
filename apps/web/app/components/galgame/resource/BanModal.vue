<script setup lang="ts">
import { settle } from '#shared/utils/api/problem'
import { RESOURCE_PUBLISH_BAN_REASON_MAX } from '~/composables/galgame/resourcePublishBan'

const props = defineProps<{
  modelValue: boolean
  workId: string
  workName: string
  reason: string | null
  banned: boolean
}>()

const emits = defineEmits<{
  'update:modelValue': [value: boolean]
  saved: [reason: string | null]
}>()

const api = useApiClient()

const isOpen = computed({
  get: () => props.modelValue,
  set: (value) => emits('update:modelValue', value)
})

const draft = ref('')
const submitting = ref(false)

watch(isOpen, (open) => {
  if (open) {
    draft.value = props.reason ?? ''
  }
})

const submit = async () => {
  submitting.value = true
  const result = await settle(
    api.PUT('/works/{work_id}/resource-publish-ban', {
      params: { path: { work_id: props.workId } },
      body: { reason: draft.value }
    })
  )
  submitting.value = false
  if (!result.ok) {
    reportProblem(result.problem)
    return
  }
  emits('saved', result.data.resource_publish_ban_reason)
  useMessage(props.banned ? '已更新下架原因' : '已禁止发布资源', 'success')
  isOpen.value = false
}
</script>

<template>
  <KunModal
    v-model="isOpen"
    inner-class-name="max-w-lg"
    :title="banned ? '修改下架原因' : '禁止在本游戏下发布资源'"
    :description="workName"
  >
    <form class="space-y-4" @submit.prevent>
      <p v-if="!banned" class="text-default-600 text-sm">
        禁止后, 任何人都不能在本游戏下发布或编辑下载资源, 已有资源仍可删除。
      </p>

      <KunTextarea
        v-model="draft"
        label="下架原因"
        placeholder="例如: 应版权方要求, 本作品不再提供下载资源。留空则显示通用说明"
        description="会显示在本游戏的资源页面上, 所有人可见"
        :rows="4"
        auto-grow
        :maxlength="RESOURCE_PUBLISH_BAN_REASON_MAX"
        show-char-count
      />

      <div class="flex justify-end gap-3">
        <KunButton variant="light" @click="isOpen = false">取消</KunButton>
        <KunButton color="danger" :loading="submitting" @click="submit">
          {{ banned ? '保存' : '确认禁止' }}
        </KunButton>
      </div>
    </form>
  </KunModal>
</template>
