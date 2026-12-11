export function seriesStatusClass(status: number): string {
  if (status === 2) return 'bg-ok-soft text-ok border-ok/30'; // Active
  if (status === 3) return 'bg-surface-2 text-ink-faint border-line'; // Finalised
  return 'bg-surface-2 text-ink-soft border-line'; // New
}
