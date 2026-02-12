export function formatPrice(cents: number): string {
  if (cents === 0) return 'Free';
  return `$${(cents / 100).toFixed(0)}`;
}

export function formatFeatureValue(value: string, valueType: string): string {
  if (valueType === 'boolean') {
    return value === 'true' ? 'Included' : 'Not included';
  }
  if (valueType === 'number') {
    const num = parseInt(value, 10);
    if (num === -1) return 'Unlimited';
    if (num >= 1000) return `${(num / 1000).toFixed(num % 1000 === 0 ? 0 : 1)}K`;
    return value;
  }
  return value;
}

export function formatDate(dateStr: string): string {
  return new Date(dateStr).toLocaleDateString('en-US', {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
  });
}

export function cn(...classes: (string | false | undefined | null)[]): string {
  return classes.filter(Boolean).join(' ');
}
