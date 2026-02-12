import { useState, useEffect } from 'react';
import { Loader2 } from 'lucide-react';
import type { Plan } from '../types';
import { PricingCard } from '../components/pricing/PricingCard';
import { BillingToggle } from '../components/pricing/BillingToggle';
import { ComparisonTable } from '../components/pricing/ComparisonTable';
import { SubscribeModal } from '../components/subscription/SubscribeModal';
import * as api from '../services/api';

interface PricingPageProps {
  isAuthenticated: boolean;
  onNeedAuth: () => void;
  onSubscribed: () => void;
}

export function PricingPage({ isAuthenticated, onNeedAuth, onSubscribed }: PricingPageProps) {
  const [plans, setPlans] = useState<Plan[]>([]);
  const [loading, setLoading] = useState(true);
  const [billingCycle, setBillingCycle] = useState<'monthly' | 'yearly'>('monthly');
  const [selectedPlan, setSelectedPlan] = useState<Plan | null>(null);
  const [showComparison, setShowComparison] = useState(false);

  useEffect(() => {
    api.getPlans()
      .then(setPlans)
      .catch(console.error)
      .finally(() => setLoading(false));
  }, []);

  function handleSelectPlan(plan: Plan) {
    if (plan.is_custom) {
      window.open('mailto:sales@memoryplan.dev?subject=Enterprise%20Plan%20Inquiry', '_blank');
      return;
    }
    setSelectedPlan(plan);
  }

  if (loading) {
    return (
      <div className="flex min-h-[60vh] items-center justify-center">
        <Loader2 className="h-8 w-8 animate-spin text-indigo-500" />
      </div>
    );
  }

  return (
    <div className="mx-auto max-w-7xl px-4 py-16 sm:px-6 lg:px-8">
      {/* Header */}
      <div className="text-center">
        <h1 className="text-4xl font-bold tracking-tight text-gray-900 sm:text-5xl">
          Simple, transparent pricing
        </h1>
        <p className="mt-4 text-lg text-gray-500">
          Choose the plan that fits your needs. Upgrade or downgrade at any time.
        </p>
      </div>

      {/* Billing Toggle */}
      <div className="mt-10 flex justify-center">
        <BillingToggle value={billingCycle} onChange={setBillingCycle} />
      </div>

      {/* Pricing Cards */}
      <div className="mt-12 grid gap-8 sm:grid-cols-2 lg:grid-cols-4">
        {plans.map((plan) => (
          <PricingCard
            key={plan.id}
            plan={plan}
            billingCycle={billingCycle}
            isPopular={plan.slug === 'pro'}
            onSelect={handleSelectPlan}
          />
        ))}
      </div>

      {/* Comparison Toggle */}
      <div className="mt-16 text-center">
        <button
          onClick={() => setShowComparison(!showComparison)}
          className="text-sm font-semibold text-indigo-500 hover:text-indigo-600"
        >
          {showComparison ? 'Hide' : 'Show'} feature comparison
        </button>
      </div>

      {/* Comparison Table */}
      {showComparison && (
        <div className="mt-8 rounded-2xl border border-gray-200 bg-white p-8">
          <ComparisonTable plans={plans} />
        </div>
      )}

      {/* Subscribe Modal */}
      {selectedPlan && (
        <SubscribeModal
          plan={selectedPlan}
          billingCycle={billingCycle}
          onClose={() => setSelectedPlan(null)}
          onSuccess={() => {
            setSelectedPlan(null);
            onSubscribed();
          }}
          isAuthenticated={isAuthenticated}
          onNeedAuth={() => {
            setSelectedPlan(null);
            onNeedAuth();
          }}
        />
      )}
    </div>
  );
}
