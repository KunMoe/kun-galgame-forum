<script setup lang="ts">
import { watchDebounced } from '@vueuse/core'
import { settle } from '#shared/utils/api/problem'
import type { UserSearchHit } from '#shared/utils/api/schemas'

definePageMeta({
  middleware: 'permission',
  permissions: ['user.purge_content']
})

useKunDisableSeo('用户管理')

const oauthUsersAdminURL = computed(
  () => `${useRuntimeConfig().public.oauthAdminUrl}/users`
)

const api = useApiClient()

const searchQuery = ref('')
const users = ref<UserSearchHit[]>([])
const isSearching = ref(false)
const searched = ref('')

// The account service leaves banned accounts out of name search, and a spam
// account is banned before its content is purged: only its id still finds it.
const idQuery = computed(() => {
  const value = searchQuery.value.trim().replace(/^#/, '')
  return /^[1-9][0-9]{0,18}$/.test(value) ? value : ''
})

const handleSearch = async () => {
  const keywords = searchQuery.value.trim()
  searched.value = keywords
  if (!keywords) {
    users.value = []
    return
  }
  isSearching.value = true
  const result = await settle(
    api.GET('/search/users', {
      params: { query: { q: keywords, page: 1, limit: 12 } }
    })
  )
  isSearching.value = false
  if (!result.ok) {
    reportProblem(result.problem)
    return
  }
  users.value = result.data.items
}

watchDebounced(() => searchQuery.value, handleSearch, {
  debounce: 500,
  maxWait: 1000
})

const nameHits = computed(() =>
  users.value.filter((user) => user.id !== idQuery.value)
)
const idHit = computed(
  () => users.value.find((user) => user.id === idQuery.value) ?? null
)
</script>

<template>
  <div class="space-y-6">
    <KunHeader
      name="用户管理"
      description="查找用户后，可以调整这个人的个人权限，或者一键清除 TA 在本论坛发过的所有内容（话题、回复、评论、评分、资源、工具等），主要用来清理广告号和刷屏号。只想删一两条内容的话，直接到那条内容的页面删除就好。"
    />

    <KunInfo
      color="info"
      icon="lucide:shield-alert"
      :title="`封号、解封、注销账号，请到 ${nextmoe.admin}`"
      :description="`账号本身归 ${nextmoe.account} 统一管理，在那里封号会让这个账号在所有 NextMoe 站点都无法使用。这个页面只管账号在本论坛留下的内容。清理广告号的顺序是：先去封号，再回来按用户 ID 找到 TA、清除内容。`"
    >
      <KunButton
        :href="oauthUsersAdminURL"
        target="_blank"
        size="sm"
        color="info"
        class-name="mt-2"
      >
        <KunIcon name="lucide:external-link" />
        打开 {{ nextmoe.admin }}
      </KunButton>
    </KunInfo>

    <KunInput
      v-model="searchQuery"
      type="text"
      placeholder="输入用户名或用户 ID"
      aria-label="搜索用户"
    />

    <div class="flex flex-col gap-3">
      <AdminUserCard
        v-if="idQuery"
        :key="`id-${idQuery}`"
        :user-id="idQuery"
        :user="idHit"
      />
      <AdminUserCard
        v-for="user in nameHits"
        :key="user.id"
        :user-id="user.id"
        :user="user"
      />
    </div>

    <KunLoading v-if="isSearching" />
    <KunNull
      v-else-if="searched && !users.length && !idQuery"
      description="没有找到这个用户名。被封禁或已注销的账号搜不到名字，请改用用户 ID 查找"
    />
  </div>
</template>
