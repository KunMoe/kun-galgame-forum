<script setup lang="ts">
definePageMeta({
  middleware: 'permission',
  permissions: ['topic.edit_any']
})

useKunDisableSeo('分区调整申请')

const tabs = [
  { value: 'pending', textValue: '待处理' },
  { value: 'approved', textValue: '已同意' },
  { value: 'rejected', textValue: '已拒绝' }
]
const activeTab = useTabQuery('pending')
const state = computed(
  () => activeTab.value as 'pending' | 'approved' | 'rejected'
)
</script>

<template>
  <div class="w-full space-y-6">
    <KunHeader
      name="分区调整申请"
      description="作者觉得自己的话题发错了分区，或者 AI 复查时认为放错了，都会在这里申请移动。同意后话题会移到新分区，两个分区发帖花费的萌萌点不同时，会自动补扣或退还差价。无论同意还是拒绝，作者都会收到通知。"
    />
    <KunTab
      v-model="activeTab"
      :items="tabs"
      variant="underlined"
      color="primary"
      size="sm"
    />
    <AdminSectionRequestList :state="state" />
  </div>
</template>
