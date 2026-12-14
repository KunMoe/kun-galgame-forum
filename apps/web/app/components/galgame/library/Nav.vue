<script setup lang="ts">
import type { WorkFacets } from '#shared/utils/api/schemas'
import { PLATFORM_OPTIONS } from '#shared/utils/galgameResourceVocab'
import {
  KUN_GALGAME_LIBRARY_SORT_FIELD_MAP,
  KUN_GALGAME_ORIGINAL_LANGUAGE_OPTIONS
} from '~/constants/galgame'
import { RATED_RANKING_PLAYTIME_OPTIONS } from '~/constants/ratedRanking'
import { TAG_FILTER_MAX } from '~/components/search/items'

const props = withDefaults(
  defineProps<{
    total?: number | null
    pending?: boolean
    facets?: WorkFacets
  }>(),
  { total: null, pending: false, facets: undefined }
)

const COMPANY_FILTER_MAX = 10

const { state, set, toggleTag } = useLibraryFilters()

const { open: openSettingPanel } = useSettingPanel()

const entityNames = useEntityNames()
const suggestions = useEntityFacets(() => props.facets, entityNames)

const sortOptions = Object.entries(KUN_GALGAME_LIBRARY_SORT_FIELD_MAP).map(
  ([value, label]) => ({ value, label })
)

// Only the release-date sort reads the direction; the catalog's popularity and
// updated cursors are descending and have no ascending counterpart.
const isOrderable = computed(() => state.value.sortField === 'release_date')

const labelOf = (options: readonly FilterOption[], value: string) =>
  options.find((option) => option.value === value)?.label ?? value

const yearRangeLabel = computed(() => {
  const { releasedFrom: from, releasedTo: to } = state.value
  if (from && to) {
    return from === to ? `${from} 年` : `${from} - ${to}`
  }
  return from ? `${from} 年至今` : `${to} 年以前`
})

const setYears = (range: { from: string; to: string }) => {
  set({ releasedFrom: range.from, releasedTo: range.to })
}

const pickTag = (item: SearchEntityItem) => {
  entityNames.remember(item)
  toggleTag('tags', item.id)
}

const toggleCompany = (item: SearchEntityItem) => {
  entityNames.remember(item)
  const ids = state.value.company
  set({
    company: ids.includes(item.id)
      ? ids.filter((id) => id !== item.id)
      : [...ids, item.id].slice(0, COMPANY_FILTER_MAX)
  })
}

const tagChipPrefix: Record<LibraryTagColumn, string> = {
  tags: '标签',
  anyTags: '任一标签',
  noneTags: '排除标签'
}

const chips = computed<FilterChip[]>(() => {
  const f = state.value
  const list: FilterChip[] = []
  if (f.q) {
    list.push({ key: 'q', prefix: '搜索', label: f.q })
  }
  for (const column of LIBRARY_TAG_COLUMNS) {
    for (const id of f[column]) {
      list.push({
        key: `${column}:${id}`,
        prefix: tagChipPrefix[column],
        label: entityNames.labelOf('tag', id)
      })
    }
  }
  if (f.tagTree) {
    list.push({ key: 'tagTree', label: '含子标签' })
  }
  for (const id of f.company) {
    list.push({
      key: `company:${id}`,
      prefix: '会社',
      label: entityNames.labelOf('company', id)
    })
  }
  if (f.releasedFrom || f.releasedTo) {
    list.push({ key: 'years', label: yearRangeLabel.value })
  }
  for (const value of f.platforms) {
    list.push({
      key: `platform:${value}`,
      prefix: '平台',
      label: labelOf(PLATFORM_OPTIONS, value)
    })
  }
  for (const value of f.langs) {
    list.push({
      key: `lang:${value}`,
      prefix: '原语言',
      label: labelOf(KUN_GALGAME_ORIGINAL_LANGUAGE_OPTIONS, value)
    })
  }
  if (f.playtime) {
    list.push({
      key: 'playtime',
      label: labelOf(RATED_RANKING_PLAYTIME_OPTIONS, f.playtime)
    })
  }
  return list
})

const removeChip = (key: string) => {
  const [dimension = '', value = ''] = key.split(':')
  const f = state.value
  switch (dimension) {
    case 'q':
      set({ q: '' })
      break
    case 'tags':
    case 'anyTags':
    case 'noneTags':
      set({ [dimension]: f[dimension].filter((id) => id !== Number(value)) })
      break
    case 'tagTree':
      set({ tagTree: '' })
      break
    case 'company':
      set({ company: f.company.filter((id) => id !== Number(value)) })
      break
    case 'years':
      setYears({ from: '', to: '' })
      break
    case 'platform':
      set({ platforms: f.platforms.filter((p) => p !== value) })
      break
    case 'lang':
      set({ langs: f.langs.filter((l) => l !== value) })
      break
    case 'playtime':
      set({ playtime: '' })
      break
  }
}

