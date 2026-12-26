<script setup lang="ts">
import type { AnnualRecap } from '#shared/utils/api/schemas'
import { ANNUAL_RECAP_PERSONA } from '~/constants/annualRecap'

const props = defineProps<{
  recap: AnnualRecap
  ownerName: string
  isOwner: boolean
}>()

const emit = defineEmits<{ update: [recap: AnnualRecap] }>()

const persona = computed(() => ANNUAL_RECAP_PERSONA[props.recap.persona])
</script>

<template>
  <section
    data-recap-panel="ending"
    class="bg-primary-100 relative flex min-h-dvh snap-start flex-col items-center justify-center gap-6 overflow-hidden px-6 py-16 text-center"
  >
    <div
      aria-hidden="true"
      class="bg-primary-200 absolute bottom-0 left-1/2 size-[150vmin] -translate-x-1/2 translate-y-1/2 rounded-full"
    />
    <div
      class="text-default-800 relative flex w-full max-w-2xl flex-col items-center gap-5 text-balance"
    >
      <p class="text-lg">
        <AnnualRecapVoice :text="`${recap.year} 年，鲲颁给{u}的称号是`" />
      </p>
      <h2 class="text-primary-700 text-5xl font-bold sm:text-7xl">
        {{ persona.title }}
      </h2>
      <p class="max-w-lg text-lg">
        <AnnualRecapVoice :text="persona.description" />
      </p>
      <img
        src="/annual-recap/ending.webp"
        alt="鲲、莲、琥珀和白花一起放礼花"
        loading="lazy"
        draggable="false"
        class="max-h-[34dvh] w-auto max-w-full object-contain select-none"
      />
      <AnnualRecapShare
        v-if="isOwner"
        :recap="recap"
        :owner-name="ownerName"
        @update="(next: AnnualRecap) => emit('update', next)"
      />
      <template v-else>
        <p>
          <AnnualRecapVoice text="{u}的年终总结是不是也出炉了？" />
        </p>
        <KunButton :href="`/annual-recap/${recap.year}`" size="lg">
          看看自己的
        </KunButton>
      </template>
      <p class="text-default-600 text-sm">
        <AnnualRecapVoice text="明年也请多多指教，{u}。" />
      </p>
    </div>
  </section>
</template>
