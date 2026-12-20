<script setup lang="ts">
import { problemMessage } from '#shared/utils/api/message'
import type {
  WorkMergeFold,
  WorkMergeFoldProblem
} from '#shared/utils/api/schemas'

definePageMeta({ middleware: 'admin' })
useKunDisableSeo('作品合并记录')

const TABLE_LABELS: Record<WorkMergeFoldProblem['table_name'], string> = {
  galgame: '作品本身',
  galgame_resource: '资源',
  galgame_activity: '动态',
  galgame_comment_community_map: '旧评论映射',
  galgame_resource_relocation: '资源迁移记录',
  galgame_like: '点赞',
  galgame_favorite: '收藏',
  galgame_contributor: '贡献者',
  galgame_quiz_galgame: '题目关联',
  galgame_view_daily: '浏览量',
  feed_activity: '首页动态'
}

const CAUSE_LABELS: Record<WorkMergeFoldProblem['cause'], string> = {
  gone: '合并之后被删掉了（它自己，或者它合并进去的那一条）',
  elsewhere: '现在已经属于另一部作品',
  conflict: '原来那部作品上已经有一条一样的',
  purged_user: '发布它的用户已被清除全部内容',
  survivor_folded:
    '保留的那一部后来又被合并了一次，原作品的「已发布」「禁止发资源」「创建者」等标记可能留在了最后那部作品上'
}

const page = ref(1)
const limit = 20

const { data, problem, pending, status } = useKunApi(
  () => `admin-work-merge-folds:${page.value}`,
  (client, { signal }) =>
    client.GET('/admin/work-merge-folds', {
      params: { query: { page: page.value, limit } },
      signal
    })
)

const totalPage = computed(() =>
  data.value ? Math.max(1, pageCountOf(data.value.total, limit)) : 1
)

const counts = (fold: WorkMergeFold) =>
  [
    ['搬过去', fold.moved_count],
    ['同一个人在两边都有、只留一份', fold.dropped_count],
    ['数字合并相加', fold.summed_count],
    ['首页动态改为指向保留的作品', fold.repointed_count]
  ].filter(([, n]) => Number(n) > 0) as [string, number][]

const listStart = useTemplateRef('listStart')
const revealList = useRevealListStart(
  listStart,
  page,
  () => status.value === 'pending'
)
</script>

<template>
  <div class="w-full space-y-4">
    <div ref="listStart" class="scroll-mt-20">
      <h1 class="text-2xl font-bold">
        作品合并记录<KunPageLabel :page="page" />
      </h1>
      <p class="text-default-500 text-sm">
        鲲 Galgame
        论坛数据发现两部作品其实是同一部、把它们合并时，本站会把被合并那一部的资源、动态、点赞、收藏、贡献者、题目和浏览量搬到保留的那一部上，每一次都记在这里。如果合并被撤销，会按记录把这些搬回去；合并之后才新产生的数据留在原地。搬不回去的会单独列出来。2026-10-21
        之前的合并没有记录。
      </p>
    </div>

    <AdminListSkeleton v-if="pending" />
    <KunNull v-else-if="problem" :description="problemMessage(problem)" />
    <KunNull v-else-if="!data?.items.length" description="还没有合并记录" />

    <template v-else>
      <div
        v-for="fold in data.items"
        :key="fold.id"
        class="border-default-200 space-y-2 rounded-lg border p-3"
      >
        <div class="flex flex-wrap items-center gap-2 text-sm">
          <KunChip size="sm" :color="fold.undone_at ? 'warning' : 'primary'">
            {{ fold.undone_at ? '已撤销' : '生效中' }}
          </KunChip>
          <KunLink :to="`/galgame/${fold.old_work_id}`">
            #{{ fold.old_work_id }}
          </KunLink>
          <KunIcon name="lucide:arrow-right" class="text-default-400 size-4" />
          <KunLink :to="`/galgame/${fold.new_work_id}`">
            #{{ fold.new_work_id }}
          </KunLink>
          <KunTime
            :time="fold.folded_at"
            type="datetime"
            show-year
            class="ml-auto text-xs"
          />
        </div>

        <div class="flex flex-wrap gap-1.5">
          <KunChip
            v-for="[label, n] in counts(fold)"
            :key="label"
            size="sm"
            variant="flat"
          >
            {{ label }} {{ n }}
          </KunChip>
          <span v-if="fold.undone_at" class="text-default-500 text-xs">
            撤销于
            <KunTime :time="fold.undone_at" type="datetime" show-year />
          </span>
        </div>

        <div v-if="fold.problems.length" class="space-y-1">
          <p class="text-danger text-xs font-medium">
            {{ `有 ${fold.problems.length} 条没能搬回` }}
          </p>
          <ul class="text-default-600 space-y-0.5 text-xs">
            <li v-for="p in fold.problems" :key="`${p.table_name}:${p.row_id}`">
              {{ TABLE_LABELS[p.table_name] }} #{{ p.row_id }}:
              {{ CAUSE_LABELS[p.cause] }}
              <template v-if="p.current_work_id">
                (现在在
                <KunLink :to="`/galgame/${p.current_work_id}`">
                  #{{ p.current_work_id }}
                </KunLink>
                )
              </template>
            </li>
          </ul>
        </div>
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
