<script setup lang="ts">
import { settle } from '#shared/utils/api/problem'
import type { AnnualRecap } from '#shared/utils/api/schemas'

const props = defineProps<{ recap: AnnualRecap }>()
const emit = defineEmits<{ update: [recap: AnnualRecap] }>()

const MAX_LENGTH = 2000

const api = useApiClient()
const saved = computed(() => props.recap.owner_state?.recap_feedback ?? '')
const text = ref(saved.value)
const saving = ref(false)
const isChanged = computed(() => text.value.trim() !== saved.value)

const send = async () => {
  if (saving.value) {
    return
  }
  saving.value = true
  const result = await settle(
    api.PUT('/me/annual-recaps/{year}/feedback', {
      params: { path: { year: props.recap.year } },
      body: { recap_feedback: text.value.trim() || null }
    })
  )
  saving.value = false
  if (!result.ok) {
    reportProblem(result.problem)
    return
  }
  text.value = result.data.owner_state?.recap_feedback ?? ''
  emit('update', result.data)
  useMessage(text.value ? '鲲收到了，谢谢！' : '已经收回了', 'success')
}
</script>

<template>
  <AnnualRecapPanel
    name="feedback"
    tone="danger"
    mascot="feedback"
    mascot-alt="琥珀站在邮筒旁递出一封信"
  >
    <h2
      class="recap-rise text-default-900 text-2xl leading-snug font-bold sm:text-3xl"
      style="--i: 1"
    >
      <AnnualRecapVoice
        text="{u}对 kungal / nextmoe 的一切，有什么反馈和建议吗？"
      />
    </h2>
    <p class="recap-rise text-wrap" style="--i: 2">
      功能、内容、界面、吐槽，什么都可以写。只有管理员看得到，写完还能再改。
    </p>
    <div class="recap-rise space-y-3 text-left" style="--i: 3">
      <KunTextarea
        v-model="text"
        name="annual-recap-feedback"
        aria-label="反馈和建议"
        placeholder="写给鲲的话"
        :rows="6"
        :maxlength="MAX_LENGTH"
        show-char-count
      />
      <div class="flex justify-center md:justify-start">
        <KunButton :loading="saving" :disabled="!isChanged" @click="send">
          <KunIcon name="lucide:send" />
          {{ saved ? '更新' : '寄给鲲' }}
        </KunButton>
      </div>
    </div>
  </AnnualRecapPanel>
</template>
