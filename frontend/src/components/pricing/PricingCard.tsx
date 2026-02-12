import { Check, X, Zap } from 'lucide-react';
import type { Plan } from '../../types';
import { formatPrice, formatFeatureValue, cn } from '../../lib/utils';

interface PricingCardProps {
  plan: Plan;
  billingCycle: 'monthly' | 'yearly';
  isPopular?: boolean;
  onSelect: (plan: Plan) => void;
}

export function PricingCard({ plan, billingCycle, isPopular, onSelect }: PricingCardProps) {
  const price = billingCycle === 'yearly' ? plan.price_yearly : plan.price_monthly;
  const monthlyEquivalent = billingCycle === 'yearly' && plan.price_yearly > 0
    ? Math.round(plan.price_yearly / 12)
    : price;

  return (
    <div
      className={cn(
        'relative flex flex-col rounded-2xl border bg-white p-8 shadow-sm transition-shadow hover:shadow-lg',
        isPopular ? 'border-indigo-500 ring-2 ring-indigo-500' : 'border-gray-200'
      )}
    >
      {isPopular && (
        <div className="absolute -top-4 left-1/2 -translate-x-1/2">
          <span className="inline-flex items-center gap-1 rounded-full bg-indigo-500 px-4 py-1 text-sm font-semibold text-white">
            <Zap size={14} /> Most Popular
          </span>
        </div>
      )}

      <div className="mb-6">
        <h3 className="text-xl font-bold text-gray-900">{plan.name}</h3>
        <p className="mt-2 text-sm text-gray-500">{plan.description}</p>
      </div>

      <div className="mb-6">
        {plan.is_custom ? (
          <div className="flex items-baseline">
            <span className="text-4xl font-bold text-gray-900">Custom</span>
          </div>
        ) : (
          <div className="flex items-baseline">
            <span className="text-4xl font-bold text-gray-900">
              {formatPrice(monthlyEquivalent)}
            </span>
            {price > 0 && (
              <span className="ml-1 text-sm text-gray-500">/month</span>
            )}
          </div>
        )}
        {billingCycle === 'yearly' && price > 0 && (
          <p className="mt-1 text-sm text-green-600">
            {formatPrice(plan.price_yearly)}/year (save {Math.round((1 - plan.price_yearly / (plan.price_monthly * 12)) * 100)}%)
          </p>
        )}
      </div>

      <button
        onClick={() => onSelect(plan)}
        className={cn(
          'mb-8 w-full rounded-lg px-4 py-3 text-sm font-semibold transition-colors',
          plan.is_custom
            ? 'border-2 border-gray-900 text-gray-900 hover:bg-gray-900 hover:text-white'
            : isPopular
              ? 'bg-indigo-500 text-white hover:bg-indigo-600'
              : price === 0
                ? 'bg-gray-100 text-gray-900 hover:bg-gray-200'
                : 'bg-gray-900 text-white hover:bg-gray-800'
        )}
      >
        {plan.is_custom ? 'Contact Sales' : price === 0 ? 'Get Started Free' : 'Subscribe'}
      </button>

      <div className="flex-1">
        <p className="mb-4 text-sm font-semibold text-gray-900">Features included:</p>
        <ul className="space-y-3">
          {plan.features?.map((feature) => {
            const isIncluded = feature.value_type === 'boolean' ? feature.value === 'true' : true;
            return (
              <li key={feature.id} className="flex items-start gap-3">
                {isIncluded ? (
                  <Check size={18} className="mt-0.5 shrink-0 text-green-500" />
                ) : (
                  <X size={18} className="mt-0.5 shrink-0 text-gray-300" />
                )}
                <span className={cn('text-sm', isIncluded ? 'text-gray-700' : 'text-gray-400')}>
                  {feature.value_type === 'number'
                    ? `${formatFeatureValue(feature.value, feature.value_type)} ${feature.name}`
                    : feature.name}
                </span>
              </li>
            );
          })}
        </ul>
      </div>
    </div>
  );
}
