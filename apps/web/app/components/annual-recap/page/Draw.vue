<script setup lang="ts">
import { settle } from '#shared/utils/api/problem'
import type { AnnualRecap } from '#shared/utils/api/schemas'
import { drawLine } from '~/constants/annualRecapLines'

const props = defineProps<{ recap: AnnualRecap }>()
const emit = defineEmits<{ update: [recap: AnnualRecap] }>()

const api = useApiClient()
const { current } = inject(RECAP_STAGE)!
const { moemoepoint } = storeToRefs(usePersistUserStore())
const drawing = ref(false)
const hasTotal = ref(false)
const draw = computed(() => props.recap.owner_state?.draw ?? null)
const awarded = computed(() => draw.value?.moemoepoint_awarded ?? 0)

const loadTotal = async () => {
  const me = await settle(api.GET('/me'))
  if (me.ok) {
    moemoepoint.value = me.data.moemoepoint
    hasTotal.value = true
  }
}
onMounted(() => {
  watch(
    current,
    (name) => {
      if (name === 'draw' && draw.value && !hasTotal.value) {
        void loadTotal()
      }
    },
    { immediate: true }
  )
})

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
    new Promise((resolve) => setTimeout(resolve, 1100))
  ])
  if (!result.ok) {
    drawing.value = false
    reportProblem(result.problem)
    return
  }
  await loadTotal()
  drawing.value = false
  emit('update', {
    ...props.recap,
    owner_state: { ...props.recap.owner_state, draw: result.data }
  })
}
</script>

<template>
  <AnnualRecapScene
    name="draw"
    speaker="kun"
    figure="draw"
    figure-alt="鲲把一颗扭蛋举到眼前，透过它看过来"
    :line="drawLine(draw?.moemoepoint_awarded ?? null)"
    :is-dense="!draw"
  >
    <template v-if="draw">
      <AnnualRecapBig label="扭蛋里装着" :value="awarded" unit="萌萌点" />
      <p
        v-if="hasTotal"
        class="recap-rise recap-paper text-foreground -rotate-1 self-start rounded-xl px-5 py-3 text-xl shadow-md md:text-3xl"
        style="--i: 2"
        aria-live="polite"
      >
        <span class="text-default-600 block text-sm">现在一共有</span>
        <template v-if="moemoepoint >= awarded">
          <span class="tabular-nums">
            {{ (moemoepoint - awarded).toLocaleString('en-US') }}
          </span>
          <span class="font-bold text-[#1d7be8] tabular-nums">
            + {{ awarded.toLocaleString('en-US') }}
          </span>
          <span class="text-default-500 mx-1.5">=</span>
        </template>
        <span class="font-bold tabular-nums">
          <AnnualRecapNumber :value="moemoepoint" />
        </span>
        <span class="text-base">萌萌点</span>
      </p>
    </template>

    <template v-else>
      <img
        src="/annual-recap/draw.webp"
        alt="一台装满彩色扭蛋的扭蛋机"
        draggable="false"
        :class="
          cn(
            'recap-rise h-[24dvh] w-auto self-start select-none md:h-[34dvh]',
            drawing && 'recap-rattle'
          )
        "
        style="--i: 1"
      />
      <div class="recap-rise" style="--i: 2">
        <KunButton size="lg" :loading="drawing" @click="turn">
          <KunIcon name="lucide:gift" />
          转动扭蛋机
        </KunButton>
      </div>
      <p
        class="recap-rise recap-paper text-foreground self-start rounded-md px-3 py-1 text-sm"
        style="--i: 3"
      >
        每人一次，最少 50 萌萌点，越大越难得，超过 300 的不到二十分之一。
      </p>
    </template>

    <p
      class="recap-rise recap-paper text-foreground flex rotate-[0.6deg] items-center gap-3 self-start rounded-xl px-4 py-2.5 shadow-md"
      style="--i: 4"
    >
      <KunIcon name="lucide:medal" class="text-warning-600 size-6 shrink-0" />
      三周年纪念勋章和头像框会在之后补发
    </p>
  </AnnualRecapScene>
</template>

<style scoped>
@media (prefers-reduced-motion: no-preference) {
  .recap-rattle {
    animation: recap-rattle 0.16s linear infinite;
  }
}

@keyframes recap-rattle {
  25% {
    transform: translateX(-5px) rotate(-1.5deg);
  }

  75% {
    transform: translateX(5px) rotate(1.5deg);
  }
}
</style>
