<script setup lang="ts">
import type { Payment, Stat, Status } from '~/types'

const props = defineProps<{
  data: Payment[]
  paymentStatus: Status
  isLoading: boolean
}>()

const emit = defineEmits(['update:paymentStatus'])

const getColor = (title: string) => {
  if (title === 'Total') return 'secondary'
  if (title === 'Processing') return 'warning'
  if (title === 'Completed') return 'primary'
  return 'error'
}

const baseStats = [{
  title: 'Total',
  icon: 'i-lucide-mails',
}, {
  title: 'Completed',
  icon: 'i-lucide-check',
}, {
  title: 'Processing',
  icon: 'i-lucide-clock',
}, {
  title: 'Failed',
  icon: 'i-lucide-x',
}]

const stats = computed(() => {
  const counts = {
    total: props.data.length,
    completed: props.data.filter(p => p.status === 'completed').length,
    processing: props.data.filter(p => p.status === 'processing').length,
    failed: props.data.filter(p => p.status === 'failed').length
  }

  return [
    { title: 'Total', icon: 'i-lucide-mails', value: counts.total, statusKey: '' },
    { title: 'Completed', icon: 'i-lucide-check', value: counts.completed, statusKey: 'completed' },
    { title: 'Processing', icon: 'i-lucide-clock', value: counts.processing, statusKey: 'processing' },
    { title: 'Failed', icon: 'i-lucide-x', value: counts.failed, statusKey: 'failed' }
  ]
})

const handleSelect = (status: string) => {
  emit('update:paymentStatus', status as Status)
}
</script>

<template>
  <UPageGrid class="lg:grid-cols-4 gap-4 sm:gap-6 lg:gap-px">
    <UPageCard
      v-for="(stat, index) in stats"
      :key="index"
      :icon="stat.icon"
      :title="stat.title"
      variant="ghost"
      @click="handleSelect(stat.statusKey)"
      :ui="{
        leadingIcon: `text-${getColor(stat.title)}`,
        container: [
          `gap-y-1.5 bg-${getColor(stat.title)}/10 cursor-pointer transition-all`,
          paymentStatus === stat.statusKey ? 'ring-2 ring-primary-500 ring-inset' : ''
        ],
        wrapper: 'items-center',
        leading: `p-2.5 rounded-full ring ring-inset bg-${getColor(stat.title)}/10 ring-${getColor(stat.title)}/25 flex items-center justify-center`,
        title: 'font-normal text-muted text-xs uppercase'
      }"
      class="lg:rounded-none first:rounded-l-lg last:rounded-r-lg hover:z-1"
    >
      <div class="flex justify-center items-center gap-2">
        <span class="text-2xl text-center font-semibold text-highlighted">
          <UIcon v-if="isLoading" name="i-lucide-loader-2" class="animate-spin size-5" />
          <template v-else>{{ stat.value }}</template>
        </span>
      </div>
    </UPageCard>
  </UPageGrid>
</template>
