<script setup lang="ts">
definePageMeta({
  middleware: () => {
    const { id } = usePersistUserStore()
    if (!id) {
      return navigateTo('/auth/required?redirect=%2Fadmin')
    }
    const { entryPath } = useAdminNav()
    if (!entryPath.value) {
      return navigateTo('/')
    }
  }
})

useKunDisableSeo('工作台')

const { groups, pathOf } = useAdminNav()
const { counts, pending } = useAdminQueueCounts()

const queues = computed(
  () => groups.value.find((group) => group.key === 'queue')?.items ?? []
)
const others = computed(() =>
  groups.value.filter((group) => group.key !== 'queue')
)
const totalWaiting = computed(() =>
  queues.value.reduce(
    (sum, item) => sum + (item.queue ? (counts.value[item.queue] ?? 0) : 0),
    0
  )
)
</script>

<template>
  <div class="space-y-8">
    <KunHeader
      name="工作台"
      description="这里汇总了需要你处理的事情，以及后台每个页面是做什么的。"
    />

    <section v-if="queues.length" class="space-y-3">
      <div class="flex items-center gap-2">
        <h2 class="text-lg font-semibold">待处理</h2>
        <span v-if="!pending" class="text-default-500 text-sm">
          {{ totalWaiting ? `共 ${totalWaiting} 件` : '都处理完了' }}
        </span>
      </div>
      <div class="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
        <KunCard
          v-for="item in queues"
          :key="item.name"
          :href="pathOf(item)"
          :is-transparent="false"
          bordered
          content-class="space-y-2"
        >
          <div class="flex items-center gap-2">
            <KunIcon :name="item.icon" class="text-primary size-5" />
            <span class="font-medium">{{ item.label }}</span>
          </div>
          <div class="flex items-baseline gap-1">
            <KunSkeleton v-if="pending" width="3rem" height="2rem" />
            <template v-else>
              <span
                :class="
                  cn(
                    'text-3xl font-bold',
                    item.queue && counts[item.queue]
                      ? 'text-danger-600'
                      : 'text-default-400'
                  )
                "
              >
                {{ item.queue ? (counts[item.queue] ?? '—') : '—' }}
              </span>
              <span class="text-default-500 text-sm">件等待处理</span>
            </template>
          </div>
          <p class="text-default-500 text-sm">{{ item.description }}</p>
        </KunCard>
      </div>
    </section>

    <section v-for="group in others" :key="group.key" class="space-y-3">
      <h2 class="text-lg font-semibold">{{ group.label }}</h2>
      <div class="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
        <KunCard
          v-for="item in group.items"
          :key="item.name"
          :href="pathOf(item)"
          :is-transparent="false"
          bordered
          padding="sm"
          content-class="flex items-start gap-3"
        >
          <KunIcon
            :name="item.icon"
            class="text-default-500 mt-0.5 size-5 shrink-0"
          />
          <div class="min-w-0 space-y-0.5">
            <p class="font-medium">{{ item.label }}</p>
            <p class="text-default-500 text-sm">{{ item.description }}</p>
          </div>
        </KunCard>
      </div>
    </section>
  </div>
</template>
