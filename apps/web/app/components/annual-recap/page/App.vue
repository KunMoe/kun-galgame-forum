<script setup lang="ts">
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
  <AnnualRecapPanel
    name="app"
    tone="primary"
    mascot="app"
    mascot-alt="鲲抱着一台大手机，小鲸鱼趴在手机上"
  >
    <p class="recap-rise text-lg" style="--i: 1">明年，隆重推出</p>
    <h2
      class="recap-rise text-primary-700 text-4xl font-bold sm:text-6xl"
      style="--i: 2"
    >
      kungal App
    </h2>
    <p
      class="recap-rise text-default-900 text-xl font-bold sm:text-2xl"
      style="--i: 3"
    >
      <AnnualRecapVoice text="{u}的第一个 Galgame App" />
    </p>
    <ul class="space-y-2 text-left">
      <li
        v-for="(feature, i) in features"
        :key="feature.icon"
        class="recap-rise flex items-center gap-3 rounded-2xl bg-white/60 px-4 py-3 text-wrap dark:bg-white/10"
        :style="{ '--i': i + 4 }"
      >
        <KunIcon
          :name="feature.icon"
          class="text-primary-600 size-6 shrink-0"
        />
        {{ feature.text }}
      </li>
    </ul>
    <div class="recap-rise" style="--i: 7">
      <KunButton href="/app" variant="flat">
        <KunIcon name="lucide:arrow-right" />
        去 App 页面看看
      </KunButton>
    </div>
  </AnnualRecapPanel>
</template>
