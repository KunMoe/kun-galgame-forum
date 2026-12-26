<script setup lang="ts">
import type { AnnualRecap } from '#shared/utils/api/schemas'
import { recapDateText, recapDays, recapSeconds } from '~/constants/annualRecap'

const props = defineProps<{ recap: AnnualRecap }>()

// Seeded on the server, so the first client render shows the same second.
const now = useState('annual-recap-now', () => Date.now())
let timer: ReturnType<typeof setInterval> | undefined
onMounted(() => {
  now.value = Date.now()
  timer = setInterval(() => {
    now.value = Date.now()
  }, 1000)
})
onBeforeUnmount(() => clearInterval(timer))

const joinedOn = computed(() => recapDateText(props.recap.joined_at))
const seconds = computed(() => recapSeconds(props.recap.joined_at, now.value))
const days = computed(() => recapDays(props.recap.joined_at, now.value))
</script>

<template>
  <AnnualRecapPanel
    name="days"
    tone="warning"
    mascot="days"
    mascot-alt="琥珀抱着大沙漏"
    reverse
  >
    <p class="recap-rise text-lg" style="--i: 1">
      从{{ joinedOn }}注册的那天起，<AnnualRecapVoice text="{u}陪着鲲走过了" />
    </p>
    <p
      class="recap-rise text-default-900 text-4xl font-bold tabular-nums sm:text-6xl"
      style="--i: 2"
    >
      {{ seconds.toLocaleString('en-US') }}
      <span class="text-default-600 text-xl font-normal">秒</span>
    </p>
    <p class="recap-rise text-lg" style="--i: 3">
      共计
      <span class="text-default-900 text-2xl font-bold">
        <AnnualRecapNumber :value="days" />
      </span>
      天，<AnnualRecapVoice text="谢谢{u}！" />
    </p>
    <p class="recap-rise text-default-600 text-sm" style="--i: 4">
      <AnnualRecapVoice
        text="上面的数字还在走哦，{u}每多看一秒，就多陪一秒。"
      />
    </p>
  </AnnualRecapPanel>
</template>
