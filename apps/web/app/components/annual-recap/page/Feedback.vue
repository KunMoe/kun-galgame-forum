<script setup lang="ts">
import { settle } from '#shared/utils/api/problem'
import type { AnnualRecap } from '#shared/utils/api/schemas'
import { feedbackLine } from '~/constants/annualRecapLines'

const props = defineProps<{ recap: AnnualRecap }>()
const emit = defineEmits<{ update: [recap: AnnualRecap] }>()

const MAX_LENGTH = 2000

const api = useApiClient()
const saved = computed(() => props.recap.owner_state?.recap_feedback ?? '')
// Kept outside the page, so turning away does not lose what was typed.
const text = useState('annual-recap-feedback', () => saved.value)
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
  useMessage(
    text.value ? '寄出去了，琥珀会一字一句念给鲲听的♡' : '收回来了。害羞了吗？',
    'success'
  )
}
</script>

<template>
  <AnnualRecapScene
    name="feedback"
    speaker="kohaku"
    figure="feedback"
    figure-alt="琥珀围着红围巾，递出一个白色信封"
    :line="feedbackLine()"
    side="right"
  >
    <div
      class="recap-rise recap-paper text-foreground -rotate-[0.6deg] space-y-3 rounded-xl p-4 shadow-lg md:p-6"
      style="--i: 1"
    >
      <p class="recap-display text-xl md:text-2xl">写给鲲</p>
      <KunTextarea
        v-model="text"
        name="annual-recap-feedback"
        aria-label="反馈和建议"
        placeholder="功能、内容、界面、吐槽，什么都可以"
        :rows="7"
        :maxlength="MAX_LENGTH"
        show-char-count
      />
      <KunButton :loading="saving" :disabled="!isChanged" @click="send">
        <KunIcon name="lucide:send" />
        {{ saved ? '重新寄出' : '寄出去' }}
      </KunButton>
    </div>
  </AnnualRecapScene>
</template>
