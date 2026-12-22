<script lang="ts">
  interface Props {
    size?: number;
    alt?: string;
    class?: string;
  }

  let { size = 32, alt = 'Trivialize', class: className = '' }: Props = $props();
</script>

<img
  src="/logo.svg"
  {alt}
  width={size}
  height={size}
  class={className}
/>
