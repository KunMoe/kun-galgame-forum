<script setup lang="ts">
import type { AnnualRecapEntry } from '#shared/utils/api/schemas'

const { data } = useKunApi<{ items: AnnualRecapEntry[] }>(
  'annual-recaps',
  (api, { signal }) => api.GET('/me/annual-recaps', { signal })
)
const latest = computed(() => data.value?.items[0])
</script>

<template>
  <KunLink
    v-if="latest"
    :to="`/annual-recap/${latest.year}`"
    color="default"
    underline="none"
    class-name="bg-primary-100 hover:bg-primary-200 flex items-center gap-3 overflow-hidden rounded-lg px-3 transition-colors"
  >
    <img
      src="/annual-recap/opening.webp"
      alt=""
      loading="lazy"
      class="h-16 w-auto shrink-0 py-1"
    />
    <span class="min-w-0 flex-1 py-2">
      <span class="text-default-900 block font-bold">
        {{ latest.year }} 年终总结
      </span>
      <span class="text-default-600 block text-xs">
        <AnnualRecapVoice text="{u}的这一年，鲲都写好了" />
      </span>
    </span>
    <KunIcon name="lucide:chevron-right" class="text-default-500 shrink-0" />
  </KunLink>
</template>
