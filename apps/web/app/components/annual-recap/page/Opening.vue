<script setup lang="ts">
import type { AnnualRecap } from '#shared/utils/api/schemas'

defineProps<{ recap: AnnualRecap; ownerName: string; isOwner: boolean }>()
</script>

<template>
  <AnnualRecapPanel
    name="opening"
    tone="primary"
    mascot="opening"
    mascot-alt="鲲骑着小鲸鱼挥手"
    eager
  >
    <p class="text-primary-700 font-semibold tracking-widest">
      鲲 Galgame 论坛 · {{ recap.year }}
    </p>
    <h1 class="text-default-900 text-3xl leading-tight font-bold sm:text-5xl">
      <span class="break-words">{{ ownerName }}</span> 的
      <span class="block">{{ recap.year }} 年终总结</span>
    </h1>
    <p class="text-lg">
      <AnnualRecapVoice
        :text="
          isOwner
            ? '喂，{u}！这一年都干了些什么，鲲可全都记着呢。'
            : '这个{u}把自己的一年公开给大家看了，一起来围观吧。'
        "
      />
    </p>
    <p
      class="text-default-600 flex items-center justify-center gap-2 text-sm md:justify-start"
    >
      <KunIcon name="lucide:chevrons-down" class="recap-nudge" />
      往下滑
    </p>
  </AnnualRecapPanel>
</template>

<style scoped>
@media (prefers-reduced-motion: no-preference) {
  .recap-nudge {
    animation: recap-nudge 1.4s ease-in-out infinite;
  }
}

@keyframes recap-nudge {
  50% {
    transform: translateY(4px);
  }
}
</style>
