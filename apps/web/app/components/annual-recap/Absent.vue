<script setup lang="ts">
import { absentLine, lostLine, signInLine } from '~/constants/annualRecapLines'

const props = defineProps<{ name: 'absent' | 'sign-in' | 'lost' }>()

const page = computed(() =>
  props.name === 'sign-in'
    ? ({
        speaker: 'ren',
        backdrop: 'sites',
        figure: 'sites',
        figureAlt: '莲单手叉腰，用大拇指指向身后的门',
        figureClass: '',
        side: 'right',
        line: signInLine()
      } as const)
    : ({
        speaker: 'kun',
        backdrop: 'absent',
        figure: 'absent',
        figureAlt: '鲲鼓着脸，把一本空白的相册举到面前',
        figureClass: 'md:left-[-3vw] lg:left-[0vw]',
        side: 'left',
        line: props.name === 'absent' ? absentLine() : lostLine()
      } as const)
)

provide(RECAP_STAGE, {
  current: ref(props.name),
  leaving: ref(null),
  hasMoved: ref(false),
  isOwner: true,
  music: { isOn: ref(false), toggle: () => undefined },
  next: () => undefined
})

useHead({
  htmlAttrs: { style: 'scrollbar-gutter: auto; overflow: hidden' }
})
</script>

<template>
  <main class="fixed inset-0 z-30 overflow-hidden bg-slate-800">
    <AnnualRecapScene
      :key="name"
      :name="name"
      :speaker="page.speaker"
      :backdrop="page.backdrop"
      :figure="page.figure"
      :figure-alt="page.figureAlt"
      :figure-class="page.figureClass"
      :side="page.side"
      :line="page.line"
      is-tall
      is-last
    >
      <slot />
    </AnnualRecapScene>
  </main>
</template>

<style src="./recap.css"></style>
