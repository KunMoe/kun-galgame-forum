<script setup lang="ts">
import {
  KUN_PERMISSION_GROUPS,
  KUN_PERMISSION_KEYS,
  KUN_PERMISSION_META
} from '~/constants/permission'
import { KUN_USER_ROLE_MAP } from '~/constants/user'
import { settle } from '#shared/utils/api/problem'
import type {
  PermissionOverride,
  UserPermissions
} from '#shared/utils/api/schemas'

const props = defineProps<{ user: KunUser }>()
const open = defineModel<boolean>({ required: true })

const api = useApiClient()

const state = ref<UserPermissions | null>(null)
const loading = ref(false)
const saving = ref(false)

const working = ref<Set<string>>(new Set())
const initial = ref<Set<string>>(new Set())

const isRen = computed(() => state.value?.is_locked ?? false)

const myPerms = useMyPermissions()
const rankLocked = computed(
  () => !isRen.value && !(state.value?.viewer.can_edit ?? false)
)
const readOnly = computed(() => isRen.value || rankLocked.value)

const possessionLocked = (permission: string) =>
  !readOnly.value && !myPerms.value(permission)
const cellDisabled = (permission: string) =>
  readOnly.value || saving.value || possessionLocked(permission)

const roleEffective = computed(() => new Set(state.value?.baseline ?? []))

const groups = KUN_PERMISSION_GROUPS

const applyState = (s: UserPermissions) => {
  state.value = s
  working.value = new Set(s.effective)
  initial.value = new Set(s.effective)
}

const userPath = () => ({
  params: { path: { user_id: String(props.user.id) } }
})

const load = async () => {
  loading.value = true
  const result = await settle(
    api.GET('/admin/user-permissions/{user_id}', userPath())
  )
  loading.value = false
  if (!result.ok) {
    reportProblem(result.problem)
    return
  }
  applyState(result.data)
}

watch(open, (isOpen) => {
  if (isOpen) {
    state.value = null
    working.value = new Set()
    initial.value = new Set()
    load()
  }
})

const toggle = (permission: string, value: boolean) => {
  const next = new Set(working.value)
  if (value) {
    next.add(permission)
  } else {
    next.delete(permission)
  }
  working.value = next
}

const isChecked = (permission: string) => working.value.has(permission)

const deviation = (permission: string): 'grant' | 'revoke' | null => {
  const inWork = working.value.has(permission)
  const inRole = roleEffective.value.has(permission)
  if (inWork === inRole) return null
  return inWork ? 'grant' : 'revoke'
}

const deltas = computed(() => {
  const role = roleEffective.value
  const out: PermissionOverride[] = []
  for (const key of KUN_PERMISSION_KEYS) {
    const inWork = working.value.has(key)
    const inRole = role.has(key)
    if (inWork && !inRole) {
      out.push({ permission: key, effect: 'grant' })
    } else if (!inWork && inRole) {
      out.push({ permission: key, effect: 'revoke' })
    }
  }
  return out
})

const isDirty = computed(() => {
  if (working.value.size !== initial.value.size) return true
  for (const key of working.value) {
    if (!initial.value.has(key)) return true
  }
  return false
})

const hasOverrides = computed(() => (state.value?.overrides.length ?? 0) > 0)

const replaceOverrides = async (overrides: PermissionOverride[]) => {
  saving.value = true
  const result = await settle(
    api.PUT('/admin/user-permissions/{user_id}', {
      ...userPath(),
      body: { overrides }
    })
  )
  saving.value = false
  if (!result.ok) {
    reportProblem(result.problem)
    return false
  }
  applyState(result.data)
  return true
}

const roleChips = computed(() =>
  (state.value?.roles ?? []).map((role) => KUN_USER_ROLE_MAP[role] ?? role)
)

const handleDiscard = () => {
  working.value = new Set(initial.value)
}

const handleSave = async () => {
  if (!isDirty.value || saving.value || readOnly.value) {
    return
  }
  const ok = await useComponentMessageStore().alert(
    `调整「${props.user.name}」的权限`,
    '保存后立即生效。'
  )
  if (ok && (await replaceOverrides(deltas.value))) {
    useMessage('已保存', 'success')
  }
}

const handleReset = async () => {
  if (!hasOverrides.value || saving.value || readOnly.value) {
    return
  }
  const ok = await useComponentMessageStore().alert(
    `恢复「${props.user.name}」的默认权限？`,
    '给这个人单独加上或去掉的权限都会被清除，TA 的权限会和同角色的其他人一样。立即生效。'
  )
  if (ok && (await replaceOverrides([]))) {
    useMessage('已恢复默认权限', 'success')
  }
}
</script>