const clearFilters = () => {
  set({
    q: '',
    tags: [],
    anyTags: [],
    noneTags: [],
    tagTree: '',
    company: [],
    releasedFrom: '',
    releasedTo: '',
    platforms: [],
    langs: [],
    playtime: ''
  })
}

const moreCount = computed(() => {
  const f = state.value
  return [
    f.anyTags.length,
    f.noneTags.length,
    f.tagTree,
    f.platforms.length,
    f.langs.length,
    f.playtime
  ].filter(Boolean).length
})
const isMoreOpen = ref(moreCount.value > 0)

watch(
  [
    () => state.value.company,
    () => [...state.value.tags, ...state.value.anyTags, ...state.value.noneTags]
  ],
  ([company, tag]) => entityNames.resolve({ company, tag }),
  { immediate: true }
)
</script>

<template>
  <FilterBar
    :chips="chips"
    :total="total"
    :pending="pending"
    @remove="removeChip"
    @clear="clearFilters"
  >
    <FilterMenu
      icon="lucide:arrow-down-up"
      label="排序"
      :options="sortOptions"
      :model-value="state.sortField"
      empty-value="popularity"
      @update:model-value="set({ sortField: $event as string })"
    />

    <KunTooltip
      v-if="isOrderable"
      :text="state.sortOrder === 'desc' ? '当前降序' : '当前升序'"
      position="bottom"
    >
      <button
        type="button"
        aria-label="切换排序方向"
        :class="filterPillSquareClass(false)"
        @click="set({ sortOrder: state.sortOrder === 'desc' ? 'asc' : 'desc' })"
      >
        <KunIcon
          :name="
            state.sortOrder === 'desc' ? 'lucide:arrow-down' : 'lucide:arrow-up'
          "
          class="size-4 text-inherit"
        />
      </button>
    </KunTooltip>

    <span class="bg-default-200 h-6 w-px" aria-hidden="true" />

    <KunTooltip text="同时带有所选的全部标签" position="bottom">
      <FilterEntityMenu
        family="tag"
        icon="lucide:tag"
        label="标签"
        placeholder="搜索标签, 例如 校园"
        :selected-ids="state.tags"
        :selected-items="entityNames.itemsOf('tag', state.tags)"
        :suggestions="suggestions.tags.value"
        multiple
        :max="TAG_FILTER_MAX"
        @toggle="pickTag"
      />
    </KunTooltip>
    <KunTooltip text="出自所选的任意一家会社" position="bottom">
      <FilterEntityMenu
        family="company"
        icon="lucide:building-2"
        label="会社"
        placeholder="搜索会社名, 例如 Key"
        :selected-ids="state.company"
        :selected-items="entityNames.itemsOf('company', state.company)"
        :suggestions="suggestions.companies.value"
        multiple
        :max="COMPANY_FILTER_MAX"
        @toggle="toggleCompany"
      />
    </KunTooltip>

    <span class="bg-default-200 h-6 w-px" aria-hidden="true" />

    <FilterYears
      :from="state.releasedFrom"
      :to="state.releasedTo"
      @update="setYears"
    />

    <FilterTrigger
      icon="lucide:sliders-horizontal"
      label="更多筛选"
      :value="moreCount ? `更多筛选 · ${moreCount}` : ''"
      :active="moreCount > 0"
      :open="isMoreOpen"
      :aria-expanded="isMoreOpen"
      @click="isMoreOpen = !isMoreOpen"
    />

    <template v-if="isMoreOpen" #more>
      <GalgameLibraryNavMore :tag-suggestions="suggestions.tags.value" />
    </template>

    <template #end>
      <FilterSearch
        :query="state.q"
        placeholder="搜索 Galgame 名称"
        history-key="gallib"
        @search="set({ q: $event })"
      />
      <KunTooltip text="卡片显示设置" position="bottom">
        <button
          type="button"
          :class="filterPillSquareClass(false)"
          aria-label="卡片显示设置"
          @click="openSettingPanel('galgame')"
        >
          <KunIcon name="lucide:layout-grid" class="size-4 text-inherit" />
        </button>
      </KunTooltip>
    </template>
  </FilterBar>
</template>
