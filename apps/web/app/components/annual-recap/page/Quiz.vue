<script setup lang="ts">
import type { AnnualRecap } from '#shared/utils/api/schemas'
import { recapQuizTrait } from '~/constants/annualRecap'

const props = defineProps<{ quiz: NonNullable<AnnualRecap['quiz_answers']> }>()

const rate = computed(() =>
  Math.round((props.quiz.correct_count / props.quiz.answer_count) * 100)
)
</script>

<template>
  <AnnualRecapPanel
    name="quiz"
    tone="primary"
    mascot="quiz"
    mascot-alt="莲戴着学士帽举起圆圈牌"
    reverse
  >
    <h2
      class="recap-rise text-default-900 text-2xl font-bold sm:text-3xl"
      style="--i: 1"
    >
      <AnnualRecapVoice text="{u}答了" />
      <span class="text-primary-700 mx-2 text-5xl sm:text-6xl">
        <AnnualRecapNumber :value="quiz.answer_count" />
      </span>
      道 Galgame 题
    </h2>
    <p class="recap-rise text-lg" style="--i: 2">
      答对 {{ quiz.correct_count }} 道，正确率
      <span class="text-default-900 text-3xl font-bold">
        <AnnualRecapNumber :value="rate" />%
      </span>
    </p>
    <p class="recap-rise text-lg" style="--i: 3">
      <AnnualRecapVoice :text="recapQuizTrait(quiz)" />
    </p>
  </AnnualRecapPanel>
</template>
