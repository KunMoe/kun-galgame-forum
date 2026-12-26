<script setup lang="ts">
const props = withDefaults(
  defineProps<{
    counts: number[]
    unit: string
    label: string
    color?: 'info' | 'success'
  }>(),
  { color: 'info' }
)

const fills = {
  info: { base: 'bg-info-400', active: 'bg-info-600' },
  success: { base: 'bg-success-400', active: 'bg-success-600' }
}

const peak = computed(() => Math.max(1, ...props.counts))
const hovered = ref<number | null>(null)
const labelled = computed(
  () => hovered.value ?? props.counts.indexOf(Math.max(...props.counts))
)

const height = (count: number) =>
  count === 0 ? '2px' : `${Math.max(4, (count / peak.value) * 100)}%`

const summary = computed(() =>
  props.counts
    .map((count, i) => `${i + 1} 月 ${count} ${props.unit}`)
    .join('，')
)
</script>

<template>
  <div
    role="img"
    :aria-label="`${label}：${summary}`"
    class="recap-paper text-foreground rounded-xl px-4 pt-8 pb-3 shadow-md"
    @mouseleave="hovered = null"
  >
    <div class="border-default-300 flex h-20 items-end border-b md:h-28">
      <div
        v-for="(count, i) in counts"
        :key="i"
        class="flex h-full flex-1 items-end justify-center px-px"
        @mouseenter="hovered = i"
        @click="hovered = i"
      >
        <div
          :class="
            cn(
              'relative w-full max-w-6 rounded-t-sm transition-all',
              labelled === i ? fills[color].active : fills[color].base
            )
          "
          :style="{ height: height(count) }"
        >
          <span
            v-if="labelled === i"
            class="text-default-800 absolute bottom-full left-1/2 mb-1 -translate-x-1/2 text-xs font-semibold whitespace-nowrap tabular-nums"
          >
            {{ count.toLocaleString('en-US') }} {{ unit }}
          </span>
        </div>
      </div>
    </div>
    <div class="text-default-600 mt-1 flex text-xs tabular-nums">
      <span v-for="i in 12" :key="i" class="flex-1 text-center">{{ i }}</span>
    </div>
  </div>
</template>
