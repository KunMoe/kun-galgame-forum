<script setup lang="ts">
import type { ChatPollDraft } from '#shared/types/chat'
import {
  KUN_CHAT_POLL_OPTION_LIMIT,
  KUN_CHAT_POLL_OPTIONS,
  KUN_CHAT_POLL_QUESTION_LIMIT
} from '~/constants/chatGroup'

const open = defineModel<boolean>({ default: false })
const emit = defineEmits<{ send: [question: string, poll: ChatPollDraft] }>()

const question = ref('')
const options = ref<string[]>(['', ''])
const multiple = ref(false)
const anonymous = ref(false)

watch(open, (v) => {
  if (v) {
    question.value = ''
    options.value = ['', '']
    multiple.value = false
    anonymous.value = false
  }
})

const filled = computed(() =>
  options.value.map((o) => o.trim()).filter((o) => o)
)
const ready = computed(
  () =>
    !!question.value.trim() &&
    filled.value.length >= 2 &&
    new Set(filled.value).size === filled.value.length
)
const remove = (i: number) =>
  (options.value = options.value.filter((_, at) => at !== i))

const submit = () => {
  emit('send', question.value.trim(), {
    options: filled.value,
    multiple: multiple.value,
    anonymous: anonymous.value
  })
  open.value = false
}
</script>

<template>
  <KunModal v-model="open" title="发起投票" inner-class-name="w-full max-w-md">
    <form class="flex flex-col gap-4" @submit.prevent="submit">
      <KunInput
        v-model="question"
        label="问题"
        :maxlength="KUN_CHAT_POLL_QUESTION_LIMIT"
      />
      <div class="flex flex-col gap-2">
        <div v-for="(_, i) in options" :key="i" class="flex items-center gap-2">
          <KunInput
            v-model="options[i]"
            class-name="flex-1"
            :placeholder="`选项 ${i + 1}`"
            :aria-label="`选项 ${i + 1}`"
            :maxlength="KUN_CHAT_POLL_OPTION_LIMIT"
          />
          <KunButton
            v-if="options.length > 2"
            :is-icon-only="true"
            variant="light"
            size="sm"
            :aria-label="`删除选项 ${i + 1}`"
            @click="remove(i)"
          >
            <KunIcon name="lucide:x" class="size-4" />
          </KunButton>
        </div>
        <KunButton
          v-if="options.length < KUN_CHAT_POLL_OPTIONS"
          variant="light"
          size="sm"
          class-name="self-start"
          @click="options.push('')"
        >
          <KunIcon name="lucide:plus" class="mr-1 size-4" />
          添加选项
        </KunButton>
      </div>
      <KunSwitch v-model="multiple" color="primary" label="可以选多个" />
      <KunSwitch
        v-model="anonymous"
        color="primary"
        label="匿名投票"
        description="谁都看不到别人选了什么"
      />
      <div class="flex justify-end gap-2">
        <KunButton variant="light" @click="open = false">取消</KunButton>
        <KunButton color="primary" type="submit" :disabled="!ready">
          发送
        </KunButton>
      </div>
    </form>
  </KunModal>
</template>
