<script setup lang="ts">
import {
  useDocumentVisibility,
  usePreferredReducedMotion,
  useResizeObserver
} from '@vueuse/core'
import { createSnow, type SnowLayer } from '~/utils/winter/snow'

const props = defineProps<{ layer: SnowLayer }>()

const canvas = shallowRef<HTMLCanvasElement | null>(null)
const colorMode = useColorMode()
const visibility = useDocumentVisibility()
const motion = usePreferredReducedMotion()

const snow = shallowRef<ReturnType<typeof createSnow>>(null)

const isRunning = computed(
  () => visibility.value === 'visible' && motion.value !== 'reduce'
)

onMounted(() => {
  snow.value = createSnow(canvas.value!, props.layer)
})

useResizeObserver(canvas, () => snow.value?.resize())

watch([snow, () => colorMode.value], () =>
  snow.value?.setDark(colorMode.value === 'dark')
)

watch([snow, isRunning], () =>
  isRunning.value ? snow.value?.start() : snow.value?.stop()
)

onBeforeUnmount(() => snow.value?.destroy())
</script>

<template>
  <canvas
    ref="canvas"
    aria-hidden="true"
    :class="
      cn(
        'pointer-events-none fixed inset-0 size-full motion-reduce:hidden',
        layer === 'front' && 'z-40'
      )
    "
  />
</template>
