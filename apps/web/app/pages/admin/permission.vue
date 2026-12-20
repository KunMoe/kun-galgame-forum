<script setup lang="ts">
import {
  KUN_PERMISSION_KEYS,
  KUN_PERMISSION_META,
  KUN_PERM_EDITABLE_ROLES,
  KUN_PERM_ROLE_COLUMNS
} from '~/constants/permission'
import { settle } from '#shared/utils/api/problem'
import type {
  PermissionOverride,
  RolePermissionMatrix
} from '#shared/utils/api/schemas'

type EditableRole = (typeof KUN_PERM_EDITABLE_ROLES)[number]

definePageMeta({ middleware: 'admin' })
useKunDisableSeo('权限设置')

const permTabs = [
  { value: 'matrix', textValue: '各角色的权限' },
  { value: 'audit', textValue: '修改记录' }
]
const activeTab = ref('matrix')

const api = useApiClient()

const { data, pending } = useKunApi(
  'admin-role-permissions',
  (client, { signal }) => client.GET('/admin/role-permissions', { signal })
)

const matrix = ref<RolePermissionMatrix | null>(null)

const layerOf = (m: RolePermissionMatrix | null, role: string) =>
  m?.role_permissions.find((layer) => layer.role === role)

const buildWorking = (m: RolePermissionMatrix): Record<string, Set<string>> =>
  Object.fromEntries(
    KUN_PERM_EDITABLE_ROLES.map(
      (role) =>
        [role, new Set(layerOf(m, role)?.effective ?? [])] as [
          string,
          Set<string>
        ]
    )
  )

const working = ref<Record<string, Set<string>>>({})

const baseline = computed<Record<string, Set<string>>>(() =>
  Object.fromEntries(
    KUN_PERM_ROLE_COLUMNS.map(
      (col) =>
        [
          col.role,
          new Set(layerOf(matrix.value, col.role)?.baseline ?? [])
        ] as [string, Set<string>]
    )
  )
)
const effective = computed<Record<string, Set<string>>>(() =>
  Object.fromEntries(
    KUN_PERM_ROLE_COLUMNS.map(
      (col) =>
        [
          col.role,
          new Set(layerOf(matrix.value, col.role)?.effective ?? [])
        ] as [string, Set<string>]
    )
  )
)
const editable = computed<Record<string, boolean>>(() =>
  Object.fromEntries(
    KUN_PERM_ROLE_COLUMNS.map((col) => [
      col.role,
      layerOf(matrix.value, col.role)?.viewer.can_edit ?? false
    ])
  )
)

const toggle = (role: string, permission: string, value: boolean) => {
  const next = new Set(working.value[role])
  if (value) {
    next.add(permission)
  } else {
    next.delete(permission)
  }
  working.value = { ...working.value, [role]: next }
}

const deltasFor = (role: string) => {
  const base = baseline.value[role] ?? new Set<string>()
  const work = working.value[role] ?? new Set<string>()
  const out: PermissionOverride[] = []
  for (const key of KUN_PERMISSION_KEYS) {
    const inWork = work.has(key)
    const inBase = base.has(key)
    if (inWork && !inBase) {
      out.push({ permission: key, effect: 'grant' })
    } else if (!inWork && inBase) {
      out.push({ permission: key, effect: 'revoke' })
    }
  }
  return out
}

// Counted against what is saved, not against the baseline: stored overrides
// are not pending, and a role the viewer cannot edit must never join the PATCH,
// which refuses the whole write for one such role.
const changedCount = (role: string) => {
  const saved = effective.value[role] ?? new Set<string>()
  const work = working.value[role] ?? new Set<string>()
  return KUN_PERMISSION_KEYS.filter((key) => saved.has(key) !== work.has(key))
    .length
}

const pendingByRole = computed(() =>
  Object.fromEntries(
    KUN_PERM_EDITABLE_ROLES.map(
      (role) => [role, changedCount(role)] as [string, number]
    )
  )
)
const dirtyRoles = computed(() =>
  KUN_PERM_EDITABLE_ROLES.filter(
    (role) => editable.value[role] && (pendingByRole.value[role] ?? 0) > 0
  )
)
const totalPending = computed(() =>
  dirtyRoles.value.reduce(
    (sum, role) => sum + (pendingByRole.value[role] ?? 0),
    0
  )
)

const moderatorExceedsAdmin = computed(() => {
  const mod = working.value.moderator ?? new Set<string>()
  const admin = working.value.admin ?? new Set<string>()
  return KUN_PERMISSION_KEYS.filter(
    (key) => mod.has(key) && !admin.has(key)
  ).map((key) => KUN_PERMISSION_META[key].label)
})

const roleLabel = (role: string) =>
  KUN_PERM_ROLE_COLUMNS.find((col) => col.role === role)?.label ?? role

