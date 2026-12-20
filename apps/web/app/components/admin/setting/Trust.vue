<script setup lang="ts">
const { data, problem, pending, form, isDirty, isSaving, save, reset } =
  useAdminSettingsForm({
    is_trust_check_enabled: false,
    is_trust_scan_enabled: false
  })
</script>

<template>
  <AdminSettingSection
    title="内容安全"
    description="用户发的话题、回复、评论等文字，交给 NextMoe 内容安全服务检查。分发布前和发布后两次。"
    :problem="problem"
    :pending="pending"
    :is-ready="!!data"
    :is-saving="isSaving"
    :is-dirty="isDirty"
    @save="save"
    @reset="reset"
  >
    <div class="space-y-3">
      <KunSwitch
        v-model="form.is_trust_check_enabled"
        label="发布前检查违禁词"
      />
      <p class="text-default-500 text-xs">
        含有违禁词的内容发不出去。检查服务 0.5
        秒内没回应时直接放行，不耽误用户发帖
      </p>
      <KunSwitch
        v-model="form.is_trust_scan_enabled"
        label="发布后让 AI 再检查一遍"
      />
      <p class="text-default-500 text-xs">
        在后台慢慢检查，不影响发布速度。发现问题的内容会进入「举报与内容审核」
      </p>
    </div>
  </AdminSettingSection>
</template>
