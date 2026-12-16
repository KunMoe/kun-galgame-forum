<script setup lang="ts">
import { problemMessage } from '#shared/utils/api/message'
import type { GalgameResourceDeletion } from '#shared/utils/api/schemas'
import { resourceTypeLabel } from '#shared/utils/galgameResourceVocab'
import { catalogNameText } from '~/utils/catalogName'
import { toKunUser } from '~/utils/userRef'

definePageMeta({ middleware: 'admin' })
useKunDisableSeo('资源删除记录')

const page = ref(1)
const limit = 20
const uploaderInput = ref('')
const workInput = ref('')
const filters = ref({ uploader: '', work: '' })

const applyFilters = () => {
  filters.value = {
    uploader: uploaderInput.value.trim(),
    work: workInput.value.trim()
  }
  page.value = 1
}

const { data, problem, pending, status } = useKunApi(
  () =>
    `admin-resource-deletions:${page.value}:${filters.value.uploader}:${filters.value.work}`,
  (client, { signal }) =>
    client.GET('/admin/galgame-resource-deletions', {
      params: {
        query: {
          page: page.value,
          limit,
          ...(filters.value.uploader
            ? { uploader_id: filters.value.uploader }
            : {}),
          ...(filters.value.work ? { work_id: filters.value.work } : {})
        }
      },
      signal
    })
)

const totalPage = computed(() =>
  data.value ? Math.max(1, pageCountOf(data.value.total, limit)) : 1
)

const isSelf = (d: GalgameResourceDeletion) => d.actor.id === d.uploader.id

const workTitle = (d: GalgameResourceDeletion) =>
  d.work ? catalogNameText(d.work, false) : `作品 #${d.work_id}`

const summary = (d: GalgameResourceDeletion) =>
  [resourceTypeLabel(d.resource_type), d.title, d.size]
    .filter(Boolean)
    .join(' · ')

const listStart = useTemplateRef('listStart')
const revealList = useRevealListStart(
  listStart,
  page,
  () => status.value === 'pending'
)
</script>

<template>
  <div class="w-full space-y-4">
    <div ref="listStart" class="scroll-mt-20 space-y-2">
      <h1 class="text-2xl font-bold">
        资源删除记录<KunPageLabel :page="page" />
      </h1>
      <p class="text-default-500 text-sm">
        每删除一条 Galgame 资源,
        这里就记下它删除前的内容、发布者、删除者和填写的原因。 他人删除的资源,
        发布者会收到一条不含删除者名字的站内信。 本记录从这个功能上线时开始,
        之前删除的资源没有记录。
      </p>
    </div>

    <form class="flex flex-wrap items-end gap-2" @submit.prevent="applyFilters">
      <KunInput
        v-model="uploaderInput"
        label="发布者 ID"
        placeholder="全部"
        class="w-40"
      />
      <KunInput
        v-model="workInput"
        label="作品 ID"
        placeholder="全部"
        class="w-40"
      />
      <KunButton type="submit" variant="flat">筛选</KunButton>
    </form>

    <AdminListSkeleton v-if="pending" />
    <KunNull v-else-if="problem" :description="problemMessage(problem)" />
    <KunNull v-else-if="!data?.items.length" description="暂无删除记录" />

    <template v-else>
      <div
        v-for="d in data.items"
        :key="d.id"
        class="border-default-200 space-y-2 rounded-lg border p-3"
      >
        <div class="flex flex-wrap items-center gap-2 text-sm">
          <KunChip size="sm" :color="isSelf(d) ? 'default' : 'danger'">
            {{ isSelf(d) ? '发布者自行删除' : '他人删除' }}
          </KunChip>
          <KunLink :to="`/galgame/${d.work_id}`">{{ workTitle(d) }}</KunLink>
          <span class="text-default-500">资源 #{{ d.resource_id }}</span>
          <KunTime
            :time="d.deleted_at"
            type="datetime"
            show-year
            class="ml-auto text-xs"
          />
        </div>

        <div class="flex flex-wrap items-center gap-2 text-sm">
          <span class="text-default-500">发布者</span>
          <UserHoverCard :user-id="d.uploader.id">
            <KunUserChip :user="toKunUser(d.uploader)" size="sm" />
          </UserHoverCard>
          <template v-if="!isSelf(d)">
            <span class="text-default-500">删除者</span>
            <UserHoverCard :user-id="d.actor.id">
              <KunUserChip :user="toKunUser(d.actor)" size="sm" />
            </UserHoverCard>
          </template>
        </div>

        <p v-if="d.deletion_reason" class="text-sm break-all">
          原因: {{ d.deletion_reason }}
        </p>
        <p v-else-if="!isSelf(d)" class="text-default-500 text-sm">
          未填写原因
        </p>

        <KunAccordion variant="light">
          <KunAccordionItem
            :value="d.id"
            :title="summary(d)"
            icon="lucide:file-archive"
          >
            <div class="space-y-2 text-sm">
              <p class="text-default-500">
                发布于
                <KunTime
                  :time="d.resource_created_at"
                  type="datetime"
                  show-year
                />
              </p>
              <pre
                v-if="d.content_markdown"
                class="bg-default-100 rounded-md p-2 break-all whitespace-pre-wrap"
                >{{ d.content_markdown }}</pre
              >
              <ul v-if="d.download_urls.length" class="space-y-0.5">
                <li
                  v-for="url in d.download_urls"
                  :key="url"
                  class="font-mono text-xs break-all"
                >
                  {{ url }}
                </li>
              </ul>
              <p v-else class="text-default-500">没有下载链接</p>
            </div>
          </KunAccordionItem>
        </KunAccordion>
      </div>

      <KunPagination
        v-if="totalPage > 1"
        v-model:current-page="page"
        :total-page="totalPage"
        :is-loading="status === 'pending'"
        @update:current-page="revealList"
      />
    </template>
  </div>
</template>
