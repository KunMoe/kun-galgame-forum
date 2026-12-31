import type { KunChatAttachment } from '@kungal/ui-vue'
import type { ChatPhoto } from '#shared/types/chat'
import { chatProblemMessage } from '#shared/utils/api/chat'

type SentPhoto = Pick<
  ChatPhoto,
  'image_hash' | 'width' | 'height' | 'thumbhash' | 'url'
>
type Attachment = KunChatAttachment & { photo?: SentPhoto }

export const useChatAttachments = () => {
  const act = useChatActions()
  const attachments = ref<Attachment[]>([])
  const files = new Map<string, File>()
  const uploads = new Map<string, Promise<SentPhoto | undefined>>()

  const patch = (key: string, change: Partial<Attachment>) => {
    const i = attachments.value.findIndex((a) => a.key === key)
    if (i >= 0) {
      attachments.value[i] = { ...attachments.value[i]!, ...change }
    }
  }

  const upload = (key: string, file: File) => {
    patch(key, { error: false, progress: 0 })
    const task = act.uploadPhoto(file).then((r) => {
      if (!r.ok) {
        useMessage(chatProblemMessage(r.problem), 'warn')
      }
      const photo = r.ok
        ? {
            image_hash: r.data.image_hash,
            width: r.data.width,
            height: r.data.height,
            thumbhash: r.data.thumbhash,
            url: r.data.url
          }
        : undefined
      patch(key, { progress: undefined, error: !photo, photo })
      return photo
    })
    uploads.set(key, task)
    return task
  }

  const attach = (picked: File[]) => {
    for (const file of picked) {
      const key = crypto.randomUUID()
      files.set(key, file)
      attachments.value.push({
        key,
        url: URL.createObjectURL(file),
        name: file.name
      })
      void upload(key, file)
    }
  }

  const retry = (key: string) => {
    const file = files.get(key)
    if (file) {
      void upload(key, file)
    }
  }

  const forget = (a: Attachment) => {
    if (a.url) {
      URL.revokeObjectURL(a.url)
    }
    files.delete(a.key)
    uploads.delete(a.key)
  }

  const remove = (key: string) => {
    const a = attachments.value.find((x) => x.key === key)
    if (a) {
      forget(a)
    }
    attachments.value = attachments.value.filter((x) => x.key !== key)
  }

  // Empties the tray and waits for what is still uploading. What failed goes
  // back into the tray while its conversation is still the open one.
  const collect = async (stillOpen: () => boolean) => {
    const picked = attachments.value
    attachments.value = []
    const settled = await Promise.all(
      picked.map(async (a) => ({
        a,
        photo: a.photo ?? (await uploads.get(a.key))
      }))
    )
    const failed = settled.filter((s) => !s.photo).map((s) => s.a)
    const photos = settled.flatMap((s) => (s.photo ? [s.photo] : []))
    for (const { a, photo } of settled) {
      if (photo) {
        forget(a)
      }
    }
    const kept = failed.length > 0 && stillOpen()
    if (kept) {
      attachments.value = [
        ...failed.map((a) => ({ ...a, progress: undefined, error: true })),
        ...attachments.value
      ]
    }
    return { photos, failed: kept }
  }

  return { attachments, attach, retry, remove, collect }
}
