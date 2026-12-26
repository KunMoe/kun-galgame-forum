<script setup lang="ts">
const year = useAnnualRecapYear()
</script>

<template>
  <KunLink
    v-if="year"
    :to="`/annual-recap/${year}`"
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
        {{ year }} 年终总结
      </span>
      <span class="text-default-600 block text-xs">
        <AnnualRecapVoice text="这一年干了什么，鲲全都知道哦" />
      </span>
    </span>
    <KunIcon name="lucide:chevron-right" class="text-default-500 shrink-0" />
  </KunLink>
</template>
