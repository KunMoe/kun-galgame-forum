<script setup lang="ts">
import type { WorkTag } from '#shared/utils/api/schemas'
import { workAiUse } from '#shared/utils/workAiUse'

const props = defineProps<{ tags: WorkTag[] }>()

const use = computed(() => workAiUse(props.tags))
</script>

<template>
  <KunTooltip
    v-if="use"
    text="来自 DLsite 的官方申报，或 VNDB 与编辑添加的标签。点击可查看或屏蔽同类作品"
  >
    <KunLink underline="none" :to="`/galgame/tag/${use.tagId}`">
      <KunChip color="default" class-name="cursor-pointer">
        <KunIcon name="lucide:bot" />
        {{ use.label }}
      </KunChip>
    </KunLink>
  </KunTooltip>
</template>
