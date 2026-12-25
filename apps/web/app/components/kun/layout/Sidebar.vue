<script setup lang="ts">
const props = withDefaults(
  defineProps<{
    className?: string
    forceExpanded?: boolean
  }>(),
  { className: '', forceExpanded: false }
)

const isCollapsed = computed(() => !props.forceExpanded)
const { agentEnabled } = useSiteFeatures()

const links = [
  {
    name: 'GitHub',
    icon: 'lucide:github',
    to: kungal.github,
    target: '_blank',
    tooltip: 'GitHub 仓库地址'
  },
  {
    name: 'RSS',
    icon: 'lucide:rss',
    to: '/rss',
    tooltip: '话题, Galgame 资源与 Gal 情报 RSS 订阅'
  },
  {
    name: 'Telegram',
    icon: 'ph:telegram-logo',
    to: kungal.domain.telegram_group,
    target: '_blank',
    tooltip: '加入 Telegram 交流群'
  }
]
</script>

<template>
  <div
    :class="
      cn(
        'scrollbar-hide bg-content1 border-kun shadow-kun-sm fixed z-20 flex h-full shrink-0 -translate-x-1 flex-col justify-between rounded-none border-r p-0 transition-all duration-300 sm:backdrop-blur-[var(--kun-background-blur)]',
        isCollapsed ? 'w-20' : 'w-3xs overflow-y-scroll',
        // Mobile drawer (force-expanded) is a popup over a scrim → opaque, like
        // the other menus (see .kun-sidebar-drawer in styles/tailwindcss.css).
        forceExpanded && 'kun-sidebar-drawer',
        className
      )
    "
    @click.stop
  >
    <div class="space-y-3 p-3">
      <template v-if="!isCollapsed">
        <div class="relative">
          <KunBrand :name="kungal.titleShort" />
          <KunWinterHat class-name="-top-2.5 -left-1.5 w-7.5" />
        </div>
        <NuxtLink
          v-if="agentEnabled"
          to="/chat"
          class="bg-primary/10 text-primary-600 hover:bg-primary/20 flex items-center gap-3 rounded-lg px-3 py-2 transition-colors"
        >
          <KunIcon name="lucide:bot-message-square" class="shrink-0 text-xl" />
          <span class="flex flex-col">
            <span class="text-sm font-medium">AI 帮找</span>
            <span class="text-xs opacity-80">说说剧情或氛围, 帮你找作品</span>
          </span>
        </NuxtLink>
      </template>
      <template v-else>
        <KunTooltip position="right" class-name="flex w-full justify-center">
          <KunLink
            class-name="flex justify-center items-center gap-0"
            underline="none"
            to="/"
          >
            <span class="relative flex">
              <KunImage
                class="size-12 rounded-2xl"
                src="/favicon.webp"
                :alt="kungal.titleShort"
              />
              <KunWinterHat />
            </span>
          </KunLink>
          <template #content>
            <div class="space-y-0.5">
              <p class="text-base font-bold">鲲 Galgame 论坛</p>
              <p class="text-xs">世界上最萌的 Galgame 论坛!</p>
            </div>
          </template>
        </KunTooltip>
      </template>

      <KunLayoutSidebarNSFWToggle :is-collapsed="isCollapsed" />

      <Transition name="sidebar-switch" mode="out-in">
        <template v-if="!isCollapsed">
          <KunLayoutSideBarNav />
        </template>
        <template v-else>
          <KunLayoutSideBarRail />
        </template>
      </Transition>
    </div>

    <div>
      <template v-if="!isCollapsed">
        <KunLayoutSideBarExternal />

        <div class="flex w-full justify-between px-7 py-6">
          <KunLink
            v-for="item in links"
            :key="item.name"
            underline="none"
            color="default"
            class-name="flex-col gap-0"
            :to="item.to"
            :target="item.target as '_blank'"
          >
            <KunIcon class="icon" :name="item.icon" />
            <span class="text-xs">{{ item.name }}</span>
          </KunLink>
        </div>
      </template>

      <template v-else>
        <div class="flex flex-col items-center gap-2 px-3 pb-4">
          <KunTooltip
            v-for="item in links"
            :key="item.name"
            :text="item.tooltip"
            position="right"
          >
            <KunButton
              :is-icon-only="true"
              variant="light"
              color="default"
              class-name="flex-col gap-0"
              :href="item.to"
              :target="item.target as '_blank'"
              :title="item.name"
            >
              <KunIcon class="icon text-xl" :name="item.icon" />
            </KunButton>
          </KunTooltip>
        </div>
      </template>
    </div>
  </div>
</template>

<style scoped>
.sidebar-switch-enter-active,
.sidebar-switch-leave-active {
  transition:
    opacity 0.2s ease,
    transform 0.2s ease;
}
.sidebar-switch-enter-from,
.sidebar-switch-leave-to {
  opacity: 0;
  transform: translateY(-4px);
}
</style>
