<script setup lang="ts">
const props = defineProps<{ workId: string; vndbId?: string }>()

const { data: games } = useFetch(() => `/play-online/${props.workId}`, {
  query: computed(() => ({ vndb: props.vndbId })),
  lazy: true
})
</script>

<template>
  <KunTooltip
    v-if="games?.length === 1"
    text="由云推 Gal 提供, 打开浏览器就能玩, 无需下载"
  >
    <KunButton
      :href="games[0]!.url"
      target="_blank"
      rel="noopener noreferrer"
      variant="flat"
      color="success"
      size="sm"
    >
      <span class="flex items-center gap-1">
        <KunIcon name="lucide:gamepad-2" />在线游玩
      </span>
    </KunButton>
  </KunTooltip>

  <KunPopover v-else-if="games?.length" position="bottom-end">
    <template #trigger>
      <KunButton variant="flat" color="success" size="sm">
        <span class="flex items-center gap-1">
          <KunIcon name="lucide:gamepad-2" />在线游玩
        </span>
      </KunButton>
    </template>

    <div class="flex w-80 max-w-[88vw] flex-col gap-1 p-2">
      <p class="text-default-500 px-2 pt-1 pb-1 text-xs">
        由云推 Gal 提供, 打开浏览器就能玩, 无需下载
      </p>
      <KunButton
        v-for="game in games"
        :key="game.url"
        :href="game.url"
        target="_blank"
        rel="noopener noreferrer"
        variant="light"
        color="default"
        size="sm"
        class-name="w-full justify-start"
      >
        {{ game.name }}
      </KunButton>
    </div>
  </KunPopover>
</template>
