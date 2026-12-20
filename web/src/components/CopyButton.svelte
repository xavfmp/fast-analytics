<script lang="ts">
  import Check from '@lucide/svelte/icons/check';
  import Copy from '@lucide/svelte/icons/copy';
  import { pushToast } from '../lib/toast';

  let { text, label = 'Copier' }: { text: string; label?: string } = $props();
  let done = $state(false);
  let timer: ReturnType<typeof setTimeout> | undefined;

  async function copy() {
    try {
      await navigator.clipboard.writeText(text);
      done = true;
      clearTimeout(timer);
      timer = setTimeout(() => (done = false), 1500);
    } catch {
      pushToast('Copie impossible : sélectionnez le texte et copiez-le manuellement.', 'error');
    }
  }
</script>

<button class="btn" onclick={copy} aria-live="polite">
  {#if done}<Check size={15} />Copié{:else}<Copy size={15} />{label}{/if}
</button>
