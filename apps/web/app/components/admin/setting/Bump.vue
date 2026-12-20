<script setup lang="ts">
const { data, problem, pending, form, isDirty, isSaving, save, reset } =
  useAdminSettingsForm({
    topic_bump_window_months: 3,
    quiz_bump_window_days: 3
  })
</script>

<template>
  <AdminSettingSection
    title="老帖还能不能被顶上来"
    description="话题或题目发布超过这个时间后，再有人回复、评论、点赞、编辑或作答，它也不会回到列表最上面"
    :problem="problem"
    :pending="pending"
    :is-ready="!!data"
    :is-saving="isSaving"
    :is-dirty="isDirty"
    @save="save"
    @reset="reset"
  >
    <KunInput
      v-model="form.topic_bump_window_months"
      type="number"
      label="话题顶帖时限 (月, 0 为不限时)"
    />
    <KunInput
      v-model="form.quiz_bump_window_days"
      type="number"
      label="题目顶帖时限 (天)"
    />
  </AdminSettingSection>
</template>
