<script setup lang="ts">
import { sub } from 'date-fns'
import type {  Payment, PaymentsResponse, Range, Status } from '~/types'

definePageMeta({
  layout: `dashboard`
})

const api = useApi()

const paymentStatus = ref<Status>('')

const { data: allPayments, status: allPaymentsStatus } = await useAsyncData('payments-summary', async () => {
  const res = await api<PaymentsResponse>('/dashboard/v1/payments')
  return res?.payments || []
}, {
  default: () => []
})

const { data: filteredData, status: tableStatus } = await useAsyncData('payments-list', async () => {
  return await api<PaymentsResponse>('/dashboard/v1/payments', {
    method: 'GET',
    query: {
      status: paymentStatus.value || undefined
    }
  }).then(res => {
        if(res){ 
      return res.payments
    } else {
      throw new Error('Failed to fetch payments')
    }
  })
}, {
  watch: [paymentStatus],
  default: () => []
})

</script>

<template>
  <UDashboardPanel id="dashboard">
    <template #header>
      <UDashboardNavbar title="Dashboard" :ui="{ right: 'gap-3' }">
        <template #leading>
          <UDashboardSidebarCollapse />
        </template>
      </UDashboardNavbar>

      <!-- <UDashboardToolbar>
        <template #left>
          <HomeDateRangePicker v-model="range" class="-ms-1" />

          <HomePeriodSelect v-model="period" :range="range" />
        </template>
      </UDashboardToolbar> -->
    </template>

    <template #body>
      <HomePaymentStats 
        v-model:payment-status="paymentStatus"
        :isLoading="allPaymentsStatus === 'pending'" 
        :data="allPayments"
      />
      <HomePaymentsDatatable 
        :payment-status="paymentStatus" 
        :data="filteredData"
        :isLoading="tableStatus === 'pending'"
      />
    </template>
  </UDashboardPanel>
</template>
