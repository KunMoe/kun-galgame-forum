<script setup lang="ts">
import { settle } from '#shared/utils/api/problem'
import type { AnnualRecap } from '#shared/utils/api/schemas'
import {
  ANNUAL_RECAP_PERSONA,
  recapPosterStats,
  recapText
} from '~/constants/annualRecap'

const props = defineProps<{ recap: AnnualRecap; ownerName: string }>()
const emit = defineEmits<{ update: [recap: AnnualRecap] }>()

const api = useApiClient()
const seed = useRecapSeed()
const saving = ref(false)
const drawing = ref(false)
const posterUrl = ref('')
const isPosterOpen = ref(false)

// The site also answers on its backup domain, so a link names the one in use.
const shareLink = () =>
  props.recap.share_token
    ? `${window.location.origin}/annual-recap/share/${props.recap.share_token}`
    : window.location.origin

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

const copyLink = () =>
  useKunCopy(
    `${props.ownerName} 的 ${props.recap.year} 年终总结 - 鲲 Galgame 论坛\n${shareLink()}`
  )

const releasePoster = () => {
  if (posterUrl.value) {
    URL.revokeObjectURL(posterUrl.value)
    posterUrl.value = ''
  }
}
onBeforeUnmount(releasePoster)

const makePoster = async () => {
  if (drawing.value) {
    return
  }
  drawing.value = true
  const persona = ANNUAL_RECAP_PERSONA[props.recap.persona]
  try {
    const blob = await drawRecapPoster({
      year: props.recap.year,
      ownerName: props.ownerName,
      title: persona.title,
      description: recapText(persona.description, seed.value),
      mascot: persona.mascot,
      stats: recapPosterStats(props.recap, Date.now()),
      footer: shareLink().replace(/^https?:\/\//, '')
    })
    releasePoster()
    posterUrl.value = URL.createObjectURL(blob)
    isPosterOpen.value = true
  } catch {
    useMessage('图片生成失败，换个浏览器再试一次', 'error')
  } finally {
    drawing.value = false
  }
}
</script>

<template>
  <div
    class="w-full max-w-lg space-y-4 rounded-2xl bg-white/60 p-5 dark:bg-white/10"
  >
    <KunSwitch
      :model-value="recap.is_public"
      :disabled="saving"
      label="公开我的年终总结"
      description="打开后，拿到链接的人不登录也能看。关掉后旧链接立即失效。"
      @update:model-value="setPublic"
    />
    <p
      v-if="recap.games?.is_private"
      class="text-default-600 text-left text-xs"
    >
      游玩记录设为了私密，所以公开页和图片里都不会有游戏那一页。
    </p>
    <div class="flex flex-wrap justify-center gap-3">
      <KunButton v-if="recap.share_token" variant="flat" @click="copyLink">
        <KunIcon name="lucide:link" />
        复制链接
      </KunButton>
      <KunButton :loading="drawing" @click="makePoster">
        <KunIcon name="lucide:image-down" />
        生成分享图
      </KunButton>
    </div>

    <KunModal
      v-model="isPosterOpen"
      title="分享图"
      inner-class-name="w-full max-w-md"
    >
      <div class="space-y-4">
        <img
          :src="posterUrl"
          :alt="`${ownerName} 的 ${recap.year} 年终总结图片`"
          class="mx-auto max-h-[62dvh] w-auto rounded-lg"
        />
        <p class="text-default-600 text-center text-sm">
          手机上也可以长按图片保存
        </p>
        <KunButton
          full-width
          :href="posterUrl"
          :download="`kungal-${recap.year}-annual-recap.png`"
        >
          下载图片
        </KunButton>
      </div>
    </KunModal>
  </div>
</template>
