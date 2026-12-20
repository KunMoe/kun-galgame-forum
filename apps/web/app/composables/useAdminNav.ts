import {
  KUN_ADMIN_NAV_GROUPS,
  KUN_ADMIN_PAGE_ASIDE_NAV_ITEM,
  type KunAdminPageAsideItem
} from '~/constants/admin'

export const useAdminNav = () => {
  const { canAdminister } = useRole()
  const myPermissions = useMyPermissions()

  const items = computed(() =>
    KUN_ADMIN_PAGE_ASIDE_NAV_ITEM.filter((item) => {
      if (item.role === 'admin') {
        return canAdminister.value
      }
      return (
        !item.permissions ||
        item.permissions.some((key) => myPermissions.value(key))
      )
    })
  )

  const groups = computed(() =>
    KUN_ADMIN_NAV_GROUPS.map((group) => ({
      ...group,
      items: items.value.filter((item) => item.group === group.key)
    })).filter((group) => group.items.length)
  )

  const pathOf = (item: KunAdminPageAsideItem) =>
    item.to ?? `/admin/${item.router}`

  const entryPath = computed(() => (items.value.length ? '/admin' : null))

  return { items, groups, entryPath, pathOf }
}
