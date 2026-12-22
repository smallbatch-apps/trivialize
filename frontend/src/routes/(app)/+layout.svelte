<script lang="ts">
  import { page } from '$app/state';
  import Icon from '#lib/components/ui/Icon.svelte';
  import DemoBanner from '#lib/components/DemoBanner.svelte';
  import BillingBanner from '#lib/components/BillingBanner.svelte';
  import type { LayoutData } from './$types';
  import type { Snippet } from 'svelte';

  interface Props {
    data: LayoutData;
    children: Snippet;
  }

  let { data, children }: Props = $props();

  let acctOpen = $state(false);

  const initials = $derived(
    data.user.name
      .split(' ')
      .map((w: string) => w[0] ?? '')
      .join('')
      .slice(0, 2)
      .toUpperCase()
  );
</script>

<svelte:window onclick={(e) => {
  if (acctOpen && !(e.target as Element)?.closest('.acct-root')) acctOpen = false;
}} />

<div class="h-full flex flex-col bg-paper">

  {#if data.user.demo}
    <DemoBanner />
  {:else if data.billing && !data.billing.entitled}
    <BillingBanner billing={data.billing} />
  {/if}

  <!-- Topbar: 56px -->
  <header class="h-14 flex-none flex items-center gap-5 px-5 bg-surface border-b border-line z-30 relative">

    <!-- Brand -->
    <div class="flex items-center gap-2.5 pr-2">
      <div class="size-8 rounded-lg bg-accent grid place-items-center text-accent-ink font-serif font-extrabold text-lg flex-none ring-1 ring-inset ring-white/10">
        T
      </div>
      <div class="font-serif font-bold text-lg tracking-tight">
        Trivia<b class="text-accent">lize</b>
      </div>
    </div>

    <!-- Nav -->
    <nav class="flex items-center gap-0.5">
      <a
        href="/questions"
        class="flex items-center gap-2 h-9 px-3.5 rounded-full font-semibold text-sm border transition-all
          {page.url.pathname.startsWith('/questions')
            ? 'text-accent-deep bg-accent-soft border-accent-line'
            : 'text-ink-soft border-transparent hover:text-ink hover:bg-paper-2'}"
      >
        <Icon icon="list" size="sm" />
        Questions
      </a>
      <a
        href="/series"
        class="flex items-center gap-2 h-9 px-3.5 rounded-full font-semibold text-sm border transition-all
          {page.url.pathname.startsWith('/series')
            ? 'text-accent-deep bg-accent-soft border-accent-line'
            : 'text-ink-soft border-transparent hover:text-ink hover:bg-paper-2'}"
      >
        <Icon icon="calendar" size="sm" />
        Events
      </a>
      <div class="flex items-center gap-2 h-9 px-3.5 rounded-full text-ink-ghost font-semibold text-sm opacity-70 cursor-default select-none" title="Coming soon">
        Live night
        <span class="font-mono text-xs tracking-wider uppercase border border-line-strong rounded px-1 py-px text-ink-ghost">soon</span>
      </div>
    </nav>

    <div class="flex-1"></div>

    <!-- Account -->
    <div class="acct-root relative">
      <button
        class="flex items-center gap-2 h-9 px-2 rounded-full border border-transparent bg-transparent cursor-pointer transition-all hover:bg-paper-2"
        onclick={() => (acctOpen = !acctOpen)}
      >
        <div class="size-7 rounded-full bg-gradient-to-br from-accent to-accent-deep text-accent-ink grid place-items-center font-bold text-xs">
          {initials}
        </div>
        <span class="font-semibold text-sm text-ink">{data.user.name}</span>
        <Icon icon="chevron-down" size="sm" class="text-ink-ghost" />
      </button>

      {#if acctOpen}
        <div class="absolute right-0 top-11 w-52 bg-surface border border-line rounded-lg shadow-lg p-1.5 z-40 animate-[pop_0.14s_ease-out]">
          <div class="px-2.5 py-2 border-b border-line mb-1">
            <div class="font-bold text-sm">{data.user.name}</div>
            <div class="text-xs text-ink-faint mt-0.5">{data.user.email}</div>
          </div>
          {#if data.billing?.can_manage}
            <form method="POST" action="/billing/portal">
              <button
                class="flex items-center gap-2.5 w-full text-left px-2.5 py-2 rounded border-none bg-transparent text-ink-soft font-semibold text-sm cursor-pointer hover:bg-paper-2 hover:text-ink transition-all"
                type="submit"
              >
                <Icon icon="credit-card" size="sm" />
                Manage billing
              </button>
            </form>
          {/if}
          <form method="POST" action="/logout">
            <button
              class="flex items-center gap-2.5 w-full text-left px-2.5 py-2 rounded border-none bg-transparent text-ink-soft font-semibold text-sm cursor-pointer hover:bg-paper-2 hover:text-ink transition-all"
              type="submit"
            >
              <Icon icon="right-from-bracket" size="sm" />
              Log out
            </button>
          </form>
        </div>
      {/if}
    </div>
  </header>

  <!-- Stage -->
  <div class="flex-1 min-h-0 flex">
    {@render children()}
  </div>
</div>

<style>
  @keyframes pop {
    from { opacity: 0; transform: scale(0.97) translateY(4px); }
    to   { opacity: 1; transform: none; }
  }
</style>
