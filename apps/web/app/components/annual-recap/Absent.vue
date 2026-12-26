<script setup lang="ts">
defineProps<{ title: string; text: string }>()
</script>

<template>
  <div
    class="bg-info-50 text-default-800 flex min-h-dvh flex-col items-center justify-center gap-5 px-6 py-16 text-center"
  >
    <img
      src="/annual-recap/talk-quiet.webp"
      alt="白花躲在猫咪玩偶后面"
      class="h-[38dvh] w-auto select-none"
      draggable="false"
    />
    <h1 class="text-default-900 text-2xl font-bold sm:text-3xl">
      <AnnualRecapVoice :text="title" />
    </h1>
    <p class="max-w-md">
      <AnnualRecapVoice :text="text" />
    </p>
    <div class="flex flex-wrap justify-center gap-3">
      <slot />
      <KunButton href="/" variant="flat">回论坛</KunButton>
    </div>
  </div>
</template>
