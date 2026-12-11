<script lang="ts">
  import Icon from '$lib/components/ui/Icon.svelte';

  interface Props {
    tag: { id: string; text: string; colour?: string };
    active?: boolean;
    dot?: boolean;
    onclick?: () => void;
    onRemove?: () => void;
  }

  let { tag, active = false, dot = true, onclick, onRemove }: Props = $props();

  // OKLCH hue from the tag's hex colour — can't be static Tailwind classes
  function hexToHue(hex: string): number {
    const m = /^#?([a-f\d]{2})([a-f\d]{2})([a-f\d]{2})$/i.exec(hex);
    if (!m) return 60;
    const r = parseInt(m[1], 16) / 255;
    const g = parseInt(m[2], 16) / 255;
    const b = parseInt(m[3], 16) / 255;
    const max = Math.max(r, g, b), min = Math.min(r, g, b);
    if (max === min) return 60;
    const d = max - min;
    let h: number;
    if (max === r) h = (g - b) / d + (g < b ? 6 : 0);
    else if (max === g) h = (b - r) / d + 2;
    else h = (r - g) / d + 4;
    return h * 60;
  }

  const hue  = $derived(hexToHue(tag.colour ?? '#888'));
  const bg   = $derived(`oklch(0.935 0.045 ${hue})`);
  const fg   = $derived(`oklch(0.40 0.10 ${hue})`);
  const bd   = $derived(`oklch(0.86 0.055 ${hue})`);
  const dot_ = $derived(`oklch(0.62 0.13 ${hue})`);
</script>

<span
  class="inline-flex items-center gap-1 h-5 px-2 rounded-full text-xs font-bold whitespace-nowrap border leading-none {onclick ? 'cursor-pointer transition-all' : 'cursor-default'}"
  style="background: {bg}; color: {fg}; border-color: {active ? dot_ : bd}; box-shadow: {active ? `0 0 0 1.5px ${dot_}` : 'none'};"
  onclick={onclick}
  role={onclick ? 'button' : undefined}
  onkeydown={onclick ? (e) => e.key === 'Enter' && onclick?.() : undefined}
>
  {#if dot}
    <span class="w-1.5 h-1.5 rounded-full flex-none" style="background: {dot_};"></span>
  {/if}
  {tag.text}
  {#if onRemove}
    <span
      class="ml-px -mr-1 opacity-60 inline-flex hover:opacity-100 cursor-pointer"
      onclick={(e) => { e.stopPropagation(); onRemove?.(); }}
      role="button"
      tabindex="-1"
      onkeydown={(e) => e.key === 'Enter' && onRemove?.()}
    >
      <Icon icon="xmark" size="xs" />
    </span>
  {/if}
</span>
