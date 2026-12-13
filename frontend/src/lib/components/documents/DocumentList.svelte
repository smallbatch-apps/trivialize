<script lang="ts">
  import DocumentRow from '#lib/components/documents/DocumentRow.svelte';
  import ImageLightbox from '#lib/components/documents/ImageLightbox.svelte';
  import { enhance } from '$app/forms';
  import type { Document } from '#lib/types.ts';

  interface Props {
    documents: Document[];
    uploadsDisabled?: boolean;
  }
  let { documents, uploadsDisabled = false }: Props = $props();

  let lightboxDoc: Document | null = $state(null);

  let uploading = $state(false);
  let error = $state('');

  function handleFileChange(event: Event & { currentTarget: HTMLInputElement }) {
    event.currentTarget.form?.requestSubmit();
  }
</script>

<div class="flex flex-col gap-2">
  {#each documents as doc (doc.id)}
    <DocumentRow document={doc} onPreview={() => (lightboxDoc = doc)} />
  {/each}

  {#if uploadsDisabled}
    <p class="text-xs text-ink-faint">Uploads are disabled in the demo.</p>
  {:else}
    <form
      method="POST"
      action="?/uploadDocument"
      enctype="multipart/form-data"
      use:enhance={({ formElement }) => {
        uploading = true;
        error = '';
        return async ({ result, update }) => {
          uploading = false;
          if (result.type === 'failure') {
            error = (result.data as { error?: string })?.error ?? 'Failed to upload file.';
          } else {
            formElement.reset();
          }
          await update();
        };
      }}
    >
      <input
        type="file"
        name="file"
        multiple
        accept="image/*,audio/*"
        onchange={handleFileChange}
        disabled={uploading}
        class="flex-1 min-w-0 text-sm text-ink-soft file:mr-2 file:h-8 file:px-3 file:rounded-lg file:border file:border-line-strong file:bg-surface file:text-ink-soft file:text-sm file:font-semibold file:cursor-pointer"
      />
    </form>
  {/if}
  {#if error}
    <p class="text-accent-deep text-xs">{error}</p>
  {/if}
</div>

{#if lightboxDoc?.location}
  <ImageLightbox
    src={lightboxDoc.location}
    alt={lightboxDoc.title || lightboxDoc.filename || 'Uploaded image'}
    onClose={() => (lightboxDoc = null)}
  />
{/if}
