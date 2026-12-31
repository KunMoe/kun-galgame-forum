<script setup lang="ts">
import type { AnnualRecap } from '#shared/utils/api/schemas'
import { quizLine } from '~/constants/annualRecapLines'

const props = defineProps<{ quiz: NonNullable<AnnualRecap['quiz_answers']> }>()

const rate = computed(() =>
  Math.round((props.quiz.correct_count / props.quiz.answer_count) * 100)
)
</script>

<template>
  <AnnualRecapScene
    name="quiz"
    speaker="ren"
    figure="quiz"
    figure-alt="莲两手各举着圈和叉的牌子，耸了耸肩"
    :line="quizLine(quiz)"
    side="right"
  >
    <AnnualRecapBig label="今年答了" :value="quiz.answer_count" unit="道题" />
    <dl class="recap-rise grid grid-cols-2 gap-2.5 md:gap-3" style="--i: 2">
      <AnnualRecapStat label="答对" :value="quiz.correct_count" />
      <AnnualRecapStat label="正确率 %" :value="rate" />
    </dl>
  </AnnualRecapScene>
</template>
