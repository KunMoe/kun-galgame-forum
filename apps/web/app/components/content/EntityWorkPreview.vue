<script setup lang="ts">
import type { Work, WorkCharacter } from '#shared/utils/api/schemas'
import { catalogVocabularyName } from '#shared/utils/catalogName'
import {
  resourceLanguageLabel,
  resourcePlatformLabel,
  resourceTypeLabel
} from '#shared/utils/galgameResourceVocab'
import {
  KUN_GALGAME_PLAYTIME_SOURCE_CONST,
  KUN_GALGAME_PLAYTIME_SOURCE_MAP
} from '~/constants/galgame-playtime'
import { workReleaseText } from '~/utils/galgame/releaseDate'
import { relationLabels } from '~/utils/galgame/relationLabel'

const props = defineProps<{ work: Work }>()
const emit = defineEmits<{ navigate: [] }>()

const TAG_LIMIT = 16
const RELATED_LIMIT = 8
const CHARACTER_LIMIT = 6

const nameOf = useCatalogName()
const { isBlurred } = useContentStance()
const blurAll = useEntityCoverBlur()

const playtime = computed(() => {
  for (const source of KUN_GALGAME_PLAYTIME_SOURCE_CONST) {
    const row = props.work.playtimes.find((p) => p.site === source)
    const meta = KUN_GALGAME_PLAYTIME_SOURCE_MAP[source]
    if (!row || (meta.hasVoteCount && row.vote_count < meta.minVotes)) {
      continue
    }
    const duration = formatDurationMinutes(row.minutes)
    if (duration) {
      return { duration, source: meta.short }
    }
  }
  return null
})

const facts = computed(() => {
  const w = props.work
  return [
    {
      icon: 'lucide:star',
      label: '评分',
      value: w.rating_score != null ? w.rating_score.toFixed(1) : '暂无',
      hint: w.rating_count ? `${w.rating_count} 人评分` : '还没有人评分'
    },
    {
      icon: 'lucide:calendar',
      label: '发售日期',
      value: workReleaseText(w.release_date, w.release_date_precision),
      hint: ''
    },
    {
      icon: 'lucide:clock',
      label: '通关时长',
      value: playtime.value?.duration ?? '未记录',
      hint: playtime.value ? `来自${playtime.value.source}` : ''
    }
  ]
})

const resourceChips = computed(() => [
  ...props.work.resource_types.map((t) => ({
    key: `type-${t}`,
    label: resourceTypeLabel(t),
    isType: true
  })),
  ...props.work.resource_languages.map((l) => ({
    key: `lang-${l}`,
    label: resourceLanguageLabel(l),
    isType: false
  })),
  ...props.work.resource_platforms.map((p) => ({
    key: `platform-${p}`,
    label: resourcePlatformLabel(p),
    isType: false
  }))
])

const tags = computed(() => props.work.tags.filter((t) => t.spoiler === 'none'))
const isTagsOpen = ref(false)
const shownTags = computed(() =>
  isTagsOpen.value ? tags.value : tags.value.slice(0, TAG_LIMIT)
)

const related = computed(() =>
  props.work.related_works
    .filter((w) => w.medium === 'galgame')
    .slice(0, RELATED_LIMIT)
)

const characters = computed(() =>
  props.work.roster
    .filter((c) => c.spoiler === 'none' && !!c.image)
    .slice(0, CHARACTER_LIMIT)
)
const isCharacterMasked = (c: WorkCharacter) =>
  (isBlurred.value || blurAll.value) && c.image?.sexual !== 'safe'
</script>

