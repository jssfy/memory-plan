import { useState } from 'react';
import { X, CreditCard, Loader2 } from 'lucide-react';
import type { Plan } from '../../types';
import { formatPrice } from '../../lib/utils';
import * as api from '../../services/api';

interface SubscribeModalProps {
  plan: Plan;
  billingCycle: 'monthly' | 'yearly';
  onClose: () => void;
  onSuccess: () => void;
  isAuthenticated: boolean;
  onNeedAuth: () => void;
}

export function SubscribeModal({ plan, billingCycle, onClose, onSuccess, isAuthenticated, onNeedAuth }: SubscribeModalProps) {
  const [step, setStep] = useState<'confirm' | 'payment' | 'success'>('confirm');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  const price = billingCycle === 'yearly' ? plan.price_yearly : plan.price_monthly;

  async function handleSubscribe() {
    if (!isAuthenticated) {
      onNeedAuth();
      return;
    }

    setLoading(true);
    setError('');
    try {
      // Simulate payment step
      setStep('payment');
      await new Promise(resolve => setTimeout(resolve, 1500));

      await api.subscribe(plan.id, billingCycle);
      setStep('success');
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Subscription failed');
      setStep('confirm');
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50" onClick={onClose}>
      <div className="relative w-full max-w-md rounded-2xl bg-white p-8 shadow-xl" onClick={e => e.stopPropagation()}>
        <button onClick={onClose} className="absolute right-4 top-4 text-gray-400 hover:text-gray-600">
          <X size={20} />
        </button>

        {step === 'confirm' && (
          <>
            <h2 className="mb-2 text-xl font-bold text-gray-900">Subscribe to {plan.name}</h2>
            <p className="mb-6 text-sm text-gray-500">You'll be charged {formatPrice(price)}/{billingCycle === 'yearly' ? 'year' : 'month'}</p>

            {error && (
              <div className="mb-4 rounded-lg bg-red-50 p-3 text-sm text-red-700">{error}</div>
            )}

            <div className="mb-6 rounded-lg bg-gray-50 p-4">
              <div className="flex justify-between text-sm">
                <span className="text-gray-600">{plan.name} ({billingCycle})</span>
                <span className="font-semibold">{formatPrice(price)}</span>
              </div>
              <div className="mt-2 border-t border-gray-200 pt-2 flex justify-between text-sm font-semibold">
                <span>Total</span>
                <span>{formatPrice(price)}</span>
              </div>
            </div>

            <button
              onClick={handleSubscribe}
              disabled={loading}
              className="w-full rounded-lg bg-indigo-500 px-4 py-3 text-sm font-semibold text-white transition-colors hover:bg-indigo-600 disabled:opacity-50"
            >
              Confirm & Pay
            </button>
          </>
        )}

        {step === 'payment' && (
          <div className="flex flex-col items-center py-8">
            <Loader2 size={40} className="animate-spin text-indigo-500" />
            <div className="mt-4 flex items-center gap-2 text-gray-600">
              <CreditCard size={18} />
              <span className="text-sm">Processing payment...</span>
            </div>
          </div>
        )}

        {step === 'success' && (
          <div className="flex flex-col items-center py-8">
            <div className="mb-4 flex h-16 w-16 items-center justify-center rounded-full bg-green-100">
              <svg className="h-8 w-8 text-green-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M5 13l4 4L19 7" />
              </svg>
            </div>
            <h3 className="text-lg font-bold text-gray-900">Subscription Active!</h3>
            <p className="mt-2 text-sm text-gray-500">Welcome to {plan.name}. Enjoy your new features!</p>
            <button
              onClick={onSuccess}
              className="mt-6 rounded-lg bg-gray-900 px-6 py-2.5 text-sm font-semibold text-white hover:bg-gray-800"
            >
              Go to Dashboard
            </button>
          </div>
        )}
      </div>
    </div>
  );
}
