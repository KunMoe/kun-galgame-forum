<script setup lang="ts">
definePageMeta({ middleware: 'admin' })

useKunDisableSeo('网站设置')

const tabs = [
  { value: 'runtime', textValue: '功能开关与参数' },
  { value: 'env', textValue: '环境变量与密钥' },
  { value: 'changes', textValue: '变量修改记录' }
]
const activeTab = ref('runtime')
</script>

<template>
  <div class="w-full space-y-6">
    <KunHeader
      name="网站设置"
      description="「功能开关与参数」保存后 30 秒内全站生效，不用重启。「环境变量与密钥」是给开发者的服务器配置，改完要重启服务才生效。"
    />

    <KunTab
      v-model="activeTab"
      :items="tabs"
      variant="underlined"
      color="primary"
      size="sm"
    />

    <template v-if="activeTab === 'runtime'">
      <AdminSettingTopicAI />
      <AdminSettingAppRelease />
      <AdminSettingTrust />
      <AdminSettingNotification />
      <AdminSettingBump />
      <AdminSettingDlsite />
    </template>
    <AdminSettingEnvVariables v-else-if="activeTab === 'env'" />
    <AdminSettingEnvChangeLog v-else />
  </div>
</template>
