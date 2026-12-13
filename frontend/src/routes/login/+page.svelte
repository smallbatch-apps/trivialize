<script lang="ts">
  import type { ActionData } from './$types';

  interface Props {
    form: ActionData;
  }

  let { form }: Props = $props();

  const spineHues    = [28, 320, 165, 60, 250, 140, 40, 295, 200, 12];
  const spineHeights = [26, 33, 40, 26, 47, 33, 54, 26, 40, 33]; // px, kept as-is for the motif
</script>

<div class="min-h-screen grid bg-paper" style="grid-template-columns: 1.05fr 1fr;">

  <!-- Left — identity panel -->
  <div class="relative bg-surface border-r border-line px-14 py-11 flex flex-col overflow-hidden">

    <div class="flex items-center gap-2.5 relative z-10">
      <div class="size-8 rounded-lg bg-accent grid place-items-center text-accent-ink font-serif font-extrabold text-lg flex-none ring-1 ring-inset ring-white/10">T</div>
      <div class="font-serif font-bold text-lg tracking-tight">Trivia<b class="text-accent">lize</b></div>
    </div>

    <div class="mt-auto mb-auto relative z-10 max-w-lg">
      <div class="font-mono text-xs font-bold tracking-widest uppercase text-accent mb-4">The quizmaster's workbench</div>
      <h1 class="text-5xl leading-tight tracking-tight">
        Your whole question<br />backlog, finally in<br />one catalog.
      </h1>
      <p class="text-ink-soft text-base leading-relaxed mt-5 max-w-sm">
        Write once, tag it, find it in seconds — then build any night's lineup from what you already have. No copying questions around.
      </p>
    </div>

    <!-- Catalog-spine motif -->
    <div class="flex items-end gap-1.5 mt-6 relative z-10">
      {#each spineHues as hue, i (hue)}
        <div
          class="w-2.5 rounded-sm opacity-85"
          style="height: {spineHeights[i]}px; background: oklch(0.62 0.13 {hue});"
        ></div>
      {/each}
      <span class="font-mono text-xs text-ink-ghost ml-2">// your questions, filed</span>
    </div>

    <!-- Index-card grid texture overlay -->
    <div
      class="absolute inset-0 opacity-50 pointer-events-none"
      style="background-image: linear-gradient(var(--color-line) 1px, transparent 1px); background-size: 100% 30px; background-position: 0 70px; mask-image: linear-gradient(transparent, black 30%, black 70%, transparent);"
    ></div>
  </div>

  <!-- Right — form -->
  <div class="grid place-items-center p-10">
    <div class="w-full max-w-sm animate-[fade_0.16s_ease-out]">
      <h2 class="text-3xl">Sign in</h2>
      <p class="text-ink-soft mt-1.5 mb-6 text-sm">Welcome back. Let's get to the bank.</p>

      {#if form?.error}
        <div class="mb-4 px-3.5 py-2.5 rounded-lg bg-accent-soft border border-accent-line text-accent-deep text-sm">
          {form.error}
        </div>
      {/if}

      <form method="POST" class="flex flex-col gap-3">
        <label class="flex flex-col gap-1.5">
          <span class="text-xs font-bold tracking-wider uppercase text-ink-faint">Email</span>
          <input
            class="w-full bg-surface border border-line-strong rounded-xs px-3 py-2 text-sm text-ink outline-none transition-all focus:border-accent focus:shadow-[0_0_0_3px_var(--color-accent-soft)] placeholder:text-ink-ghost"
            type="email"
            name="email"
            required
            autocomplete="email"
            value={form?.email ?? ''}
          />
        </label>
        <label class="flex flex-col gap-1.5">
          <span class="text-xs font-bold tracking-wider uppercase text-ink-faint">Password</span>
          <input
            class="w-full bg-surface border border-line-strong rounded-xs px-3 py-2 text-sm text-ink outline-none transition-all focus:border-accent focus:shadow-[0_0_0_3px_var(--color-accent-soft)] placeholder:text-ink-ghost"
            type="password"
            name="password"
            required
            autocomplete="current-password"
          />
        </label>
        <button
          class="mt-1 w-full h-11 rounded-lg bg-accent border border-accent text-accent-ink font-semibold text-sm cursor-pointer transition-all hover:bg-accent-deep hover:border-accent-deep active:translate-y-px"
          type="submit"
        >
          Sign in
        </button>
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
    </div>
  </div>
</div>

<style>
  @keyframes fade {
    from { opacity: 0; }
    to   { opacity: 1; }
  }
</style>
