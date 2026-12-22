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

<AuthShell title="Sign in" subtitle="Welcome back. Let's get to the bank." error={form?.error}>
  <form method="POST" class="flex flex-col gap-3">
    <AuthField label="Email" type="email" name="email" required autocomplete="email" value={form?.email ?? ''} />
    <AuthField label="Password" type="password" name="password" required autocomplete="current-password" />
    <SubmitButton>Sign in</SubmitButton>
  </form>

  <div class="flex items-center gap-3 my-5 text-xs text-ink-ghost">
    <div class="flex-1 h-px bg-line"></div>
    or
    <div class="flex-1 h-px bg-line"></div>
  </div>

  <a
    href="/demo"
    class="w-full h-11 rounded-lg border border-line-strong bg-surface text-ink font-semibold text-sm grid place-items-center transition-all hover:bg-paper-2 active:translate-y-px"
  >
    Explore the demo
  </a>

  <p class="text-ink-soft text-center mt-6 text-sm">
    New to Trivialize? <a href="/signup" class="text-accent font-semibold hover:underline">Create an account</a>
  </p>
</AuthShell>
