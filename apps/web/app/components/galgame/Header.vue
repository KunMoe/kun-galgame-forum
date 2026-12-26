<script setup lang="ts">
import {
  GALGAME_RESOURCE_TYPE_ICON_MAP,
  GALGAME_RESOURCE_PLATFORM_ICON_MAP
} from '~/constants/galgameResource'
import {
  KUN_GALGAME_CONTENT_LIMIT_MAP,
  KUN_USER_TEXT_CHIP_CLASS
} from '~/constants/galgame'
import { settle } from '#shared/utils/api/problem'
import { RESOURCE_PUBLISH_BAN } from '~/composables/galgame/resourcePublishBan'
import type { Work } from '#shared/utils/api/schemas'
import type { GalgameRatingCardOnGalgamePage } from '~~/shared/types/galgame-rating'
import {
  resourceLanguageLabel,
  resourcePlatformLabel,
  resourceTypeLabel
} from '~~/shared/utils/galgameResourceVocab'

const { workEditUrl } = useNextmoeEditor()

const props = defineProps<{
  galgame: Work
  ratings: GalgameRatingCardOnGalgamePage[]
}>()

const { isBlurred } = useContentStance()
const namesOf = useCatalogName()
const names = computed(() => namesOf(props.galgame))

const emits = defineEmits<{
  onRatingCreated: []
}>()

const { id } = usePersistUserStore()
const api = useApiClient()
const canBanResourcePublish = computed(
  () => props.galgame.viewer?.can_ban_resource_publish ?? false
)

const resourcePublishBan = inject(
  RESOURCE_PUBLISH_BAN,
  ref({ banned: false, reason: null })
)
const isBanModalOpen = ref(false)
const banning = ref(false)
const workId = computed(() => Number(props.galgame.id))
const creatorId = computed(() =>
  props.galgame.creator ? Number(props.galgame.creator.id) : 0
)
const isOwnWork = computed(() => !!id && creatorId.value === id)
const onResourceBanSaved = (reason: string | null) => {
  resourcePublishBan.value = { banned: true, reason }
}
const liftResourceBan = async () => {
  if (banning.value) {
    return
  }
  const ok = await useComponentMessageStore().alert(
    '解除资源发布禁止',
    '解除后，用户将可以重新在本游戏下发布下载资源，下架原因也会一并清除。'
  )
  if (!ok) {
    return
  }
  banning.value = true
  const result = await settle(
    api.DELETE('/works/{work_id}/resource-publish-ban', {
      params: { path: { work_id: props.galgame.id } }
    })
  )
  banning.value = false
  if (!result.ok) {
    reportProblem(result.problem)
    return
  }
  resourcePublishBan.value = {
    banned: result.data.is_resource_publish_banned,
    reason: result.data.resource_publish_ban_reason
  }
  useMessage('已解除禁止', 'success')
}

const canReviewClaims = useCan('galgame.claim.review')
const { move: moveSubmission } = useWorkSubmission()
const hiding = ref(false)
const hideWork = async () => {
  const ok = await useComponentMessageStore().alert(
    `封禁《${names.value.name}》?`,
    '封禁后该条目对所有人不可见, 之后可在 Galgame 审核页的「已封禁」中解封。'
  )
  if (!ok) {
    return
  }
  hiding.value = true
  const result = await moveSubmission(props.galgame.id, 'hidden')
  hiding.value = false
  if (!result.ok) {
    if (result.problem.status === 404) {
      useMessage('该条目没有本站的投稿记录, 无法在这里封禁', 'warn')
      return
    }
    reportProblem(result.problem)
    return
  }
  useMessage('已封禁, 可在 Galgame 审核页的「已封禁」中解封', 'success')
}

const galgameAliasArray = computed(() => {
  const extra = names.value.original
  const aliases = props.galgame.aliases
  return extra && !aliases.includes(extra) ? [extra, ...aliases] : aliases
})

