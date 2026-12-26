<script setup lang="ts">
import type { AnnualRecap } from '#shared/utils/api/schemas'
import { recapDateText, recapDays, recapSeconds } from '~/constants/annualRecap'
import { daysLine } from '~/constants/annualRecapLines'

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
  <AnnualRecapScene
    name="days"
    speaker="kohaku"
    figure="days"
    figure-alt="琥珀用袖子掩着嘴笑，另一只手托着沙漏"
    :line="daysLine(days)"
  >
    <p
      class="recap-rise recap-paper text-foreground self-start rounded-md px-3 py-1 font-semibold md:text-lg"
      style="--i: 0"
    >
      从{{ joinedOn }}起，陪着鲲走过了
    </p>
    <p
      class="recap-rise recap-display recap-sticker text-4xl leading-tight whitespace-nowrap tabular-nums sm:text-5xl md:text-6xl xl:text-7xl"
      style="--i: 1"
    >
      {{ seconds.toLocaleString('en-US') }}
      <span class="text-2xl md:text-4xl">秒</span>
    </p>
    <p
      class="recap-rise recap-display recap-sticker text-3xl md:text-5xl"
      style="--i: 2"
    >
      <span class="text-xl md:text-3xl">共</span>
      <AnnualRecapNumber :value="days" />
      <span class="text-xl md:text-3xl">天</span>
    </p>
  </AnnualRecapScene>
</template>
