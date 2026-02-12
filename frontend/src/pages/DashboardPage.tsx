import { useState, useEffect } from 'react';
import { Loader2, AlertCircle, Calendar, CreditCard } from 'lucide-react';
import type { Subscription, QuotaUsage, User } from '../types';
import { QuotaCard } from '../components/dashboard/QuotaCard';
import { formatPrice, formatDate } from '../lib/utils';
import * as api from '../services/api';

interface DashboardPageProps {
  user: User;
  onNavigatePricing: () => void;
}

export function DashboardPage({ user, onNavigatePricing }: DashboardPageProps) {
  const [subscription, setSubscription] = useState<Subscription | null>(null);
  const [quotas, setQuotas] = useState<QuotaUsage[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [canceling, setCanceling] = useState(false);

  useEffect(() => {
    loadData();
  }, []);

  async function loadData() {
    setLoading(true);
    try {
      const [sub, q] = await Promise.allSettled([
        api.getCurrentSubscription(),
        api.getQuotaUsage(),
      ]);
      if (sub.status === 'fulfilled') setSubscription(sub.value);
      if (q.status === 'fulfilled') setQuotas(q.value || []);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load dashboard');
    } finally {
      setLoading(false);
    }
  }

  async function handleCancel() {
    if (!confirm('Are you sure you want to cancel your subscription?')) return;
    setCanceling(true);
    try {
      await api.cancelSubscription();
      await loadData();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to cancel');
    } finally {
      setCanceling(false);
    }
  }

  if (loading) {
    return (
      <div className="flex min-h-[60vh] items-center justify-center">
        <Loader2 className="h-8 w-8 animate-spin text-indigo-500" />
      </div>
    );
  }

  return (
    <div className="mx-auto max-w-5xl px-4 py-12 sm:px-6 lg:px-8">
      <h1 className="text-2xl font-bold text-gray-900">Dashboard</h1>
      <p className="mt-1 text-sm text-gray-500">Welcome back, {user.name}</p>

      {error && (
        <div className="mt-4 flex items-center gap-2 rounded-lg bg-red-50 p-4 text-sm text-red-700">
          <AlertCircle size={18} />
          {error}
        </div>
      )}

      {/* Current Plan */}
      <div className="mt-8">
        <h2 className="text-lg font-semibold text-gray-900">Current Plan</h2>
        {subscription ? (
          <div className="mt-4 rounded-xl border border-gray-200 bg-white p-6">
            <div className="flex items-center justify-between">
              <div>
                <div className="flex items-center gap-3">
                  <h3 className="text-xl font-bold text-gray-900">{subscription.plan?.name}</h3>
                  <span className={`rounded-full px-2.5 py-0.5 text-xs font-semibold ${
                    subscription.status === 'active'
                      ? 'bg-green-100 text-green-700'
                      : 'bg-yellow-100 text-yellow-700'
                  }`}>
                    {subscription.status}
                  </span>
                </div>
                <div className="mt-2 flex items-center gap-4 text-sm text-gray-500">
                  <span className="flex items-center gap-1">
                    <CreditCard size={14} />
                    {subscription.billing_cycle === 'yearly' ? 'Annual' : 'Monthly'} billing
                  </span>
                  <span className="flex items-center gap-1">
                    <Calendar size={14} />
                    Renews {formatDate(subscription.current_period_end)}
                  </span>
                </div>
              </div>
              <div className="text-right">
                <p className="text-2xl font-bold text-gray-900">
                  {formatPrice(
                    subscription.billing_cycle === 'yearly'
                      ? subscription.plan?.price_yearly || 0
                      : subscription.plan?.price_monthly || 0
                  )}
                  <span className="text-sm font-normal text-gray-500">
                    /{subscription.billing_cycle === 'yearly' ? 'yr' : 'mo'}
                  </span>
                </p>
              </div>
            </div>
            <div className="mt-4 flex gap-3 border-t border-gray-100 pt-4">
              <button
                onClick={onNavigatePricing}
                className="rounded-lg bg-indigo-500 px-4 py-2 text-sm font-semibold text-white hover:bg-indigo-600"
              >
                Change Plan
              </button>
              {subscription.status === 'active' && (subscription.plan?.price_monthly || 0) > 0 && (
                <button
                  onClick={handleCancel}
                  disabled={canceling}
                  className="rounded-lg border border-gray-300 px-4 py-2 text-sm font-semibold text-gray-700 hover:bg-gray-50 disabled:opacity-50"
                >
                  {canceling ? 'Canceling...' : 'Cancel Subscription'}
                </button>
              )}
            </div>
          </div>
        ) : (
          <div className="mt-4 rounded-xl border-2 border-dashed border-gray-200 p-8 text-center">
            <p className="text-gray-500">No active subscription</p>
            <button
              onClick={onNavigatePricing}
              className="mt-3 rounded-lg bg-indigo-500 px-4 py-2 text-sm font-semibold text-white hover:bg-indigo-600"
            >
              View Plans
            </button>
          </div>
        )}
      </div>

      {/* Usage */}
      {quotas.length > 0 && (
        <div className="mt-10">
          <h2 className="text-lg font-semibold text-gray-900">Usage This Period</h2>
          <div className="mt-4 grid gap-4 sm:grid-cols-2">
            {quotas.map(q => (
              <QuotaCard key={q.id} quota={q} label="" />
            ))}
          </div>
        </div>
      )}
    </div>
  );
}