<template>
  <div class="flex flex-col gap-6">
    <section class="grid grid-cols-3 gap-2">
      <div
        v-for="fact in facts"
        :key="fact.label"
        class="bg-default-100 flex min-w-0 flex-col gap-0.5 rounded-lg px-3 py-2"
      >
        <span class="text-default-500 flex items-center gap-1 text-xs">
          <KunIcon :name="fact.icon" class="size-3.5" />
          {{ fact.label }}
        </span>
        <span class="truncate text-sm font-semibold">{{ fact.value }}</span>
        <span v-if="fact.hint" class="text-default-400 truncate text-xs">
          {{ fact.hint }}
        </span>
      </div>
    </section>

    <section v-if="resourceChips.length" class="flex flex-wrap gap-1.5">
      <span class="text-default-500 flex items-center gap-1 text-xs">
        <KunIcon name="lucide:download" class="size-3.5" />
        本站资源
      </span>
      <KunChip
        v-for="chip in resourceChips"
        :key="chip.key"
        size="xs"
        variant="flat"
        :color="chip.isType ? 'primary' : 'default'"
      >
        {{ chip.label }}
      </KunChip>
    </section>

    <ContentEntityWorkShots
      :screenshots="work.screenshots"
      :work-id="work.id"
      @navigate="emit('navigate')"
    />

    <slot />

    <section v-if="tags.length" class="space-y-2">
      <h4 class="text-sm font-semibold">
        标签
        <span class="text-default-400 text-xs font-normal">
          已隐藏剧透标签
        </span>
      </h4>
      <div class="flex flex-wrap gap-1.5">
        <KunLink
          v-for="tag in shownTags"
          :key="tag.id"
          :to="`/galgame/tag/${tag.id}`"
          underline="none"
          @click="emit('navigate')"
        >
          <KunChip
            size="sm"
            :class-name="
              cn(
                'cursor-pointer',
                tag.is_sexual
                  ? 'bg-danger/10 text-danger-600'
                  : 'bg-default-500/10'
              )
            "
          >
            {{ catalogVocabularyName(tag) }}
          </KunChip>
        </KunLink>
        <KunButton
          v-if="tags.length > TAG_LIMIT"
          size="xs"
          variant="light"
          @click="isTagsOpen = !isTagsOpen"
        >
          {{ isTagsOpen ? '收起' : `全部 ${tags.length} 个` }}
        </KunButton>
      </div>
    </section>

    <section v-if="work.series.length || related.length" class="space-y-3">
      <h4 class="text-sm font-semibold">系列与关联作品</h4>

      <div v-if="work.series.length" class="flex flex-wrap gap-2">
        <KunLink
          v-for="s in work.series"
          :key="s.id"
          :to="`/galgame/series/${s.id}`"
          underline="none"
          color="default"
          class-name="bg-default-100 hover:bg-default-200 flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-sm transition-colors"
          @click="emit('navigate')"
        >
          <KunIcon name="lucide:library" class="text-primary size-4" />
          <span class="font-medium">{{ nameOf(s).name }}</span>
          <span v-if="s.catalog_work_count" class="text-default-500 text-xs">
            共 {{ s.catalog_work_count }} 部
          </span>
        </KunLink>
      </div>

      <div v-if="related.length" class="grid grid-cols-3 gap-3 sm:grid-cols-4">
        <ContentEntityWorkTile
          v-for="w in related"
          :key="w.id"
          :work="w"
          :labels="relationLabels(w.relations)"
          @navigate="emit('navigate')"
        />
      </div>
    </section>

    <section v-if="characters.length" class="space-y-2">
      <h4 class="text-sm font-semibold">主要角色</h4>
      <div class="grid grid-cols-4 gap-2 sm:grid-cols-6">
        <KunLink
          v-for="c in characters"
          :key="c.id"
          :to="`/galgame/character/${c.id}`"
          underline="none"
          color="default"
          class-name="group flex flex-col items-center gap-1"
          @click="emit('navigate')"
        >
          <div
            class="bg-default-100 aspect-square w-full overflow-hidden rounded-full"
          >
            <KunImage
              :src="withImageVariant(c.image!.url, 'mini')"
              :alt="nameOf(c).name"
              loading="lazy"
              object-fit="cover"
              :thumbhash="c.image!.thumbhash ?? undefined"
              class-name="size-full"
              :image-class-name="
                cn(
                  'size-full object-top transition-transform group-hover:scale-105',
                  isCharacterMasked(c) && 'blur-lg'
                )
              "
            />
          </div>
          <span
            class="group-hover:text-primary line-clamp-1 w-full text-center text-xs"
          >
            {{ nameOf(c).name }}
          </span>
        </KunLink>
      </div>
    </section>
  </div>
</template>
