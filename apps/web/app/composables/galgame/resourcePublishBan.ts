import type { InjectionKey, Ref } from 'vue'

export interface ResourcePublishBan {
  banned: boolean
  reason: string | null
}

export const RESOURCE_PUBLISH_BAN: InjectionKey<Ref<ResourcePublishBan>> =
  Symbol('resource-publish-ban')

export const RESOURCE_PUBLISH_BAN_REASON_MAX = 500