<template>
  <KunModal v-model="open" inner-class-name="max-w-2xl w-[94vw]">
    <div class="flex max-h-[82dvh] flex-col gap-3">
      <header class="flex flex-wrap items-center gap-2">
        <h2 class="text-xl font-bold">调整这个人的权限</h2>
        <UserHoverCard :user-id="user.id">
          <KunUserChip :user="user" size="sm" />
        </UserHoverCard>
      </header>

      <div class="flex flex-wrap items-center gap-2 text-sm">
        <span class="text-default-500">角色:</span>
        <template v-if="roleChips.length">
          <KunChip
            v-for="label in roleChips"
            :key="label"
            size="sm"
            variant="flat"
            color="secondary"
          >
            {{ label }}
          </KunChip>
        </template>
        <span v-else class="text-default-400">无角色</span>
      </div>

      <KunLoading v-if="loading" />

      <template v-else-if="state">
        <KunInfo
          v-if="isRen"
          color="warning"
          title="莲的权限不能调整"
          description="莲（站长）永远拥有全部权限。"
        />
        <KunInfo
          v-else-if="rankLocked"
          color="warning"
          title="你不能调整这个用户"
          description="只能调整角色比你低的用户。"
        />
        <KunInfo
          v-else
          color="info"
          description="默认情况下，这个人的权限和同角色的人一样。勾上一项 = 单独给 TA 加上这项权限；取消一项 = 单独把这项权限从 TA 身上拿掉。和角色默认不同的行前面有小圆点：绿色是单独加上的，黄色是单独拿掉的。"
        />

        <div class="min-h-0 flex-1 space-y-3 overflow-y-auto pr-1">
          <div v-for="entry in groups" :key="entry.group">
            <div
              class="bg-default-100/60 text-default-600 rounded-md px-2 py-1 text-xs font-semibold"
            >
              {{ entry.group }}
            </div>
            <div
              v-for="perm in entry.perms"
              :key="perm"
              class="border-default-100 flex items-center gap-2 border-b px-2 py-2"
            >
              <div class="relative shrink-0">
                <KunTooltip
                  v-if="possessionLocked(perm)"
                  text="你自己没有这项权限，所以不能给别人加或拿掉"
                  position="top"
                >
                  <KunCheckBox
                    :model-value="isChecked(perm)"
                    :disabled="true"
                    color="primary"
                  />
                </KunTooltip>
                <KunCheckBox
                  v-else
                  :model-value="isChecked(perm)"
                  :disabled="cellDisabled(perm)"
                  color="primary"
                  @change="(value: boolean) => toggle(perm, value)"
                />
                <KunTooltip
                  v-if="deviation(perm)"
                  :text="
                    deviation(perm) === 'grant'
                      ? '单独加上的（角色默认没有）'
                      : '单独拿掉的（角色默认有）'
                  "
                  position="top"
                >
                  <span
                    :class="
                      cn(
                        'absolute -top-1.5 -right-1.5 block size-2 rounded-full',
                        deviation(perm) === 'grant'
                          ? 'bg-success'
                          : 'bg-warning'
                      )
                    "
                  />
                </KunTooltip>
              </div>
              <span class="text-sm">{{ KUN_PERMISSION_META[perm].label }}</span>
            </div>
          </div>
        </div>

        <div
          v-if="!readOnly"
          class="border-default-200 flex flex-wrap items-center justify-between gap-3 border-t pt-3"
        >
          <span class="text-default-500 text-sm">
            <template v-if="isDirty">
              改了
              <span class="text-warning font-medium">{{ deltas.length }}</span>
              项，还没保存
            </template>
            <template v-else-if="hasOverrides">
              TA 有
              <span class="text-primary font-medium">{{
                state.overrides.length
              }}</span>
              项权限和同角色的人不一样
            </template>
            <template v-else>TA 的权限和同角色的人一样</template>
          </span>
          <div class="flex flex-wrap items-center gap-2">
            <KunButton
              variant="light"
              color="default"
              :disabled="!isDirty || saving"
              @click="handleDiscard"
            >
              放弃更改
            </KunButton>
            <KunButton
              variant="light"
              color="danger"
              :disabled="!hasOverrides || saving"
              @click="handleReset"
            >
              恢复默认
            </KunButton>
            <KunButton
              color="primary"
              :disabled="!isDirty"
              :loading="saving"
              @click="handleSave"
            >
              <KunIcon name="lucide:check" />
              保存
            </KunButton>
          </div>
        </div>
      </template>

      <KunNull v-else description="无法加载该用户的权限，请稍后重试" />
    </div>
  </KunModal>
</template>
