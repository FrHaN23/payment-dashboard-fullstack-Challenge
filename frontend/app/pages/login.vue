<script setup lang="ts">
import z from 'zod'

const auth = useAuth()
const route = useRoute()

definePageMeta({ layout: false })

const loading = ref(false)
const error = ref('')
const isPasswordVisible = ref(false)

const state = reactive({
  email: '',
  password: ''
})

const schema = z.object({
  email: z.email('Invalid email address'),
  password: z.string().min(6, 'Must be at least 6 characters')
})

const onSubmit = async () => {
  loading.value = true
  error.value = ''

  try {
    await auth.login(state)

    const redirect = route.query.redirect as string || '/'
    await navigateTo(redirect)
  } catch (err: any) {
    error.value = err.data?.message || 'Unauthorized: Please check your credentials.'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="relative min-h-screen flex items-center justify-center bg-neutral-50 dark:bg-neutral-950 px-4 py-12 overflow-hidden">
    
    <div class="absolute top-0 left-1/2 -translate-x-1/2 w-full max-w-4xl h-full pointer-events-none">
      <div class="absolute top-1/4 left-1/4 w-64 h-64 bg-emerald-500/10 rounded-full blur-[100px]" />
      <div class="absolute bottom-1/4 right-1/4 w-64 h-64 bg-emerald-500/10 rounded-full blur-[100px]" />
    </div>

    <UCard 
      class="relative z-10 w-full max-w-105 border-none shadow-2xl ring-1 ring-neutral-200 dark:ring-neutral-800"
      :ui="{ 
        body: 'p-8 sm:p-10',
        header: 'border-b-0 pt-10 pb-2',
        footer: 'border-t-0 pb-10 pt-0 text-center'
      }"
    >
      <template #header>
        <div class="flex flex-col items-center space-y-4">
          <div class="flex items-center justify-center w-14 h-14 rounded-2xl bg-emerald-500 shadow-lg shadow-emerald-500/20 rotate-3 hover:rotate-0 transition-transform duration-300">
            <UIcon name="i-lucide-shield-check" class="text-white text-3xl" />
          </div>
          <div class="text-center">
            <h1 class="text-2xl font-extrabold tracking-tight text-neutral-900 dark:text-white">
              Internal Dashboard
            </h1>
            <p class="text-sm text-neutral-500 dark:text-neutral-400 mt-2">
              Welcome back! Please sign in to your account.
            </p>
          </div>
        </div>
      </template>

      <UForm 
        :schema="schema" 
        :state="state" 
        class="flex flex-col gap-y-6" 
        @submit="onSubmit"
      >
        <UFieldGroup label="Email Address" name="email" class="space-y-2">
          <UInput 
            v-model="state.email" 
            placeholder="mamang@sopbuah.co.id" 
            icon="i-lucide-mail"
            size="xl"
            variant="subtle"
            class="w-full"
          />
        </UFieldGroup>

        <UFieldGroup label="Password" name="password" class="space-y-2">
          <UInput 
            v-model="state.password" 
            :type="isPasswordVisible ? 'text' : 'password'" 
            icon="i-lucide-lock"
            size="xl"
            variant="subtle"
            class="w-full"
            :ui="{ trailing: 'pr-0' }"
          >
            <template #trailing>
              <UButton
                color="neutral"
                variant="ghost"
                :icon="isPasswordVisible ? 'i-lucide-eye-off' : 'i-lucide-eye'"
                class="hover:bg-transparent"
                @click="isPasswordVisible = !isPasswordVisible"
              />
            </template>
          </UInput>
        </UFieldGroup>

        <Transition
          enter-active-class="transition duration-200 ease-out"
          enter-from-class="transform scale-95 opacity-0"
          enter-to-class="transform scale-100 opacity-100"
        >
          <UAlert
            v-if="error"
            color="error"
            variant="soft"
            icon="i-lucide-alert-circle"
            :title="error"
            class="mt-2"
          />
        </Transition>

        <UButton 
          type="submit" 
          block 
          size="xl" 
          :loading="loading"
          class="mt-4 py-3 bg-emerald-500 hover:bg-emerald-600 text-white font-bold transition-all duration-200 rounded-xl"
        >
          Sign In
        </UButton>
      </UForm>

      <template #footer>
        <div class="space-y-4">
          <div class="h-px bg-neutral-200 dark:bg-neutral-800 w-full" />
          <p class="text-[11px] uppercase tracking-widest text-neutral-400 font-semibold">
            Restricted System Access
          </p>
          <div class="flex justify-center gap-x-4">
            <UButton variant="link" color="neutral" size="xs" class="text-neutral-500 hover:text-emerald-500">
              Contact Support
            </UButton>
            <UButton variant="link" color="neutral" size="xs" class="text-neutral-500 hover:text-emerald-500">
              Security Policy
            </UButton>
          </div>
        </div>
      </template>
    </UCard>
  </div>
</template>
