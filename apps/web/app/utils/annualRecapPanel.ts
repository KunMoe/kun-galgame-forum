import type { InjectionKey, Ref } from 'vue'

// armed: this page came on screen after the first paint, so it may animate in.
// seen: it is the page on screen.
export const RECAP_PANEL: InjectionKey<{
  armed: Ref<boolean>
  seen: Ref<boolean>
}> = Symbol('annual-recap-panel')

export const RECAP_STAGE: InjectionKey<{
  current: Ref<string>
  position: Ref<string>
  hasMoved: Ref<boolean>
  isOwner: boolean
  next: () => void
}> = Symbol('annual-recap-stage')
