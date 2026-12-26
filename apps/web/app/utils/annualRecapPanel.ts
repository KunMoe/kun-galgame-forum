import type { InjectionKey, Ref } from 'vue'

export const RECAP_PANEL: InjectionKey<{
  armed: Ref<boolean>
  seen: Ref<boolean>
}> = Symbol('annual-recap-panel')
