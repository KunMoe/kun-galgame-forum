<script setup lang="ts">
import { useEventListener } from '@vueuse/core'
import { settle, type ClientProblem } from '#shared/utils/api/problem'
import { problemMessage } from '#shared/utils/api/message'
import type { ReviewAuthor, ReviewItem } from '#shared/utils/api/schemas'
import { TRUST_REVIEW_TABS, type ReviewTab } from '~/constants/trust'

definePageMeta({
  middleware: 'permission',
  permissions: ['trust.review']
})

useKunDisableSeo('举报与内容审核')

const LIMIT = 30
const TAB_VALUES = TRUST_REVIEW_TABS.map((t) => t.value)

const filters = useQueryState(
  {
    tab: queryEnum<ReviewTab>(TAB_VALUES, 'pending'),
    author: queryString(''),
    page: queryPage()
  },
  { pageKey: 'page' }
)
const { item: selectedId } = useQueryState({ item: queryString('') })

const authorName = useState<string>('admin-moderation-author-name', () => '')

const api = useApiClient()
const { counts } = useAdminQueueCounts()

const { data, problem, status, pending, refresh } = useKunApi(
  () =>
    `admin-review-items:${filters.tab.value}:${filters.page.value}:${filters.author.value}`,
  (client, { signal }) =>
    client.GET('/admin/review-items', {
      params: {
        query: {
          page: filters.page.value,
          limit: LIMIT,
          ...(filters.tab.value === 'all' ? {} : { state: filters.tab.value }),
          ...(filters.author.value ? { author_id: filters.author.value } : {})
        }
      },
      signal
    })
)

const items = computed(() => data.value?.items ?? [])
const total = computed(() => data.value?.total ?? 0)

const tabs = computed(() =>
  TRUST_REVIEW_TABS.map((tab) => ({
    value: tab.value,
    textValue:
      tab.value === 'pending' && counts.value.moderation
        ? `${tab.textValue} ${counts.value.moderation}`
        : tab.textValue
  }))
)

const details = shallowReactive(new Map<string, ReviewItem>())
const detailProblem = ref<ClientProblem | null>(null)
const detail = computed(() => details.get(selectedId.value) ?? null)

const fetchDetail = (id: string) =>
  settle(
    api.GET('/admin/review-items/{review_item_id}', {
      params: { path: { review_item_id: id } }
    })
  )

const prefetch = async (id: string | undefined) => {
  if (!id || details.has(id)) {
    return
  }
  const result = await fetchDetail(id)
  if (result.ok) {
    details.set(id, result.data)
  }
}

const isStale = (id: string) => {
  const cached = details.get(id)
  const row = items.value.find((it) => it.id === id)
  return (
    !cached ||
    (!!row &&
      (row.state !== cached.state || row.claimant?.id !== cached.claimant?.id))
  )
}

const load = async (id: string) => {
  detailProblem.value = null
  if (!id) {
    return
  }
  if (isStale(id)) {
    const result = await fetchDetail(id)
    if (selectedId.value !== id) {
      return
    }
    if (!result.ok) {
      detailProblem.value = result.problem
      return
    }
    details.set(id, result.data)
  }
  const index = items.value.findIndex((it) => it.id === id)
  prefetch(items.value[index + 1]?.id)
}

// The detail loads after mount: started in setup, the client would render a
// spinner where the server rendered the empty pane, a hydration mismatch.
onMounted(() => watch(selectedId, load, { immediate: true }))

const select = (id: string) => {
  selectedId.value = id
}

const selectedIndex = computed(() =>
  items.value.findIndex((it) => it.id === selectedId.value)
)

const step = (delta: number) => {
  const list = items.value
  if (!list.length) {
    return
  }
  const from = selectedIndex.value
  const next = list[from < 0 ? 0 : from + delta]
  if (next) {
    select(next.id)
    nextTick(() =>
      document
        .querySelector(`[data-review-item="${next.id}"]`)
        ?.scrollIntoView({ block: 'nearest' })
    )
  }
}

const onUpdated = (item: ReviewItem) => {
  details.set(item.id, item)
  refresh()
}

const onDecided = async (item: ReviewItem) => {
  details.set(item.id, item)
  const list = items.value
  const index = list.findIndex((it) => it.id === item.id)
  const next = list
    .slice(index + 1)
    .concat(list.slice(0, Math.max(index, 0)))
    .find((it) => it.state === 'pending' || it.state === 'claimed')
  if (next) {
    select(next.id)
  }
  await Promise.all([refresh(), refreshAdminQueueCounts()])
}

const showAuthorHistory = (author: ReviewAuthor) => {
  authorName.value = author.profile.name ?? ''
  filters.set({ tab: 'all', author: author.profile.id })
}

const clearAuthor = () => {
  authorName.value = ''
  filters.author.value = ''
}

const detailPane = useTemplateRef('detailPane')
const listWidth = ref(400)

