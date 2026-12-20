<script setup lang="ts">
import type { KunAdminPageAsideItem } from '~/constants/admin'

useKunDisableSeo('管理后台')

const route = useRoute()
const { items, groups, pathOf } = useAdminNav()
const { counts } = useAdminQueueCounts()

const HOME = '/admin'

const isHome = computed(() => route.path.replace(/\/$/, '') === HOME)
const isCurrent = (item: KunAdminPageAsideItem) => {
  const path = pathOf(item)
  return route.path === path || route.path.startsWith(`${path}/`)
}
const countOf = (item: KunAdminPageAsideItem) =>
  item.queue ? (counts.value[item.queue] ?? 0) : 0

// The nav used to exist only as the `sm:block` column below, so a phone got
// no navigation at all. A horizontal KunTab contains its own overflow, so
// every entry scrolls inside the strip.
const mobileItems = computed(() => [
  { value: HOME, textValue: '工作台', icon: 'lucide:layout-dashboard' },
  ...items.value.map((item) => ({
    value: pathOf(item),
    textValue: countOf(item) ? `${item.label} ${countOf(item)}` : item.label,
    icon: item.icon
  }))
])
const mobileCurrent = computed(() => {
  if (isHome.value) {
    return HOME
  }
  const current = items.value.find(isCurrent)
  return current ? pathOf(current) : route.path
})
</script>

<template>
  <div class="flex flex-col gap-4 sm:flex-row sm:items-start">
    <div class="sm:hidden">
      <KunTab
        :model-value="mobileCurrent"
        :items="mobileItems"
        variant="underlined"
        color="primary"
        @update:model-value="navigateTo"
      />
    </div>

    <nav
      aria-label="管理后台"
      class="scrollbar-hide sticky top-22 hidden max-h-[calc(100dvh-6.5rem)] w-52 shrink-0 space-y-4 overflow-y-auto pb-4 sm:block"
    >
      <KunNavItem
        label="工作台"
        icon="lucide:layout-dashboard"
        :href="HOME"
        :current="isHome"
        class-name="w-full justify-start"
      />
      <div v-for="group in groups" :key="group.key" class="space-y-0.5">
        <p class="text-default-400 px-3 pb-1 text-xs font-medium">
          {{ group.label }}
        </p>
        <div v-for="item in group.items" :key="item.name" class="relative">
          <KunNavItem
            :label="item.label"
            :icon="item.icon"
            :href="pathOf(item)"
            :current="isCurrent(item)"
            class-name="w-full justify-start pr-10"
          />
          <KunChip
            v-if="countOf(item)"
            size="xs"
            color="danger"
            class-name="pointer-events-none absolute top-1/2 right-2 -translate-y-1/2"
          >
            {{ countOf(item) > 99 ? '99+' : countOf(item) }}
          </KunChip>
        </div>
      </div>
    </nav>

    <div class="min-w-0 flex-1">
      <NuxtPage />
    </div>
  </div>
</template>
