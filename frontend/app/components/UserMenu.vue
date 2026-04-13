<script setup lang="ts">
import type { DropdownMenuItem } from '@nuxt/ui'

defineProps<{
  collapsed?: boolean
}>()

const usr = useAuthStore()

const user = computed(() => ({
  name: usr.user?.email || 'Guest',
  role: usr.user?.role ? usr.user.role.toUpperCase() : 'User',
  avatar: {
    src: 'https://github.com/benjamincanac.png',
    alt: 'Benjamin Canac'
  }
}))

const items = computed<DropdownMenuItem[][]>(() => ([[
  {
  label: 'Log out',
  icon: 'i-lucide-log-out',
  color: 'error',
  onSelect: () => {
    usr.clear()
    navigateTo('/login')
  } 
}]]))
</script>

<template>
  <UDropdownMenu
    :items="items"
    :content="{ align: 'center', collisionPadding: 12 }"
    :ui="{ content: collapsed ? 'w-48' : 'w-(--reka-dropdown-menu-trigger-width)' }"
  >
    <UButton
      color="neutral"
      variant="ghost"
      block
      :square="collapsed"
      class="data-[state=open]:bg-elevated"
      :ui="{
        trailingIcon: 'text-dimmed'
      }"
    >
      <template #leading>
        <UAvatar v-bind="user.avatar" size="xs" />
      </template>

      <template v-if="!collapsed" #default>
        <div class="flex flex-col items-start overflow-hidden text-left">
          <span class="truncate text-sm font-medium w-full text-black dark:text-white">
            {{ user.name }}
          </span>
          <span 
            class="truncate text-[10px] uppercase tracking-wider font-bold"
            :class="user.role === 'OPERATION' ? 'text-primary-500' : 'text-orange-500'"
          >
            {{ user.role }}
          </span>
        </div>
      </template>

      <template v-if="!collapsed" #trailing>
        <UIcon name="i-lucide-chevrons-up-down" class="ml-auto text-dimmed" />
      </template>
    </UButton>

    </UDropdownMenu>
</template>
