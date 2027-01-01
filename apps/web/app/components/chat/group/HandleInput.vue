<script setup lang="ts">
import { KUN_CHAT_HANDLE_LIMIT } from '~/constants/chatGroup'

defineProps<{ disabled?: boolean }>()
const handle = defineModel<string>({ default: '' })

const wrong = computed(
  () => !!handle.value.trim() && !isChatHandle(handle.value.trim())
)
</script>

<template>
  <KunInput
    v-model="handle"
    label="群链接（可选）"
    placeholder="例如 my_group"
    autocomplete="off"
    :maxlength="KUN_CHAT_HANDLE_LIMIT"
    :disabled="disabled"
    :error="
      wrong ? '要 3 到 32 个字符，用字母、数字和下划线，并以字母开头' : ''
    "
    :description="
      handle.trim()
        ? chatGroupUrl(handle.trim().toLowerCase())
        : '设置后可以用一个好记的链接分享这个群'
    "
  />
</template>
