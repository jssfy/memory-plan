import type { QuotaUsage } from '../../types';

interface QuotaCardProps {
  quota: QuotaUsage;
  label: string;
}

const FEATURE_LABELS: Record<string, string> = {
  memos_limit: 'Memos',
  api_calls: 'API Calls',
  storage_mb: 'Storage (MB)',
  collaborators: 'Collaborators',
};

export function QuotaCard({ quota, label }: QuotaCardProps) {
  const displayLabel = label || FEATURE_LABELS[quota.feature_key] || quota.feature_key;
  const isUnlimited = quota.limit === -1;
  const percentage = isUnlimited ? 0 : Math.min((quota.used / quota.limit) * 100, 100);
  const isNearLimit = !isUnlimited && percentage >= 80;

  return (
    <div className="rounded-xl border border-gray-200 bg-white p-5">
      <div className="flex items-center justify-between">
        <h4 className="text-sm font-medium text-gray-600">{displayLabel}</h4>
        <span className="text-sm font-semibold text-gray-900">
          {quota.used.toLocaleString()} / {isUnlimited ? 'Unlimited' : quota.limit.toLocaleString()}
        </span>
      </div>
      {!isUnlimited && (
        <div className="mt-3">
          <div className="h-2 w-full overflow-hidden rounded-full bg-gray-100">
            <div
              className={`h-full rounded-full transition-all ${
                isNearLimit ? 'bg-orange-500' : 'bg-indigo-500'
              }`}
              style={{ width: `${percentage}%` }}
            />
          </div>
          <p className="mt-1.5 text-xs text-gray-400">
            {Math.round(percentage)}% used
          </p>
        </div>
      )}
      {isUnlimited && (
        <p className="mt-3 text-xs text-green-600 font-medium">Unlimited usage</p>
      )}
    </div>
  );
}
