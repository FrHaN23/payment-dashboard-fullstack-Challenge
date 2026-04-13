import type { AvatarProps } from '@nuxt/ui'
import { z } from 'zod'

export const PaymentSchema = z.object({
  id: z.string(),
  merchant: z.string(),
  created_at: z.coerce.date(),
  amount: z.number().positive(),
  status: z.enum(['completed', 'processing', 'failed'])
})

export const UserSchema = z.object({
  email: z.string().email(),
  role: z.enum(['cs', 'operation'])
})

export type Payment = z.infer<typeof PaymentSchema>
export type User = z.infer<typeof UserSchema>

export interface PaymentsResponse {
  payments: Payment[]
}

export interface Stat {
  title: string
  icon: string
  value: number | string
  variation: number
  formatter?: (value: number) => string
}

export type Status = 'success' | 'failed' | 'processing'| ''

export interface Range {
  start: Date
  end: Date
}

export interface Notification {
  id: number
  unread?: boolean
  sender: User
  body: string
  date: string
}
