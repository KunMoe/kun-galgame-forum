<script setup lang="ts">
import { isMissingProblem } from '#shared/utils/api/problem'
import type { AnnualRecap } from '#shared/utils/api/schemas'
import { ANNUAL_RECAP_PERSONA } from '~/constants/annualRecap'

definePageMeta({
  layout: false,
  colorMode: 'light',
  validate: (route) => /^[1-9]\d{0,9}$/.test(String(route.params.id ?? ''))
})

const route = useRoute()
const id = computed(() => (route.params as { id: string }).id)

const { data, problem, refresh } = await useKunApi<AnnualRecap>(
  () => `annual-recap-shared:${id.value}`,
  (api, { signal }) =>
    api.GET('/annual-recaps/{user_id}', {
      params: { path: { user_id: id.value } },
      signal
    }),
  { critical: true }
)
useKunNotFound(
  () => isMissingProblem(problem.value),
  '这份年终总结不存在，或者已经不公开了'
)

const now = useState('annual-recap-now', () => Date.now())
const seo = computed(() => data.value && recapSeo(data.value, now.value))
const facts = computed(() =>
  data.value ? recapFacts(data.value, now.value) : []
)

useKunSeoMeta(() => ({
  title: seo.value?.title ?? '年终总结',
  description: seo.value?.description,
  ogType: 'profile',
  // The picture with the owner's own numbers, or the one drawn for their persona
  // where the renderer is off.
  ogCard: data.value
    ? { kind: 'annual-recap', id: Number(id.value) }
    : undefined,
  ogImage: seo.value?.ogImage,
  ogImageSize: seo.value?.ogImageSize,
  noindex: !data.value
}))
useRecapPreview(
  () => seo.value?.title,
  useRuntimeConfig().public.ogCardEnabled ? 'image/webp' : 'image/jpeg'
)

useSchemaOrg([
  defineWebPage({
    '@type': 'ProfilePage',
    name: () => seo.value?.title,
    description: () => seo.value?.description,
    image: () => seo.value?.ogImage,
    mainEntity: {
      '@type': 'Person',
      name: () => data.value?.owner.name,
      url: `${kungal.domain.main}/user/${id.value}`
    }
  })
])
</script>

<template>
  <div>
    <!-- The pages turn, so at most two of them are ever in the document. -->
    <section v-if="data" class="sr-only">
      <h2>{{ data.owner.name }} 的 {{ data.year }} 年</h2>
      <ul>
        <li>称号：{{ ANNUAL_RECAP_PERSONA[data.persona].title }}</li>
        <li>
          Galgame 指数：{{ data.galgame_index.index_score }}，第
          {{ data.galgame_index.ranking }} 名
        </li>
        <li v-for="fact in facts" :key="fact">{{ fact }}</li>
        <li v-if="data.games?.favorite_tags.length">
          偏爱的标签：{{
            data.games.favorite_tags.map((tag) => tag.tag_name).join('、')
          }}
        </li>
      </ul>
      <NuxtLink :to="`/user/${id}`">{{ data.owner.name }} 的主页</NuxtLink>
    </section>
    <AnnualRecapStory
      v-if="data"
      :recap="data"
      :is-owner="false"
      :place-key="`share-${id}`"
    />
    <AnnualRecapAbsent v-else-if="problem" name="lost">
      <div class="flex flex-wrap gap-3">
        <KunButton size="lg" @click="() => refresh()">再翻一次</KunButton>
        <KunButton size="lg" color="default" href="/">回论坛</KunButton>
      </div>
    </AnnualRecapAbsent>
    <div v-else class="flex min-h-dvh items-center justify-center">
      <KunLoading />
    </div>
  </div>
</template>
