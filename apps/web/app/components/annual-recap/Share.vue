<script setup lang="ts">
import { settle } from '#shared/utils/api/problem'
import type { AnnualRecap } from '#shared/utils/api/schemas'

const props = defineProps<{ recap: AnnualRecap; posterUrl: string }>()
const emit = defineEmits<{ update: [recap: AnnualRecap] }>()

const api = useApiClient()
const saving = ref(false)

const setPublic = async (isPublic: boolean) => {
  if (saving.value) {
    return
  }
  saving.value = true
  const result = await settle(
    api.PATCH('/me/annual-recaps/{year}', {
      params: { path: { year: props.recap.year } },
      body: { is_public: isPublic }
    })
  )
  saving.value = false
  if (!result.ok) {
    reportProblem(result.problem)
    return
  }
  emit('update', result.data)
}

// NuxtLink drops a blob: address as unsafe, so a KunButton with this href was a
// link to nowhere.
const download = () => {
  const link = document.createElement('a')
  link.href = props.posterUrl
  link.download = `kungal-${props.recap.year}-annual-recap.png`
  link.click()
}

const copyLink = () =>
  useKunCopy(
    `${props.recap.owner.name ?? ''} 的 ${props.recap.year} 年终总结 - 鲲 Galgame 论坛\n${recapShareLink(props.recap)}`
  )
</script>

<template>
  <div class="recap-card space-y-4 p-4 pb-6 md:p-5 md:pb-7">
    <div class="flex flex-wrap gap-3">
      <KunButton size="lg" :disabled="!posterUrl" @click="download">
        <KunIcon name="lucide:download" />
        下载分享图
      </KunButton>
      <KunButton
        v-if="recap.is_public"
        size="lg"
        color="secondary"
        @click="copyLink"
      >
        <KunIcon name="lucide:link" />
        复制链接
      </KunButton>
    </div>
    <KunSwitch
      :model-value="recap.is_public"
      :disabled="saving"
      label="公开我的年终总结"
      :description="
        recap.is_public
          ? '现在任何人不登录也能看，搜索引擎也会收录。不想公开就关掉，马上就看不到了。'
          : '现在只有自己看得到。打开后，任何人不登录也能看，搜索引擎也会收录。'
      "
      @update:model-value="setPublic"
    />
    <p v-if="recap.games?.is_private" class="text-default-600 text-xs">
      游玩记录设为了私密，所以公开页和图片里都不会有游戏那一页。
    </p>
  </div>
</template>
