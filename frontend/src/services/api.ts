import type { APIResponse, AuthResponse, Plan, Subscription, QuotaUsage } from '../types';

const BASE_URL = '/api/v1';

function getToken(): string | null {
  return localStorage.getItem('token');
}

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const token = getToken();
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...((options.headers as Record<string, string>) || {}),
  };
  if (token) {
    headers['Authorization'] = `Bearer ${token}`;
  }

  const res = await fetch(`${BASE_URL}${path}`, { ...options, headers });
  const json: APIResponse<T> = await res.json();

  if (!json.success) {
    throw new Error(json.error?.message || 'Request failed');
  }
  return json.data as T;
}

// Auth
export async function register(email: string, password: string, name: string): Promise<AuthResponse> {
  return request<AuthResponse>('/auth/register', {
    method: 'POST',
    body: JSON.stringify({ email, password, name }),
  });
}

export async function login(email: string, password: string): Promise<AuthResponse> {
  return request<AuthResponse>('/auth/login', {
    method: 'POST',
    body: JSON.stringify({ email, password }),
  });
}

// Plans
export async function getPlans(): Promise<Plan[]> {
  return request<Plan[]>('/plans');
}

export async function getPlan(idOrSlug: string): Promise<Plan> {
  return request<Plan>(`/plans/${idOrSlug}`);
}

// Subscriptions
export async function subscribe(planId: string, billingCycle: 'monthly' | 'yearly'): Promise<Subscription> {
  return request<Subscription>('/subscriptions', {
    method: 'POST',
    body: JSON.stringify({ plan_id: planId, billing_cycle: billingCycle }),
  });
}

export async function getCurrentSubscription(): Promise<Subscription> {
  return request<Subscription>('/subscriptions/current');
}

export async function cancelSubscription(): Promise<{ canceled: boolean }> {
  return request<{ canceled: boolean }>('/subscriptions/cancel', { method: 'POST' });
}

export async function getSubscriptionHistory(): Promise<Subscription[]> {
  return request<Subscription[]>('/subscriptions/history');
}

// Quota
export async function getQuotaUsage(): Promise<QuotaUsage[]> {
  return request<QuotaUsage[]>('/quota/usage');
}

export async function recordUsage(featureKey: string, delta: number): Promise<QuotaUsage> {
  return request<QuotaUsage>('/quota/record', {
    method: 'POST',
    body: JSON.stringify({ feature_key: featureKey, delta }),
  });
}
