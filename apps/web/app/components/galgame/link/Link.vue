<script setup lang="ts">
import type { CatalogLink } from '#shared/utils/api/schemas'
import { workLinkItems } from '#shared/utils/catalogLink'

const props = defineProps<{
  links: CatalogLink[]
}>()

// The identity ids had exactly one route to the surface: the external rating
// panel, which is only drawn for a source that actually returned a score. A
// work nobody has rated on VNDB therefore showed no VNDB link anywhere, while
// 官方网站 / 维基百科 / Wikidata sat right here — "不知道为什么不带 vndb 玩".
const items = computed(() => workLinkItems(props.links))
</script>

<template>
  <div v-if="items.length" class="bg-default-100 space-y-1 rounded-lg p-3">
    <h3 class="text-sm font-semibold">外部链接</h3>
    <GalgameEntityLinks :links="items" :preview="6" />
  </div>
</template>
