import { z } from 'zod';

export const loginSchema = z.object({
  email: z.string().email(),
  password: z.string().min(1),
});

export const clientSchema = z.object({
  name: z.string().min(2).max(160),
  shopCode: z.string().min(2).max(80),
  status: z.enum(['active', 'paused']),
});

export const productSchema = z.object({
  clientId: z.string().uuid(),
  sku: z.string().min(2).max(100),
  name: z.string().min(2).max(220),
  status: z.enum(['active', 'paused', 'archived']),
  priceCents: z.number().min(0),
});
