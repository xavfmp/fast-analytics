<script lang="ts">
  let { w = '100%', h = '14px', r = '6px' }: { w?: string; h?: string; r?: string } = $props();
</script>

<span class="skeleton" style:width={w} style:height={h} style:border-radius={r} aria-hidden="true"></span>
