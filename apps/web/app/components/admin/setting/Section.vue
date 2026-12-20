<script setup lang="ts">
import type { ClientProblem } from '#shared/utils/api/problem'
import { problemMessage } from '#shared/utils/api/message'

defineProps<{
  title: string
  description: string
  problem: ClientProblem | null
  pending: boolean
  isReady: boolean
  isSaving: boolean
  isDirty: boolean
}>()

const emit = defineEmits<{ save: []; reset: [] }>()
</script>

<template>
  <KunCard
    :is-hoverable="false"
    :is-transparent="false"
    content-class="space-y-5"
  >
    <div>
      <h2 class="text-lg font-semibold">{{ title }}</h2>
      <p class="text-default-500 text-sm">{{ description }}</p>
    </div>

    <KunNull v-if="problem" :description="problemMessage(problem)" />
    <template v-else-if="isReady">
      <slot />
      <div class="flex items-center justify-end gap-2">
        <span v-if="isDirty" class="text-warning-600 mr-auto text-sm">
          有修改还没保存
        </span>
        <KunButton
          v-if="isDirty"
          variant="light"
          color="default"
          :disabled="isSaving"
          @click="emit('reset')"
        >
          撤销修改
        </KunButton>
        <KunButton
          :loading="isSaving"
          :disabled="!isDirty || isSaving"
          @click="emit('save')"
        >
          保存
        </KunButton>
      </div>
    </template>
    <div v-else-if="pending" class="grid gap-4 sm:grid-cols-2">
      <KunSkeleton v-for="n in 2" :key="n" height="3.5rem" rounded="lg" />
    </div>
  </KunCard>
</template>
