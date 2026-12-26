<script setup lang="ts">
const props = defineProps<{ year: number }>()

const STORAGE_KEY = 'kungalgame-annual-recap-later'

const route = useRoute()
const isOpen = ref(false)

// "Later" lasts for this visit; the next one asks again until the recap has
// been opened.
onMounted(() => {
  isOpen.value =
    !/^\/(annual-recap|auth)\//.test(route.path) &&
    sessionStorage.getItem(STORAGE_KEY) !== String(props.year)
})
watch(isOpen, (open) => {
  if (!open) {
    sessionStorage.setItem(STORAGE_KEY, String(props.year))
  }
})

const open = async () => {
  isOpen.value = false
  await navigateTo(`/annual-recap/${props.year}`)
}
</script>

<template>
  <KunModal
    v-model="isOpen"
    :aria-label="`${year} 年终总结`"
    inner-class-name="w-full max-w-xl overflow-hidden p-0"
  >
    <div>
      <div class="bg-primary-100 px-4 pt-6">
        <img
          src="/annual-recap/invite.webp"
          :alt="`${year} 年终总结：鲲伸出手指，旁边飞着一封信`"
          width="1280"
          height="726"
          class="h-auto w-full select-none"
          draggable="false"
        />
      </div>
      <div class="space-y-4 p-5 text-center">
        <p class="text-lg font-bold">
          <AnnualRecapVoice
            :text="`{u}的 ${year} 年终总结写好了，要现在看吗？`"
          />
        </p>
        <p class="text-default-600 text-sm">
          看到最后还有一台扭蛋机，最多能转出 1007 萌萌点。
        </p>
        <div class="flex flex-row-reverse justify-center gap-3">
          <KunButton @click="open">现在就看</KunButton>
          <KunButton variant="light" color="default" @click="isOpen = false">
            以后再说
          </KunButton>
        </div>
      </div>
    </div>
  </KunModal>
</template>
