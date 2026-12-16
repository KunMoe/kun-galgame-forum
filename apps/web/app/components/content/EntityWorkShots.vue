<script setup lang="ts">
import type { WorkScreenshot } from '#shared/utils/api/schemas'
import { galgameImageSourceRank } from '~/constants/galgameImageSource'

const props = defineProps<{
  screenshots: WorkScreenshot[]
  workId: string
}>()
const emit = defineEmits<{ navigate: [] }>()

const LIMIT = 8

const { allowsNsfw, isBlurred } = useContentStance()
const blurAll = useEntityCoverBlur()

// Same reading as the page gallery: an ungraded screenshot is not safe.
const isSafe = (s: WorkScreenshot) => s.image?.sexual === 'safe'

const shots = computed(() =>
  props.screenshots
    .filter((s) => !!s.image && (allowsNsfw.value || isSafe(s)))
    .sort(
      (a, b) =>
        galgameImageSourceRank(a.site) - galgameImageSourceRank(b.site) ||
        a.sort_order - b.sort_order
    )
)
const shown = computed(() => shots.value.slice(0, LIMIT))

const isMasked = (s: WorkScreenshot) =>
  (isBlurred.value || blurAll.value) && !isSafe(s)
</script>

<template>
  <section v-if="shown.length" class="space-y-2">
    <div class="flex items-center justify-between gap-2">
      <h4 class="text-sm font-semibold">
        游戏截图
        <span class="text-default-400 text-xs font-normal">
          共 {{ shots.length }} 张
        </span>
      </h4>
      <KunLink
        v-if="shots.length > LIMIT"
        :to="`/galgame/${workId}`"
        size="sm"
        underline="hover"
        @click="emit('navigate')"
      >
        查看全部
      </KunLink>
    </div>

    <KunLightboxGallery>
      <KunScrollShadow shadow-size="3rem">
        <div class="flex w-max gap-2 pb-1">
          <KunLightboxGalleryItem
            v-for="s in shown"
            :key="s.image!.hash ?? s.image!.url"
            :src="s.image!.url"
            :alt="s.caption"
            :wrap="false"
            v-slot="{ open }"
          >
            <button
              type="button"
              class="hover:ring-primary focus-visible:ring-primary block w-52 shrink-0 overflow-hidden rounded-lg ring-1 ring-transparent transition-all focus:outline-none"
              :aria-label="s.caption || '查看截图'"
              @click="open()"
            >
              <KunNsfwMask :active="isMasked(s)" label="成人向截图已模糊">
                <KunImage
                  :src="withImageVariant(s.image!.url, 'mini')"
                  :alt="s.caption"
                  loading="lazy"
                  object-fit="cover"
                  :thumbhash="s.image!.thumbhash ?? undefined"
                  class="aspect-video w-full cursor-zoom-in"
                />
              </KunNsfwMask>
            </button>
          </KunLightboxGalleryItem>
        </div>
      </KunScrollShadow>
    </KunLightboxGallery>
  </section>
</template>
