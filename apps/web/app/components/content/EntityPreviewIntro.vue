<script setup lang="ts">
defineProps<{ text: string }>()

const isOpen = ref(false)
</script>

<template>
  <section class="space-y-2">
    <p
      :class="
        cn(
          'text-default-700 text-sm leading-relaxed whitespace-pre-line',
          !isOpen && 'line-clamp-6'
        )
      "
    >
      {{ text }}
    </p>
    <KunButton
      v-if="text.length > 160"
      size="sm"
      variant="light"
      @click="isOpen = !isOpen"
    >
      {{ isOpen ? '收起' : '展开全部' }}
    </KunButton>
  </section>
</template>
