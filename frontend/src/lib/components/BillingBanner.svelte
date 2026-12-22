<script lang="ts">
  import type { Billing } from '#lib/types.ts';

  let { billing }: { billing: Billing } = $props();

  const notice = $derived.by(() => {
    switch (billing.status) {
      case 'on_hold':
      case 'past_due':
        return { message: "Your last payment didn't go through.", action: 'Update payment', target: '/billing/portal' };
      case 'cancelled':
      case 'expired':
        return { message: 'Your subscription has ended.', action: 'Resubscribe', target: '/billing/checkout' };
      case 'paused':
        return { message: 'Your subscription is paused.', action: 'Manage billing', target: '/billing/portal' };
      default:
        return { message: 'Your account is waiting on payment details.', action: 'Start your 14-day trial', target: '/billing/checkout' };
    }
  });
</script>

<div class="flex-none flex items-center justify-center gap-3 px-5 py-1.5 bg-accent-soft border-b border-accent-line text-accent-deep text-sm">
  <span class="font-semibold">{notice.message}</span>
  <span>Your questions and events are read-only until then.</span>
  <form method="POST" action={notice.target}>
    <button type="submit" class="font-semibold underline cursor-pointer bg-transparent border-none text-accent-deep">
      {notice.action}
    </button>
  </form>
</div>
