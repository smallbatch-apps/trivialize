<script lang="ts">
  import { clsx } from 'clsx';
  import { twMerge } from 'tailwind-merge';

  type FaSize =
    | '2xs' | 'xs' | 'sm' | 'lg' | 'xl' | '2xl'
    | '1x' | '2x' | '3x' | '4x' | '5x' | '6x' | '7x' | '8x' | '9x' | '10x';

  interface Props {
    icon: string;
    style?: 'light' | 'regular' | 'solid' | 'thin';
    size?: FaSize;
    class?: string;
  }

  let { icon, style = 'light', size, class: className = '' }: Props = $props();

  const iconClass = $derived(twMerge(clsx(`fa-${style}`, `fa-${icon}`, size && `fa-${size}`), className));
</script>

<i class={iconClass}></i>
