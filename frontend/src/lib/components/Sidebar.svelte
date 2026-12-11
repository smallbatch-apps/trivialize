<script lang="ts">
  import Logo from '#lib/components/ui/Logo.svelte';
  import type { User } from '#lib/types.ts';

  interface Props {
    user: User;
    currentPath: string;
  }

  let { user, currentPath }: Props = $props();

  const navItems = [
    { href: '/questions', label: 'Questions' },
    { href: '/events', label: 'Events' }
  ];
</script>

<aside class="flex h-full w-56 shrink-0 flex-col bg-sidebar text-white">
  <div class="flex items-center gap-3 border-b border-white/10 px-5 py-5">
    <Logo size={28} />
    <span class="font-display text-lg tracking-tight">Trivialize</span>
  </div>

  <nav class="flex-1 px-3 py-4">
    <ul class="space-y-1">
      {#each navItems as item}
        <li>
          <a
            href={item.href}
            class="block rounded-lg px-3 py-2 text-sm font-medium transition-colors {currentPath.startsWith(
              item.href
            )
              ? 'bg-brand text-white'
              : 'text-white/70 hover:bg-sidebar-hover hover:text-white'}"
          >
            {item.label}
          </a>
        </li>
      {/each}
    </ul>
  </nav>

  <div class="border-t border-white/10 px-5 py-4">
    <p class="truncate text-sm font-medium text-white">{user.name}</p>
    <p class="truncate text-xs text-white/50">{user.email}</p>
    <form method="POST" action="/logout" class="mt-3">
      <button
        type="submit"
        class="text-xs font-medium text-white/60 transition-colors hover:text-white"
      >
        Sign out
      </button>
    </form>
  </div>
</aside>
