export interface Plan {
  id: string;
  name: string;
  slug: string;
  description: string;
  price_monthly: number;
  price_yearly: number;
  is_custom: boolean;
  sort_order: number;
  is_active: boolean;
  features: PlanFeature[];
  created_at: string;
  updated_at: string;
}

export interface PlanFeature {
  id: string;
  plan_id: string;
  name: string;
  key: string;
  value: string;
  value_type: 'number' | 'boolean' | 'string';
  sort_order: number;
}

export interface User {
  id: string;
  email: string;
  name: string;
  created_at: string;
  updated_at: string;
}

export type SubscriptionStatus = 'active' | 'canceled' | 'past_due' | 'trialing' | 'expired';

export interface Subscription {
  id: string;
  user_id: string;
  plan_id: string;
  status: SubscriptionStatus;
  billing_cycle: 'monthly' | 'yearly';
  current_period_start: string;
  current_period_end: string;
  canceled_at?: string;
  plan?: Plan;
  created_at: string;
  updated_at: string;
}

export interface QuotaUsage {
  id: string;
  user_id: string;
  subscription_id: string;
  feature_key: string;
  used: number;
  limit: number;
  period_start: string;
  period_end: string;
  updated_at: string;
}

export interface APIResponse<T> {
  success: boolean;
  data?: T;
  error?: {
    code: string;
    message: string;
  };
}

export interface AuthResponse {
  user: User;
  token: string;
}
