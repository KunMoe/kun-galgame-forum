<script setup lang="ts">
import { settle } from '#shared/utils/api/problem'
import type { AnnualRecap } from '#shared/utils/api/schemas'
import { recapDrawLine } from '~/constants/annualRecap'

const props = defineProps<{ recap: AnnualRecap }>()
const emit = defineEmits<{ update: [recap: AnnualRecap] }>()

const api = useApiClient()
const userStore = usePersistUserStore()
const drawing = ref(false)
const draw = computed(() => props.recap.owner_state?.draw ?? null)

const turn = async () => {
  if (drawing.value || !props.recap.owner_state) {
    return
  }
  drawing.value = true
  const [result] = await Promise.all([
    settle(
      api.POST('/me/annual-recaps/{year}/draw', {
        params: { path: { year: props.recap.year } }
      })
    ),
    // Long enough for the capsule to rattle.
    new Promise((resolve) => setTimeout(resolve, 900))
  ])
  drawing.value = false
  if (!result.ok) {
    reportProblem(result.problem)
    return
  }
  emit('update', {
    ...props.recap,
    owner_state: { ...props.recap.owner_state, draw: result.data }
  })
  const me = await settle(api.GET('/me'))
  if (me.ok) {
    userStore.moemoepoint = me.data.moemoepoint
  }
}
</script>

<template>
  <AnnualRecapPanel
    name="draw"
    tone="secondary"
    mascot="draw"
    mascot-alt="鲲转动扭蛋机，小鲸鱼接住一颗扭蛋"
    :mascot-class="drawing ? 'recap-rattle' : ''"
    reverse
  >
    <h2
      class="recap-rise text-default-900 text-2xl font-bold sm:text-4xl"
      style="--i: 1"
    >
      <AnnualRecapVoice text="感谢有{u}陪着鲲" />
    </h2>

    <div v-if="draw" class="space-y-3" aria-live="polite">
      <p class="text-lg">扭蛋里装着</p>
      <p class="text-secondary-700 text-6xl font-bold tabular-nums sm:text-7xl">
        {{ draw.moemoepoint_awarded }}
        <span class="text-default-600 text-xl font-normal">萌萌点</span>
      </p>
      <p class="text-lg">
        <AnnualRecapVoice :text="recapDrawLine(draw.moemoepoint_awarded)" />
      </p>
      <p class="text-default-600 text-sm">已经放进余额里了。</p>
    </div>

    <template v-else>
      <p class="recap-rise text-lg" style="--i: 2">
        <AnnualRecapVoice text="鲲准备了一台扭蛋机，{u}来转一下吧。" />
      </p>
      <div class="recap-rise" style="--i: 3">
        <KunButton size="lg" color="secondary" :loading="drawing" @click="turn">
          <KunIcon name="lucide:gift" />
          转动扭蛋机
        </KunButton>
      </div>
      <p class="recap-rise text-default-600 text-xs" style="--i: 4">
        每人一次，50 ~ 1007 萌萌点，按 μ = 50
        的正态分布抽取，越大越难得，最少也有 50。
      </p>
    </template>

    <p
      class="recap-rise flex items-center gap-3 rounded-2xl bg-white/60 px-4 py-3 text-left text-wrap dark:bg-white/10"
      style="--i: 5"
    >
      <KunIcon name="lucide:medal" class="text-warning-600 size-7 shrink-0" />
      三周年纪念勋章和头像框会在之后补发。
    </p>
  </AnnualRecapPanel>
</template>
