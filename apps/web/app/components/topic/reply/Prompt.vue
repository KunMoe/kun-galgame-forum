<script setup lang="ts">
defineProps<{
  hasReplies: boolean
}>()

const { id, name, avatar } = storeToRefs(usePersistUserStore())
const { isEdit } = storeToRefs(useTempReplyStore())
const { replyDraft } = storeToRefs(usePersistKUNGalgameReplyStore())

const draftPreview = computed(() =>
  truncateRunes(
    markdownToText(replyDraft.value.mainContent ?? '').replace(/\s+/g, ' '),
    60
  ).trim()
)

const openComposer = () => {
  if (!id.value) {
    useAuthModal().open()
    return
  }
  isEdit.value = true
}
</script>

<template>
  <KunCard
    :is-hoverable="false"
    :is-transparent="false"
    class-name="hidden md:flex"
    content-class="space-y-3"
  >
    <p class="text-default-600 text-sm">
      {{
        hasReplies
          ? '看到这里了，说说你的想法吧～'
          : '为什么还没有一个人理这只可怜的萝莉呢'
      }}
    </p>

    <div class="flex items-center gap-3">
      <KunAvatar
        v-if="id"
        :user="{ id, name, avatar }"
        size="md"
        :is-navigation="false"
      />
      <div
        v-else
        class="bg-default-100 text-default-400 flex size-10 shrink-0 items-center justify-center rounded-full"
      >
        <KunIcon name="lucide:user-round" class="size-5" />
      </div>

      <button
        type="button"
        class="bg-default-100 hover:bg-default-200 text-default-500 min-w-0 flex-1 cursor-text truncate rounded-full px-4 py-2.5 text-left text-sm transition-colors"
        @click="openComposer"
      >
        <template v-if="!id">登录后即可参与回复</template>
        <template v-else-if="draftPreview">
          <span class="text-primary-600">[草稿]</span>
          <span class="text-default-700 ml-1">{{ draftPreview }}</span>
        </template>
        <template v-else>发布一条可爱的回复吧～</template>
      </button>

      <KunButton color="primary" @click="openComposer">
        <KunIcon name="lucide:reply" />
        {{ draftPreview && id ? '继续回复' : '回复' }}
      </KunButton>
    </div>
  </KunCard>
</template>
