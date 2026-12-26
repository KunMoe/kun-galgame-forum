<script setup lang="ts">
import type { AnnualRecap } from '#shared/utils/api/schemas'

const props = defineProps<{ recap: AnnualRecap }>()

const missing = computed(() =>
  [
    {
      key: 'moyu',
      visited: props.recap.sites.has_visited_moyu,
      name: '鲲 Galgame 补丁',
      kind: '附属站',
      description: '汉化补丁、AI 翻译补丁和各种修正补丁都在这里。',
      href: 'https://www.moyu.moe/',
      icon: 'lucide:puzzle'
    },
    {
      key: 'letmoe',
      visited: props.recap.sites.has_visited_letmoe,
      name: 'LetMoe·一起萌',
      kind: '友站',
      description: '更多作品的资源和移植版，琥珀在门口等着。',
      href: 'https://www.letmoe.com/',
      icon: 'lucide:store'
    }
  ].filter((site) => !site.visited)
)

const mascot = computed(() =>
  missing.value.some((site) => site.key === 'moyu')
    ? { image: 'moyu', alt: '莲举着指路牌' }
    : { image: 'letmoe', alt: '琥珀在小摊前张开袖子欢迎' }
)

const names = computed(() =>
  missing.value
    .map((site) => (site.key === 'moyu' ? 'moyu' : 'LetMoe'))
    .join(' 和 ')
)
</script>

<template>
  <AnnualRecapPanel
    name="sites"
    tone="success"
    :mascot="mascot.image"
    :mascot-alt="mascot.alt"
    reverse
  >
    <h2
      class="recap-rise text-default-900 text-2xl leading-snug font-bold sm:text-4xl"
      style="--i: 1"
    >
      <AnnualRecapVoice text="今年{u}登录过 kungal，" />
      <span class="block">却没有登录过 {{ names }}！</span>
    </h2>
    <p class="recap-rise text-lg" style="--i: 2">
      <AnnualRecapVoice
        text="同一个账号就能登录，{u}要去看看我们的附属站和友站吗？"
      />
    </p>
    <ul class="space-y-3">
      <li
        v-for="(site, i) in missing"
        :key="site.key"
        class="recap-rise"
        :style="{ '--i': i + 3 }"
      >
        <KunLink
          :to="site.href"
          target="_blank"
          rel="noopener"
          color="default"
          underline="none"
          class-name="bg-white/60 hover:bg-white/90 dark:bg-white/10 dark:hover:bg-white/20 flex items-center gap-4 rounded-2xl p-4 text-left transition-colors"
        >
          <KunIcon :name="site.icon" class="text-success-600 size-8 shrink-0" />
          <span class="min-w-0 flex-1">
            <span class="text-default-900 flex items-center gap-2 font-bold">
              {{ site.name }}
              <KunChip size="sm" color="success">{{ site.kind }}</KunChip>
            </span>
            <span class="text-default-600 block text-sm">
              {{ site.description }}
            </span>
          </span>
          <KunIcon
            name="lucide:arrow-up-right"
            class="text-default-500 size-5 shrink-0"
          />
        </KunLink>
      </li>
    </ul>
  </AnnualRecapPanel>
</template>
