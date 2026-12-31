<script setup lang="ts">
import { recapTextParts } from '~/constants/annualRecap'

const props = defineProps<{ text: string }>()

const seed = useRecapSeed()
const parts = computed(() => recapTextParts(props.text, seed.value))
</script>

<template>
  <span>
    <template v-for="(part, i) in parts" :key="i">
      <span
        v-if="part.isAddress"
        class="font-bold text-(--recap-accent,#1d7be8)"
        v-text="part.text"
      />
      <template v-else>{{ part.text }}</template>
    </template>
  </span>
</template>
