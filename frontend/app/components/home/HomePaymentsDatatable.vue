<script setup lang="ts">
import { h, resolveComponent } from 'vue'
import type { TableColumn } from '@nuxt/ui'
import type { Payment, PaymentsResponse, Status } from '~/types'

const props = defineProps<{
  data: Payment[]
  isLoading: boolean
  paymentStatus: Status
}>()

const page = ref(1)
const pageSize = 10

watch(() => props.data.length, () => {
  page.value = 1
})

const paginatedRows = computed(() => {  
  if (!props.data || props.data.length === 0) return []
  
  const start = (page.value - 1) * pageSize
  const end = start + pageSize
  return props.data.slice(start, end)
})

const UBadge = resolveComponent('UBadge')

const columns: TableColumn<Payment>[] = [
  {
    accessorKey: 'id',
    header: 'Payment ID',
    cell: ({ row }) => `${row.getValue('id')}`
  },
  {
    accessorKey: 'merchant',
    header: 'Merchant Name'
  },
  {
    accessorKey: 'created_at',
    header: 'Date',
    cell: ({ row }) => {
const rawDate = row.getValue('created_at') as string
      if (!rawDate) return '-'

      const date = new Date(rawDate)
      
      // Fallback check
      if (isNaN(date.getTime())) return 'Invalid Date'

      return date.toLocaleString('id-ID', {
        day: 'numeric',
        month: 'short',
        hour: '2-digit',
        minute: '2-digit',
        hour12: false
      })
    }
  },
  {
    accessorKey: 'amount',
    header: () => h('div', { class: 'text-right' }, 'Amount'),
    cell: ({ row }) => {
      const amount = Number.parseFloat(row.getValue('amount'))

      const formatted = new Intl.NumberFormat('id-ID', {
        style: 'currency',
        currency: 'IDR'
      }).format(amount)

      return h('div', { class: 'text-right font-medium' }, formatted)
    }
  },
  {
    accessorKey: 'status',
    header: () => h('div', { class: 'text-center' }, 'Status'),
    cell: ({ row }) => {
      const color = {
        success: 'success' as const,
        failed: 'error' as const,
        processing: 'warning' as const
      }[row.getValue('status') as string]

      return h('div', { class: 'text-center' }, [
        h(UBadge, { class: 'capitalize', variant: 'subtle', color }, () =>
          row.getValue('status')
        )
      ])
    }
  }
]
</script>

<template>
  <div class="relative">
    <div v-if="isLoading" class="absolute inset-0 z-10 flex items-center justify-center bg-white/50 dark:bg-black/50">
      <UIcon name="i-lucide-loader-2" class="animate-spin size-6 text-primary" />
    </div>

    <UTable
      :data="paginatedRows"
      :columns="columns"
      class="shrink-0"
      :ui="{
        base: 'table-fixed border-separate border-spacing-0',
        thead: '[&>tr]:bg-elevated/50 [&>tr]:after:content-none',
        tbody: '[&>tr]:last:[&>td]:border-b-0',
        th: 'first:rounded-l-lg last:rounded-r-lg border-y border-default first:border-l last:border-r',
        td: 'border-b border-default'
      }"
    >
      </UTable>
  </div>

  <div v-if="!isLoading && data.length > pageSize" class="flex justify-center border-t border-default pt-4">
    <UPagination
      :page="page"
      @update:page="(val) => page = val"
      :total="data.length"
      :items-per-page="pageSize"
    />
  </div>
</template>
