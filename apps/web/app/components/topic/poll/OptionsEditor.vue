<script setup lang="ts">
import { useSortable } from '@vueuse/integrations/useSortable'
import { pollFormOption } from '~/composables/topic/pendingMiniApps'
import type { PollFormOption } from './types'

const props = defineProps<{
  voteCounts: ReadonlyMap<string, number>
  canRelabelVoted: boolean
}>()

const options = defineModel<PollFormOption[]>({ required: true })

const listEl = useTemplateRef<HTMLElement>('listEl')
useSortable(listEl, options, {
  animation: 150,
  handle: '.poll-option-handle',
  watchElement: true
})

const votesOf = (option: PollFormOption) =>
  option.id ? (props.voteCounts.get(option.id) ?? 0) : 0

const isLabelLocked = (option: PollFormOption) =>
  !props.canRelabelVoted && votesOf(option) > 0

const addOption = () => {
  if (options.value.length >= 20) {
    useMessage('最多添加20个选项', 'warn')
    return
  }
  options.value = [...options.value, pollFormOption()]
}

const removeOption = async (option: PollFormOption) => {
  if (options.value.length <= 2) {
    useMessage('至少需要2个选项', 'warn')
    return
  }
  const votes = votesOf(option)
  if (votes > 0) {
    const confirmed = await useComponentMessageStore().alert(
      `确定删除选项「${option.text}」吗？`,
      `这个选项已有 ${votes} 票, 保存后这些票会一并作废, 无法恢复`
    )
    if (!confirmed) {
      return
    }
  }
  options.value = options.value.filter((item) => item.key !== option.key)
}
</script>

<template>
  <div>
    <label class="mb-1 block text-sm font-medium">选项设置</label>
    <p class="text-default-500 mb-2 text-xs">拖动左侧的手柄可以调整选项顺序</p>

    <div ref="listEl" class="flex flex-col gap-2">
      <div
        v-for="(option, index) in options"
        :key="option.key"
        class="flex items-start gap-2"
      >
        <span
          class="poll-option-handle text-default-400 hover:text-default-700 flex h-10 shrink-0 cursor-grab touch-none items-center active:cursor-grabbing"
          aria-label="拖动调整顺序"
        >
          <KunIcon name="lucide:grip-vertical" />
        </span>
        <KunInput
          v-model="option.text"
          :placeholder="`选项 ${index + 1}`"
          :disabled="isLabelLocked(option)"
          :helper-text="
            isLabelLocked(option)
              ? '已有投票的选项不能改名, 只能删除; 如需更正请联系管理员'
              : ''
          "
          class-name="flex-grow"
        >
          <template v-if="votesOf(option)" #suffix>
            <span class="text-default-500 text-xs whitespace-nowrap">
              {{ votesOf(option) }} 票
            </span>
          </template>
        </KunInput>
        <KunButton
          variant="light"
          color="danger"
          :is-icon-only="true"
          aria-label="删除选项"
          @click="removeOption(option)"
        >
          <KunIcon name="lucide:trash-2" />
        </KunButton>
      </div>
    </div>

    <KunButton variant="light" size="sm" class-name="mt-2" @click="addOption">
      <KunIcon name="lucide:plus" class="mr-1" />
      增加选项
    </KunButton>
  </div>
</template>
