<script setup lang="ts">
const { data, problem, pending, form, isDirty, isSaving, save, reset } =
  useAdminSettingsForm({
    notification_retention_days: 365
  })
</script>

<template>
  <AdminSettingSection
    title="通知保留多久"
    description="每天凌晨 3:45 自动删除过期的已读通知。没读过的通知永远不会被删"
    :problem="problem"
    :pending="pending"
    :is-ready="!!data"
    :is-saving="isSaving"
    :is-dirty="isDirty"
    @save="save"
    @reset="reset"
  >
    <KunInput
      v-model="form.notification_retention_days"
      type="number"
      label="已读通知保留天数 (0 为永久保留)"
    />
  </AdminSettingSection>
</template>
