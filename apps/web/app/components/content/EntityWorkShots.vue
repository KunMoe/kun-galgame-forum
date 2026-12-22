<script setup lang="ts">
import type { WorkScreenshot } from '#shared/utils/api/schemas'
import { orderPreviewScreenshots } from '~/utils/galgame/screenshotOrder'

const props = defineProps<{ screenshots: WorkScreenshot[] }>()

const PREVIEW = 6

const { allowsNsfw, isBlurred } = useContentStance()
const blurAll = useEntityCoverBlur()

// Same reading as the page gallery: an ungraded screenshot is not safe.
const isSafe = (s: WorkScreenshot) => s.image?.sexual === 'safe'

const shots = computed(() =>
  orderPreviewScreenshots(
    props.screenshots.filter(
      (s) => !!s.image && (allowsNsfw.value || isSafe(s))
    )
  )
)

const isExpanded = ref(false)
const shown = computed(() =>
  isExpanded.value ? shots.value : shots.value.slice(0, PREVIEW)
)
const folded = computed(() => shots.value.length - shown.value.length)
const isFold = (index: number) =>
  folded.value > 0 && index === shown.value.length - 1

const revealed = ref<string[]>([])
const reveal = (s: WorkScreenshot) => {
  revealed.value = [...revealed.value, s.image!.url]
}
const isMasked = (s: WorkScreenshot) =>
  (isBlurred.value || blurAll.value) &&
  !isSafe(s) &&
  !revealed.value.includes(s.image!.url)

const isLightboxOpen = ref(false)
const lightboxIndex = ref(0)
const lightboxImages = computed(() =>
  shots.value.map((s) => ({
    src: s.image!.url,
    alt: s.caption,
    thumbhash: s.image!.thumbhash ?? undefined,
    width: s.image!.width ?? undefined,
    height: s.image!.height ?? undefined,
    veiled: isMasked(s)
  }))
)

const openShot = (index: number) => {
  if (isFold(index)) {
    isExpanded.value = true
    return
  }
  lightboxIndex.value = index
  isLightboxOpen.value = true
}
</script>

<template>
  <section v-if="shots.length" class="space-y-2">
    <h4 class="text-sm font-semibold">
      游戏截图 / CG
      <span class="text-default-400 text-xs font-normal">
        共 {{ shots.length }} 张
      </span>
    </h4>

    <div class="grid grid-cols-2 gap-2 sm:grid-cols-3">
      <button
        v-for="(s, i) in shown"
        :key="s.image!.hash ?? s.image!.url"
        type="button"
        :class="
          cn(
            'hover:ring-primary focus-visible:ring-primary relative block w-full overflow-hidden rounded-lg ring-1 ring-transparent transition-all focus:outline-none',
            isFold(i) ? 'cursor-pointer' : 'cursor-zoom-in'
          )
        "
        :aria-label="
          isFold(i) ? `显示全部 ${shots.length} 张` : s.caption || '查看截图'
        "
        @click="openShot(i)"
      >
        <KunNsfwMask
          :active="isMasked(s) && !isFold(i)"
          label="成人向截图已模糊"
          @reveal="reveal(s)"
        >
          <KunImage
            :src="withImageVariant(s.image!.url, 'mini')"
            :alt="s.caption"
            loading="lazy"
            object-fit="cover"
            :thumbhash="s.image!.thumbhash ?? undefined"
            class-name="block aspect-video w-full"
            :image-class-name="cn(isMasked(s) && isFold(i) && 'blur-xl')"
          />
        </KunNsfwMask>
        <div
          v-if="isFold(i)"
          class="absolute inset-0 flex flex-col items-center justify-center bg-black/60 text-white"
        >
          <span class="text-lg font-medium">+{{ folded }}</span>
          <span class="text-xs">显示全部</span>
        </div>
      </button>
    </div>

    <KunLightbox
      v-model:is-open="isLightboxOpen"
      :images="lightboxImages"
      :initial-index="lightboxIndex"
      @reveal="reveal(shots[$event]!)"
    />
  </section>
</template>
