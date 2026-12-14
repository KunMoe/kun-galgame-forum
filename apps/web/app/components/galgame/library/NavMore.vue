<script setup lang="ts">
import { PLATFORM_OPTIONS } from '#shared/utils/galgameResourceVocab'
import { KUN_GALGAME_ORIGINAL_LANGUAGE_OPTIONS } from '~/constants/galgame'
import { RATED_RANKING_PLAYTIME_OPTIONS } from '~/constants/ratedRanking'
import { TAG_FILTER_MAX } from '~/components/search/items'

defineProps<{ tagSuggestions: SearchEntityItem[] }>()

const JA_ZH_LANGUAGES: string[] = ['ja', 'zh-hans', 'zh-hant']

const TAG_TREE_OPTIONS: FilterOption[] = [
  { value: '', label: '仅所选标签' },
  { value: '1', label: '含子标签', hint: '所选标签下的子标签也算' }
]

const { state, set, toggleTag } = useLibraryFilters()
const entityNames = useEntityNames()
const { showKUNGalgameAllOriginalLanguages } = storeToRefs(
  usePersistSettingsStore()
)

const languageOptions = computed(() =>
  KUN_GALGAME_ORIGINAL_LANGUAGE_OPTIONS.filter(
    (o) =>
      showKUNGalgameAllOriginalLanguages.value ||
      JA_ZH_LANGUAGES.includes(o.value) ||
      state.value.langs.includes(o.value)
  )
)

const pickTag = (column: LibraryTagColumn, item: SearchEntityItem) => {
  entityNames.remember(item)
  toggleTag(column, item.id)
}
</script>

<template>
  <KunTooltip text="带有其中任意一个标签即可" position="bottom">
    <FilterEntityMenu
      family="tag"
      icon="lucide:tags"
      label="任一标签"
      placeholder="搜索标签, 例如 校园"
      :selected-ids="state.anyTags"
      :selected-items="entityNames.itemsOf('tag', state.anyTags)"
      :suggestions="tagSuggestions"
      multiple
      :max="TAG_FILTER_MAX"
      @toggle="pickTag('anyTags', $event)"
    />
  </KunTooltip>
  <KunTooltip text="带有其中任何一个标签的都不显示" position="bottom">
    <FilterEntityMenu
      family="tag"
      icon="lucide:tag"
      label="排除标签"
      placeholder="搜索标签, 例如 NTR"
      :selected-ids="state.noneTags"
      :selected-items="entityNames.itemsOf('tag', state.noneTags)"
      :suggestions="tagSuggestions"
      multiple
      :max="TAG_FILTER_MAX"
      @toggle="pickTag('noneTags', $event)"
    />
  </KunTooltip>
  <FilterMenu
    icon="lucide:git-fork"
    label="子标签"
    :options="TAG_TREE_OPTIONS"
    :model-value="state.tagTree"
    @update:model-value="set({ tagTree: $event as LibraryFilters['tagTree'] })"
  />

  <span class="bg-default-200 h-6 w-px" aria-hidden="true" />

  <FilterMenu
    icon="lucide:monitor-smartphone"
    label="平台"
    multiple
    :columns="2"
    :options="PLATFORM_OPTIONS"
    :model-value="state.platforms"
    @update:model-value="
      set({ platforms: $event as LibraryFilters['platforms'] })
    "
  />
  <FilterMenu
    icon="lucide:languages"
    label="原语言"
    multiple
    :options="languageOptions"
    :model-value="state.langs"
    @update:model-value="set({ langs: $event as LibraryFilters['langs'] })"
  />
  <FilterMenu
    icon="lucide:clock"
    label="游玩时长"
    :options="RATED_RANKING_PLAYTIME_OPTIONS"
    :model-value="state.playtime"
    @update:model-value="set({ playtime: $event as string })"
  />
</template>
