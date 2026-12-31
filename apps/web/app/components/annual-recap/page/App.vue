<script setup lang="ts">
import { appLine } from '~/constants/annualRecapLines'

const features = [
  { icon: 'lucide:smartphone', text: 'Android、iOS、Windows、Linux 都能用' },
  { icon: 'lucide:library', text: '查作品、看资料、找资源，走到哪里都方便' },
  {
    icon: 'lucide:messages-square',
    text: '看话题、回帖、收通知，不用再守着浏览器'
  }
]
</script>

<template>
  <AnnualRecapScene
    name="app"
    speaker="kun"
    figure="app"
    figure-alt="鲲举着手机眨眼，食指放在嘴前"
    :line="appLine()"
    is-tall
  >
    <p
      class="recap-rise recap-tag -rotate-1 self-start md:text-lg"
      style="--i: 0"
    >
      明年，隆重推出
    </p>
    <p
      class="recap-rise recap-display recap-sticker text-5xl leading-tight whitespace-nowrap sm:text-6xl xl:text-7xl"
      style="--i: 1"
    >
      kungal App
    </p>
    <p
      class="recap-rise recap-note rotate-1 self-start text-xl font-bold md:text-3xl"
      style="--i: 2"
    >
      <AnnualRecapVoice text="{u}的第一个 Galgame App" />
    </p>
    <ul
      class="recap-rise recap-card space-y-2 px-4 pt-3 pb-5 text-sm md:space-y-2.5 md:text-lg"
      style="--i: 3"
    >
      <li
        v-for="feature in features"
        :key="feature.icon"
        class="flex items-center gap-3"
      >
        <KunIcon
          :name="feature.icon"
          class="size-5 shrink-0 text-(--recap-accent) md:size-6"
        />
        {{ feature.text }}
      </li>
    </ul>
  </AnnualRecapScene>
</template>