const isTyping = (target: EventTarget | null) =>
  target instanceof HTMLElement &&
  (target.isContentEditable ||
    ['INPUT', 'TEXTAREA', 'SELECT'].includes(target.tagName))

useEventListener('keydown', (event: KeyboardEvent) => {
  if ((event.metaKey || event.ctrlKey) && event.key === 'Enter') {
    if (detailPane.value?.canSubmit) {
      event.preventDefault()
      detailPane.value.submit()
    }
    return
  }
  if (
    event.metaKey ||
    event.ctrlKey ||
    event.altKey ||
    isTyping(event.target)
  ) {
    return
  }
  if (event.key === 'j') {
    step(1)
  } else if (event.key === 'k') {
    step(-1)
  }
})

const listStart = useTemplateRef('listStart')
const revealList = useRevealListStart(
  listStart,
  () => filters.page.value,
  () => status.value === 'pending'
)
</script>

<template>
  <div class="flex h-[calc(100dvh-7.5rem)] min-h-[36rem] flex-col gap-3">
    <div class="shrink-0">
      <h1 class="text-xl font-bold">举报与内容审核</h1>
      <p class="text-default-500 text-sm">
        用户举报和 AI
        发现的问题内容都在这里。点开一条，看清内容和前因后果，再判断是否违规。越紧急的排得越靠前。
      </p>
    </div>

    <KunSplitPane
      v-model:size="listWidth"
      :min-size="320"
      :max-size="560"
      :show-pane="selectedId ? 'end' : 'start'"
      class="min-h-0 flex-1"
    >
      <template #start>
        <div class="flex h-full min-h-0 flex-col gap-2 pr-1">
          <KunTab
            v-model="filters.tab.value"
            :items="tabs"
            variant="underlined"
            color="primary"
            size="sm"
          />

          <div
            v-if="filters.author.value"
            class="flex items-center gap-2 text-sm"
          >
            <span class="text-default-500">只看</span>
            <KunChip
              color="primary"
              variant="flat"
              closable
              @close="clearAuthor"
            >
              {{ authorName || `用户 ID ${filters.author.value}` }}
            </KunChip>
            <span class="text-default-500">的审核记录</span>
          </div>

          <div
            ref="listStart"
            class="scrollbar-hide min-h-0 flex-1 scroll-mt-20 space-y-2 overflow-y-auto"
          >
            <h2 class="sr-only">
              审核列表<KunPageLabel :page="filters.page.value" />
            </h2>
            <AdminListSkeleton v-if="pending" />
            <KunNull
              v-else-if="problem"
              :description="problemMessage(problem)"
            />
            <KunNull
              v-else-if="!items.length"
              :description="
                filters.tab.value === 'pending'
                  ? '没有待处理的内容，辛苦了'
                  : '这里还没有记录'
              "
            />
            <AdminModerationQueueItem
              v-for="row in items"
              v-else
              :key="row.id"
              :data-review-item="row.id"
              :item="row"
              :selected="row.id === selectedId"
              @select="select(row.id)"
            />

            <KunPagination
              v-if="total > LIMIT"
              v-model:current-page="filters.page.value"
              :total-page="pageCountOf(total, LIMIT)"
              :is-loading="status === 'pending'"
              @update:current-page="revealList"
            />
          </div>

          <p
            class="text-default-400 hidden shrink-0 items-center gap-1 text-xs sm:flex"
          >
            <KunKbd keys="J" /> 下一条 <KunKbd keys="K" /> 上一条
          </p>
        </div>
      </template>

      <template #end>
        <div
          class="scrollbar-hide h-full overflow-y-auto pb-6 @3xl/kun-split:pl-4"
        >
          <AdminModerationDetail
            v-if="detail"
            ref="detailPane"
            :item="detail"
            @back="selectedId = ''"
            @updated="onUpdated"
            @decided="onDecided"
            @show-author-history="showAuthorHistory"
          />
          <div
            v-else-if="selectedId && detailProblem"
            class="flex h-full flex-col items-center justify-center gap-3"
          >
            <KunNull :description="problemMessage(detailProblem)" />
            <KunButton variant="flat" @click="load(selectedId)">重试</KunButton>
          </div>
          <div v-else-if="selectedId" class="space-y-4">
            <KunSkeleton height="2rem" width="60%" rounded="lg" />
            <KunSkeleton height="12rem" rounded="lg" />
            <KunSkeleton height="6rem" rounded="lg" />
          </div>
          <div
            v-else
            class="text-default-500 flex h-full flex-col items-center justify-center gap-2 text-center text-sm"
          >
            <KunIcon name="lucide:mouse-pointer-click" class="size-8" />
            <p>从左边选一条开始处理</p>
            <p class="text-default-400 text-xs">
              处理完一条会自动跳到下一条待处理的
            </p>
          </div>
        </div>
      </template>
    </KunSplitPane>
  </div>
</template>
