import { Check, X } from 'lucide-react';
import type { Plan } from '../../types';
import { formatFeatureValue } from '../../lib/utils';

interface ComparisonTableProps {
  plans: Plan[];
}

export function ComparisonTable({ plans }: ComparisonTableProps) {
  if (plans.length === 0) return null;

  // Collect all unique feature keys in order
  const featureKeys: { key: string; name: string }[] = [];
  const seen = new Set<string>();
  for (const plan of plans) {
    for (const f of plan.features || []) {
      if (!seen.has(f.key)) {
        seen.add(f.key);
        featureKeys.push({ key: f.key, name: f.name });
      }
    }
  }

  function getFeatureDisplay(plan: Plan, key: string) {
    const feature = plan.features?.find(f => f.key === key);
    if (!feature) return <X size={18} className="text-gray-300" />;

    if (feature.value_type === 'boolean') {
      return feature.value === 'true'
        ? <Check size={18} className="text-green-500" />
        : <X size={18} className="text-gray-300" />;
    }
    return (
      <span className="text-sm font-medium text-gray-900">
        {formatFeatureValue(feature.value, feature.value_type)}
      </span>
    );
  }

  return (
    <div className="overflow-x-auto">
      <table className="w-full border-collapse text-left">
        <thead>
          <tr className="border-b border-gray-200">
            <th className="py-4 pr-6 text-sm font-semibold text-gray-900">Features</th>
            {plans.map(plan => (
              <th key={plan.id} className="px-6 py-4 text-center text-sm font-semibold text-gray-900">
                {plan.name}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {featureKeys.map(({ key, name }) => (
            <tr key={key} className="border-b border-gray-100">
              <td className="py-4 pr-6 text-sm text-gray-600">{name}</td>
              {plans.map(plan => (
                <td key={plan.id} className="px-6 py-4 text-center">
                  {getFeatureDisplay(plan, key)}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
