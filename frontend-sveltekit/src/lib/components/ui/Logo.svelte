<script lang="ts">
  interface Props {
    size?: number;
    class?: string;
  }

  let { size = 32, class: className = '' }: Props = $props();
</script>

<img
  src="/logo.svg"
  alt="Trivialize"
  width={size}
  height={size}
  class={className}
/>