const vndbId = computed(
  () =>
    props.galgame.external_refs.find(
      (r) => r.site === 'vndb' && /^v\d+$/.test(r.external_id)
    )?.external_id
)

const isRecordOpen = ref(false)
const openRecord = () => {
  if (!id) {
    useAuthModal().open()
    return
  }
  isRecordOpen.value = true
}

const isRatingDetailOpen = ref(false)
const ratingDetailSource = ref('')
const openRatingDetail = (source: string) => {
  ratingDetailSource.value = source
  isRatingDetailOpen.value = true
}

defineExpose({ openRatingDetail })

const coversOpen = ref(false)
const hasMoreCovers = computed(() => props.galgame.covers.length > 1)

const favoriteCount = ref(props.galgame.favorite_count)

watch(
  () => props.galgame.favorite_count,
  (value) => (favoriteCount.value = value)
)

const favoritePickerOpen = ref(false)
const {
  isFavorited: favoritedOf,
  setFavorited,
  ensureLoaded
} = useMyGalgameInteractions()
const isFavorited = computed(() => favoritedOf(workId.value))
onMounted(() => ensureLoaded([workId.value]))

const openFavoritePicker = () => {
  if (!id) {
    useAuthModal().open()
    return
  }
  favoritePickerOpen.value = true
}

const onFavoriteSaved = (payload: { favorited: boolean }) => {
  if (isFavorited.value !== null && isFavorited.value !== payload.favorited) {
    favoriteCount.value += payload.favorited ? 1 : -1
  }
  setFavorited(workId.value, payload.favorited)
}

const nsfwKey = computed(() => (props.galgame.is_nsfw ? 'nsfw' : 'sfw'))
const cover = computed(
  () => props.galgame.cover ?? props.galgame.covers[0]?.image ?? null
)
const failedCoverUrl = ref('')
const coverUrl = computed(() =>
  cover.value && cover.value.url !== failedCoverUrl.value ? cover.value.url : ''
)
</script>

