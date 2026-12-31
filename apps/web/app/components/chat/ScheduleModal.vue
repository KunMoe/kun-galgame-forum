<script setup lang="ts">
const open = defineModel<boolean>({ default: false })
const emit = defineEmits<{ pick: [at: string] }>()

const at = ref('')
const pad = (n: number) => String(n).padStart(2, '0')
const local = (d: Date) =>
  `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`

const quick = [
  { label: '1 小时后', at: () => new Date(Date.now() + 3600_000) },
  {
    label: '今晚 20:00',
    at: () => new Date(new Date().setHours(20, 0, 0, 0))
  },
  {
    label: '明早 9:00',
    at: () => new Date(new Date(Date.now() + 86400_000).setHours(9, 0, 0, 0))
  }
]
const usable = computed(() => quick.filter((q) => q.at() > new Date()))
const valid = computed(() => !!at.value && new Date(at.value) > new Date())

watch(open, (v) => {
  if (v) {
    at.value = local(new Date(Date.now() + 3600_000))
  }
})

const pick = () => {
  emit('pick', new Date(at.value).toISOString())
  open.value = false
}
</script>

<template>
  <KunModal v-model="open" title="定时发送" inner-class-name="w-full max-w-sm">
    <form class="flex flex-col gap-4" @submit.prevent="pick">
      <div class="flex flex-wrap gap-2">
        <KunButton
          v-for="q in usable"
          :key="q.label"
          size="sm"
          variant="flat"
          @click="at = local(q.at())"
        >
          {{ q.label }}
        </KunButton>
      </div>
      <KunInput v-model="at" type="datetime-local" label="发送时间" />
      <div class="flex justify-end gap-2">
        <KunButton variant="light" @click="open = false">取消</KunButton>
        <KunButton color="primary" type="submit" :disabled="!valid">
          定时发送
        </KunButton>
      </div>
    </form>
  </KunModal>
</template>
