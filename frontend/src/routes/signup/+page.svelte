<script lang="ts">
  import AuthShell from '#lib/components/auth/AuthShell.svelte';
  import AuthField from '#lib/components/auth/AuthField.svelte';
  import SubmitButton from '#lib/components/auth/SubmitButton.svelte';
  import type { ActionData } from './$types';

  interface Props {
    form: ActionData;
  }

  let { form }: Props = $props();
</script>

<AuthShell title="Create your account" subtitle="14 days free, then $29.95 a month. Cancel any time." error={form?.error}>
  <form method="POST" class="flex flex-col gap-3">
    <AuthField label="Name" name="name" required autocomplete="name" value={form?.name ?? ''} />
    <AuthField label="Email" type="email" name="email" required autocomplete="email" value={form?.email ?? ''} />
    <AuthField label="Password" type="password" name="password" required minlength={8} autocomplete="new-password" />
    <SubmitButton>Continue to payment</SubmitButton>
  </form>

  <p class="text-ink-faint text-center mt-4 text-xs">
    By creating an account, you agree to the
    <a href="https://trivialize.me/terms/" class="underline hover:text-ink">Terms</a> and
    <a href="https://trivialize.me/privacy/" class="underline hover:text-ink">Privacy Policy</a>.
  </p>

  <p class="text-ink-faint text-center mt-4 text-xs">
    By creating an account, you agree to the
    <a href="https://trivialize.me/terms/" class="underline hover:text-ink">Terms</a> and
    <a href="https://trivialize.me/privacy/" class="underline hover:text-ink">Privacy Policy</a>.
  </p>

  <p class="text-ink-soft text-center mt-6 text-sm">
    Already have an account? <a href="/login" class="text-accent font-semibold hover:underline">Sign in</a>
  </p>
</AuthShell>
