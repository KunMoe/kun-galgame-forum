<script setup lang="ts">
import { useTopicEditorStore } from '~/composables/topic/useTopicEditorStore'

const { section } = useTopicEditorStore()
const { moemoepoint } = usePersistUserStore()
const { sectionOf } = useTopicSections()

const chosen = computed(() => sectionOf(section.value[0]))
const cost = computed(() => -(chosen.value?.moemoepoint_on_create ?? 0))

const toneClass = {
  warning: {
    box: 'bg-warning-50 border-warning-400',
    title: 'text-warning-800'
  },
  primary: {
    box: 'bg-primary-50 border-primary-400',
    title: 'text-primary-800'
  }
}

const notices = computed(() => [
  {
    show: chosen.value?.section === 'resource-seeking',
    tone: 'warning' as const,
    title: '寻求 Galgame 资源须知',
    content: [
      `<b class="text-danger-600">1. 发布寻求 Galgame 资源类话题需要消耗 ${cost.value} 萌萌点</b>, 您现在拥有 ${moemoepoint} 萌萌点`,
      '2. 请先使用论坛搜索、搜索引擎（搜索日文原名）进行检索',
      '3. 请阅读<a href="/topic/1223" target="_blank" class="font-semibold text-blue-500 hover:underline">此话题</a>中提到的资源站列表',
      '4. 完成上述步骤仍未找到，我们很乐意帮助您。否则，话题可能会被删除',
      '5. 恶意发布错误的话题分区, 将会被处罚'
    ]
  },
  {
    show: chosen.value?.section === 'tech-help',
    tone: 'warning' as const,
    title: '技术求助须知',
    content: [
      `<b class="text-danger-600">1. 发布技术求助话题需要消耗 ${cost.value} 萌萌点</b>, 您现在拥有 ${moemoepoint} 萌萌点`,
      '2. 如果您在正文里写清运行环境、完整的报错内容或截图, 以及已经尝试过的方法, 这就是一个有价值的提问, 会被归入「游戏运行」或「开发技术」, 不消耗萌萌点。可以关闭窗口补充正文后再发布',
      '3. 请阅读<a href="/topic/1483" target="_blank" class="font-semibold text-blue-500 hover:underline">此话题</a>，清晰地描述您的问题、已做的尝试和结果',
      '4. 问题描述越清晰, 越容易得到帮助。若模糊不清，话题可能会被删除',
      '5. 恶意发布错误的话题分区, 将会被处罚'
    ]
  },
  {
    show: chosen.value?.section === 'galgame-porting',
    tone: 'primary' as const,
    title: '发布 Galgame 移植须知',
    content: [
      '1. 移植后的游戏本体可以上传到友站 <a href="https://www.letmoe.com/" target="_blank" rel="noopener" class="font-semibold text-blue-500 hover:underline">LetMoe·一起萌</a> 的对应作品页, 上传后鲲 Galgame 论坛的作品页就会显示直链下载',
      '2. 请在标题写明作品名与目标平台 (安卓 / iOS / Mac / Linux / 网页等), 正文说明移植方式、对应的原版与汉化版本、已知问题与反馈渠道',
      '3. 寻找或请求移植版请发到「寻求资源」, 运行移植版遇到的问题请发到「游戏运行」'
    ]
  }
])
</script>

<template>
  <template v-for="(notice, index) in notices" :key="index">
    <div
      v-if="notice.show"
      :class="cn('rounded-r-lg border-l-4 p-4', toneClass[notice.tone].box)"
    >
      <h4 :class="cn('mb-2 font-bold', toneClass[notice.tone].title)">
        {{ notice.title }}
      </h4>
      <p
        class="text-sm"
        v-for="(line, i) in notice.content"
        :key="i"
        v-html="line"
      ></p>
    </div>
  </template>
</template>
