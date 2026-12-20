<script setup lang="ts">
definePageMeta({
  middleware: 'permission',
  permissions: ['topic.manage_sections']
})

useKunDisableSeo('话题分区')
</script>

<template>
  <div class="w-full space-y-6">
    <KunHeader
      name="话题分区"
      description="修改分区的名称、介绍、图标、颜色、头图和排列顺序。不再使用的分区可以归档：旧话题保留，但不能再往里发新话题。发帖花多少萌萌点、分区属于哪个大类，这里改不了，需要开发者修改。"
    />
    <AdminSectionManager />
  </div>
</template>
