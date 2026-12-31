export const useChatPerson = () => {
  const chat = useChatStore()
  return (id: string): KunUser => {
    const u = chat.model.users[id]
    return {
      id: Number(id),
      name: u && !u.deleted ? u.name : '已注销用户',
      avatar: u?.avatar ?? ''
    }
  }
}
