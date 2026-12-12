import { settle } from '#shared/utils/api/problem'

export const useMarkResourceValid = () => {
  const isMarking = ref(false)
  const api = useApiClient()

  const markValid = async (resourceId: string) => {
    const confirmed = await useComponentMessageStore().alert(
      '您确定重新标记资源链接有效吗？',
      '资源链接修复后, 或核实过链接依然可用时, 可以重新标记为有效。被划掉的链接会一并恢复。'
    )
    if (!confirmed) return false

    isMarking.value = true
    const result = await settle(
      api.PATCH('/galgame-resources/{resource_id}', {
        params: { path: { resource_id: resourceId } },
        body: { state: 'valid' }
      })
    )
    isMarking.value = false

    if (!result.ok) {
      reportProblem(result.problem)
      return false
    }
    useMessage(10548, 'success')
    return true
  }

  return { isMarking, markValid }
}
