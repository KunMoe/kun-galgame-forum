<script setup lang="ts">
import type { Notification } from '#shared/utils/api/schemas'
import { settle } from '#shared/utils/api/problem'
import { markdownToText } from '#shared/utils/markdownToText'
import { toKunUser, deletedUserName } from '~/utils/userRef'
import { getMessageI18n } from '../utils/getMessageI18n'

const props = defineProps<{
  notification: Notification
}>()

const emit = defineEmits<{
  deleted: []
}>()

const api = useApiClient()

const actorName = computed(
  () => props.notification.actor.name ?? deletedUserName
)
const systemVoicedTypes = new Set<Notification['notification_type']>([
  'system_notice',
  'lottery_prizes_returned',
  'resource_removed'
])
const isSystemNotice = computed(() =>
  systemVoicedTypes.has(props.notification.notification_type)
)
const isRecapNotice = computed(() =>
  props.notification.path.startsWith('/annual-recap/')
)
const actorUser = computed<KunUser>(() =>
  isSystemNotice.value
    ? { id: 0, name: '系统通知', avatar: '/apple-touch-icon.png' }
    : toKunUser(props.notification.actor)
)
const actorPath = computed(() =>
  props.notification.actor.name
    ? `/user/${props.notification.actor.id}`
    : undefined
)

const contentPreview = computed(() => {
  if (props.notification.notification_type === 'user_followed') {
    return '查看 TA 的主页'
  }
  const text = markdownToText(props.notification.excerpt_markdown).trim()
  return text || '点击查看详情'
})

const handleDeleteMessage = async () => {
  const res = await useComponentMessageStore().alert(
    '您确定要删除这条消息吗？此操作不可撤销。'
  )
  if (!res) {
    return
  }

  const result = await settle(
    api.DELETE('/me/notifications/{notification_id}', {
      params: { path: { notification_id: props.notification.id } }
    })
  )

  if (!result.ok) {
    reportProblem(result.problem)
    return
  }

  emit('deleted')
  useMessage(10106, 'success')
}
</script>

<template>
  <div
    class="space-y-2 rounded-lg p-2"
    :class="notification.is_read ? 'message-read' : ''"
  >
    <div class="flex items-center gap-2 break-all">
      <div class="flex text-lg">
        <KunIcon
          class="text-secondary"
          v-if="!notification.is_read"
          name="lucide:info"
        />
        <KunIcon
          class="text-default"
          v-if="notification.is_read"
          name="lucide:check-check"
        />
      </div>

      <div>
        <template v-if="!isSystemNotice">
          <KunLink v-if="actorPath" :to="actorPath">
            {{ actorName }}
          </KunLink>
          <span v-else>{{ actorName }}</span>
        </template>
        <span>{{ getMessageI18n(notification) }}</span>
      </div>
    </div>

    <div class="flex gap-2">
      <KunAvatar
        :user="actorUser"
        :is-navigation="!isSystemNotice && Boolean(notification.actor.name)"
      />

      <KunLink
        color="default"
        underline="none"
        class="hover:text-primary cursor-pointer transition-colors"
        :to="notification.path"
      >
        <pre
          class="break-word text-sm leading-8 whitespace-pre-line text-inherit"
          >{{ contentPreview }}</pre
        >
      </KunLink>
    </div>

    <div v-if="isRecapNotice">
      <KunButton :href="notification.path" size="sm" variant="flat">
        <KunIcon name="lucide:party-popper" />
        查看年终总结
      </KunButton>
    </div>

    <div class="flex justify-between">
      <span class="text-default-500 text-sm">
        <KunTime :time="notification.created_at" type="datetime" show-year />
      </span>

      <KunButton
        :is-icon-only="true"
        variant="light"
        color="danger"
        size="sm"
        @click="handleDeleteMessage"
      >
        <KunIcon name="lucide:trash-2" />
      </KunButton>
    </div>
  </div>
</template>
