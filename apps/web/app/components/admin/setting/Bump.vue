<script setup lang="ts">
const { data, problem, pending, form, isSaving, save } = useAdminSettingsForm({
  topic_bump_window_months: 3,
  quiz_bump_window_days: 3
})
</script>

<template>
  <AdminSettingSection
    title="顶帖时限"
    description="发布超过时限的话题与题目, 再被回复、评论、点赞、编辑或作答也不会回到列表顶部"
    :problem="problem"
    :pending="pending"
    :is-ready="!!data"
    :is-saving="isSaving"
    @save="save"
  >
    <KunInput
      v-model="form.topic_bump_window_months"
      type="number"
      label="话题顶帖时限 (月, 1-1200)"
    />
    <KunInput
      v-model="form.quiz_bump_window_days"
      type="number"
      label="题目顶帖时限 (天, 1-36500)"
    />
  </AdminSettingSection>
</template>