const applyMatrix = (m: RolePermissionMatrix) => {
  matrix.value = m
  working.value = buildWorking(m)
}
watch(
  data,
  (m) => {
    if (m) {
      applyMatrix(m)
    }
  },
  { immediate: true, flush: 'sync' }
)

const handleDiscard = () => {
  if (matrix.value) {
    working.value = buildWorking(matrix.value)
  }
}

const saving = ref(false)

const patchRoles = async (
  changes: { role: EditableRole; overrides: PermissionOverride[] }[]
) => {
  saving.value = true
  const result = await settle(
    api.PATCH('/admin/role-permissions', { body: { changes } })
  )
  saving.value = false
  if (!result.ok) {
    reportProblem(result.problem)
    return false
  }
  applyMatrix(result.data)
  return true
}

const handleSave = async () => {
  if (!totalPending.value || saving.value) {
    return
  }
  const ok = await useComponentMessageStore().alert(
    '保存权限调整',
    '保存后，这个角色的所有用户立即按新权限生效。'
  )
  if (!ok) {
    return
  }
  const saved = await patchRoles(
    dirtyRoles.value.map((role) => ({ role, overrides: deltasFor(role) }))
  )
  if (saved) {
    useMessage('已保存', 'success')
  }
}

const handleReset = async (role: string) => {
  const ok = await useComponentMessageStore().alert(
    `把「${roleLabel(role)}」恢复成默认权限？`,
    '这个角色被加上或拿掉的权限都会被清除，回到网站最初设定的样子。立即生效。'
  )
  if (!ok) {
    return
  }
  const saved = await patchRoles([
    { role: role as EditableRole, overrides: [] }
  ])
  if (saved) {
    useMessage('已恢复默认权限', 'success')
  }
}
</script>

<template>
  <div class="w-full space-y-4">
    <div>
      <h1 class="text-2xl font-bold">权限设置</h1>
      <p class="text-default-500 text-sm">
        决定创作者、版主、管理员各自能做什么。每个角色都有网站设定好的默认权限，你可以在默认的基础上给某个角色加上或拿掉权限，随时可以恢复默认。只想调整某一个人的权限，请到「用户管理」里找到
        TA。
      </p>
    </div>

    <KunTab
      v-model="activeTab"
      :items="permTabs"
      variant="underlined"
      color="primary"
      size="sm"
    />

    <AdminPermissionAuditLog v-if="activeTab === 'audit'" />

    <template v-else>
      <KunInfo
        color="info"
        title="怎么看这张表"
        description="勾上 = 这个角色能做这件事。和默认不同的格子带有小圆点：绿色是额外加上的，黄色是从默认里拿掉的。莲（站长）永远拥有全部权限。"
      />

      <KunInfo
        v-if="moderatorExceedsAdmin.length"
        color="warning"
        title="版主的权限不能比管理员多"
        :description="`现在版主有、管理员却没有：${moderatorExceedsAdmin.join('、')}。这样保存会失败，请给管理员也勾上，或者把版主的去掉。`"
      />

      <template v-if="matrix">
        <KunCard :is-hoverable="false" :is-transparent="false" padding="sm">
          <AdminPermissionMatrix
            :working="working"
            :baseline="baseline"
            :effective="effective"
            :editable="editable"
            :disabled="saving"
            @toggle="toggle"
            @reset="handleReset"
          />
        </KunCard>

        <AdminPermissionProxyList />

        <div class="sticky bottom-0 z-20 pb-3">
          <KunCard
            :is-hoverable="false"
            :is-transparent="false"
            class-name="bg-[oklch(var(--content1))]!"
          >
            <div class="flex flex-wrap items-center justify-between gap-3">
              <span class="text-default-500 text-sm">
                <template v-if="totalPending">
                  改了
                  <span class="text-warning font-medium">{{
                    totalPending
                  }}</span>
                  项，还没保存 ·
                  {{
                    dirtyRoles
                      .map(
                        (role) => `${roleLabel(role)} ${pendingByRole[role]}`
                      )
                      .join('，')
                  }}
                </template>
                <template v-else>还没有修改</template>
              </span>
              <div class="flex items-center gap-2">
                <KunButton
                  variant="light"
                  color="default"
                  :disabled="!totalPending || saving"
                  @click="handleDiscard"
                >
                  放弃更改
                </KunButton>
                <KunButton
                  color="primary"
                  :disabled="!totalPending"
                  :loading="saving"
                  @click="handleSave"
                >
                  <KunIcon name="lucide:check" />
                  保存
                </KunButton>
              </div>
            </div>
          </KunCard>
        </div>
      </template>

      <KunSkeleton v-else-if="pending" height="28rem" rounded="lg" />
      <KunNull v-else description="无法加载权限矩阵，请稍后重试" />
    </template>
  </div>
</template>