<template>
  <KunCard
    :is-hoverable="false"
    :is-transparent="false"
    content-class="grid grid-cols-[7rem_1fr] items-start gap-3 md:grid-cols-[220px_1fr]"
  >
    <div
      class="relative col-start-1 row-start-1 aspect-[5/7] w-full self-start overflow-hidden rounded-lg md:row-end-3"
    >
      <KunNsfwMask
        v-if="coverUrl"
        :active="isBlurred && galgame.is_nsfw"
        class-name="h-full"
        label="成人向封面已模糊"
      >
        <KunLightboxGallery>
          <KunLightboxGalleryItem
            :src="coverUrl"
            :alt="names.name"
            :wrap="false"
            v-slot="{ open }"
          >
            <KunImage
              class="size-full cursor-zoom-in object-cover"
              :src="coverUrl"
              loading="eager"
              fetchpriority="high"
              :thumbhash="cover?.thumbhash ?? undefined"
              :alt="names.name"
              @click="open"
              @error="failedCoverUrl = coverUrl"
            />
          </KunLightboxGalleryItem>
        </KunLightboxGallery>
      </KunNsfwMask>
      <KunImage
        v-else
        src="/galgame-no-cover.webp"
        :alt="names.name"
        object-fit="contain"
        class-name="bg-default-100 size-full"
      />

      <div class="absolute top-2 right-2 z-10" @click.stop>
        <KunTooltip text="收藏">
          <span class="flex">
            <KunReaction
              :model-value="!!isFavorited"
              :disabled="isFavorited === null"
              :toggle="false"
              size="sm"
              icon="lucide:heart"
              color="danger"
              label="收藏"
              class="bg-content1/90 py-1.5 shadow-sm backdrop-blur"
              :class="!isFavorited && 'text-default-700'"
              @click.stop="openFavoritePicker"
            />
          </span>
        </KunTooltip>
      </div>

      <KunChip
        variant="solid"
        class="absolute top-2 left-2"
        :color="galgame.is_nsfw ? 'danger' : 'success'"
      >
        <KunTooltip
          position="right"
          :text="KUN_GALGAME_CONTENT_LIMIT_MAP[nsfwKey]"
        >
          {{ nsfwKey.toLocaleUpperCase() }}
        </KunTooltip>
      </KunChip>

      <button
        v-if="hasMoreCovers"
        type="button"
        class="bg-background/80 hover:bg-background shadow-kun-sm absolute right-2 bottom-2 z-10 inline-flex items-center gap-1.5 rounded-lg px-2 py-1.5 text-xs font-medium backdrop-blur transition-colors md:px-2.5"
        @click="coversOpen = true"
      >
        <KunIcon name="lucide:images" class="size-4" />
        <span class="hidden md:inline">查看所有封面</span>
      </button>
      <GalgameCovers
        v-model="coversOpen"
        :work-id="workId"
        :covers="galgame.covers"
        :is-nsfw="galgame.is_nsfw"
      />
    </div>

    <div class="col-start-2 row-start-1 flex min-w-0 flex-col gap-3">
      <div class="flex flex-wrap items-center gap-2">
        <h1 class="text-2xl md:text-3xl">
          {{ names.name }}
        </h1>
        <GalgameHeaderAiUse :tags="galgame.tags" />
      </div>

      <KunScrollShadow
        axis="vertical"
        shadow-size="2rem"
        class-name="max-h-[100px]"
      >
        <div class="flex flex-wrap gap-2">
          <template v-for="(alias, index) in galgameAliasArray" :key="index">
            <KunChip v-if="alias" :class-name="KUN_USER_TEXT_CHIP_CLASS">{{
              alias
            }}</KunChip>
          </template>
        </div>
      </KunScrollShadow>
    </div>

    <div class="col-start-1 col-end-3 row-start-2 min-w-0 md:col-start-2">
      <div class="space-y-3">
        <KunDivider />

        <div class="space-y-1 space-x-1">
          <KunChip
            v-for="(t, index) in galgame.resource_types"
            :key="index"
            color="primary"
          >
            <KunIcon :name="GALGAME_RESOURCE_TYPE_ICON_MAP[t]" />
            {{ resourceTypeLabel(t) }}
          </KunChip>

          <KunChip
            v-for="(lang, index) in galgame.resource_languages"
            :key="index"
            color="secondary"
          >
            <KunIcon class="icon" name="lucide:globe" />
            {{ resourceLanguageLabel(lang) }}
          </KunChip>

          <KunChip
            v-for="(platform, index) in galgame.resource_platforms"
            :key="index"
            color="success"
          >
            <KunIcon
              class="icon"
              :name="GALGAME_RESOURCE_PLATFORM_ICON_MAP[platform]"
            />
            {{ resourcePlatformLabel(platform) }}
          </KunChip>
        </div>

        <GalgameHeaderRatingStrip
          :galgame="galgame"
          @open-rating="openRecord"
          @open-detail="openRatingDetail"
        />

        <GalgameHeaderRatingModal
          v-model="isRatingDetailOpen"
          :galgame="galgame"
          :ratings="ratings"
          :source="ratingDetailSource"
        />

        <GalgameHeaderPlaytime :galgame="galgame" />

        <div class="flex flex-wrap items-center gap-2">
          <div class="flex items-center gap-1">
            <KunReaction
              :count="galgame.view_count"
              :toggle="false"
              icon="lucide:eye"
              label="浏览量"
              disable-animation
              class="pointer-events-none"
            />

            <GalgameLike
              :work-id="workId"
              :like-count="galgame.like_count"
              :is-liked="galgame.viewer?.has_liked ?? false"
            />

            <GalgameFavorite
              :work-id="workId"
              :favorite-count="favoriteCount"
              :is-favorited="isFavorited"
              @saved="onFavoriteSaved"
            />
          </div>

          <div class="ml-auto flex flex-wrap items-center justify-end gap-1">
            <GalgamePlayStateMark
              :work-id="workId"
              @changed="
                (_, ratingDeleted) => ratingDeleted && emits('onRatingCreated')
              "
            />

            <KunButton
              variant="shadow"
              color="primary"
              size="sm"
              @click="openRecord"
            >
              <span class="flex items-center gap-1">
                <KunIcon name="lucide:star" />评分
              </span>
            </KunButton>

            <GalgamePlayOnline :work-id="galgame.id" :vndb-id="vndbId" />

            <GalgameDlsitePurchase
              v-if="galgame.dlsite"
              :purchase-url="galgame.dlsite.purchase_url"
              :coupon-url="galgame.dlsite.coupon_url ?? undefined"
              :campaign-name="galgame.dlsite.campaign_name ?? undefined"
            />

            <KunButton
              variant="light"
              color="default"
              size="sm"
              :href="workEditUrl(galgame.id)"
              target="_blank"
            >
              <span class="flex items-center gap-1">
                <KunIcon name="lucide:file-pen-line" />编辑资料
              </span>
            </KunButton>

            <KunPopover
              v-if="!isOwnWork || canBanResourcePublish || canReviewClaims"
              position="bottom-end"
            >
              <template #trigger>
                <KunButton
                  :is-icon-only="true"
                  variant="light"
                  color="default"
                  size="sm"
                >
                  <KunIcon name="lucide:ellipsis" />
                </KunButton>
              </template>
              <div class="flex w-44 flex-col gap-1 p-2">
                <ReportButton
                  v-if="!isOwnWork"
                  menu
                  subject-kind="galgame"
                  :subject-id="galgame.id"
                  :snapshot="names.name"
                  :subject-url="`${kungal.domain.main}/galgame/${galgame.id}`"
                />
                <template v-if="canBanResourcePublish">
                  <KunButton
                    variant="light"
                    color="danger"
                    size="sm"
                    class-name="w-full justify-start gap-2"
                    @click="isBanModalOpen = true"
                  >
                    <KunIcon
                      :name="
                        resourcePublishBan.banned
                          ? 'lucide:file-pen-line'
                          : 'lucide:ban'
                      "
                    />
                    {{
                      resourcePublishBan.banned
                        ? '修改下架原因'
                        : '禁止发布资源'
                    }}
                  </KunButton>
                  <KunButton
                    v-if="resourcePublishBan.banned"
                    variant="light"
                    color="success"
                    size="sm"
                    class-name="w-full justify-start gap-2"
                    :loading="banning"
                    @click="liftResourceBan"
                  >
                    <KunIcon name="lucide:circle-check" />
                    解除资源发布禁止
                  </KunButton>
                </template>
                <KunButton
                  v-if="canReviewClaims"
                  variant="light"
                  color="danger"
                  size="sm"
                  class-name="w-full justify-start gap-2"
                  :loading="hiding"
                  @click="hideWork"
                >
                  <KunIcon name="lucide:eye-off" />
                  封禁条目
                </KunButton>
              </div>
            </KunPopover>

            <GalgameRecordModal
              v-if="id"
              v-model="isRecordOpen"
              :work-id="workId"
              :work-name="names.name"
              @saved="emits('onRatingCreated')"
            />
          </div>
        </div>
      </div>
    </div>
  </KunCard>

  <GalgameCollectionPickerModal
    v-model="favoritePickerOpen"
    :work-id="workId"
    @saved="onFavoriteSaved"
  />

  <GalgameResourceBanModal
    v-if="canBanResourcePublish"
    v-model="isBanModalOpen"
    :work-id="galgame.id"
    :work-name="names.name"
    :banned="resourcePublishBan.banned"
    :reason="resourcePublishBan.reason"
    @saved="onResourceBanSaved"
  />
</template>
