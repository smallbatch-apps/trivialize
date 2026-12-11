<script lang="ts">
  import Icon from '#lib/components/ui/Icon.svelte';
  import { enhance } from '$app/forms';
  import { isImageDocument } from '#lib/utils/documents.ts';
  import type { Document } from '#lib/types.ts';

  interface Props {
    document: Document;
    onPreview: () => void;
  }
  let { document, onPreview }: Props = $props();

  const AUDIO_EXT = ['.mp3', '.wav', '.ogg', '.m4a'];

  function extOf(doc: Document): string {
    const name = doc.filename ?? doc.location ?? '';
    const match = /\.[a-z0-9]+$/i.exec(name);
    return match ? match[0].toLowerCase() : '';
  }
  const isImage = $derived(isImageDocument(document));
  const isAudio = $derived(AUDIO_EXT.includes(extOf(document)));

  let editing = $state(false);
  // resyncs to document prop, freely reassignable while typing
  let title = $derived.by(() => document.title ?? '');
  let saving = $state(false);
  let error = $state('');

  function startEdit() {
    title = document.title ?? '';
    error = '';
    editing = true;
  }
</script>

<div class="group flex items-center gap-3 px-2.5 py-2 rounded-lg border border-line bg-surface">
  {#if isImage}
    <button
      type="button"
      onclick={onPreview}
      class="size-16 flex-none rounded-lg border-none bg-transparent p-0 cursor-zoom-in"
      aria-label="View full size"
    >
      <img
        src={document.location}
        alt={document.title || document.filename || 'Uploaded image'}
        class="w-16 h-16 object-cover rounded-lg border border-line"
      />
    </button>
  {:else if isAudio}
    <audio controls src={document.location} class="flex-1 min-w-0 h-8"></audio>
  {:else}
    <div class="w-16 h-16 rounded-lg bg-surface-2 border border-dashed border-line-strong grid place-items-center text-ink-ghost flex-none">
      <Icon icon="file" size="lg" />
    </div>
  {/if}

  <div class="flex-1 min-w-0">
    {#if editing}
      <form
        method="POST"
        action="?/updateDocumentTitle"
        class="flex items-center gap-1.5 px-2.5 py-1.5 rounded-lg border border-line-strong bg-surface"
        use:enhance={() => {
          saving = true;
          error = '';
          return async ({ result, update }) => {
            saving = false;
            if (result.type === 'failure') {
              error = (result.data as { error?: string })?.error ?? 'Failed to update title.';
              return;
            }
            editing = false;
            await update();
          };
        }}
      >
        <input type="hidden" name="id" value={document.id} />
        <input
          name="title"
          bind:value={title}
          placeholder="Caption"
          {@attach (node) => node.focus()}
          class="flex-1 min-w-0 bg-transparent border-none outline-none text-sm text-ink focus:ring-0"
        />
        <button
          type="submit"
          disabled={saving}
          class="size-6 flex-none grid place-items-center rounded text-ok hover:bg-paper-2 transition-colors cursor-pointer border-none bg-transparent disabled:opacity-60"
          aria-label="Save"
          title="Save"
        >
          <Icon icon="check" size="xs" />
        </button>
        <button
          type="button"
          onclick={() => (editing = false)}
          class="size-6 flex-none grid place-items-center rounded text-ink-faint hover:bg-paper-2 transition-colors cursor-pointer border-none bg-transparent"
          aria-label="Cancel"
          title="Cancel"
        >
          <Icon icon="xmark" size="xs" />
        </button>
      </form>
      {#if error}
        <p class="text-accent-deep text-xs mt-1">{error}</p>
      {/if}
    {:else}
      <div class="flex items-center gap-1.5">
        {#if document.title}
          <span class="flex-1 min-w-0 text-sm text-ink">{document.title}</span>
        {:else}
          <span class="flex-1 min-w-0 truncate font-mono text-xs text-ink-ghost">
            {document.filename || 'Attachment'}
          </span>
        {/if}
        <button
          type="button"
          onclick={startEdit}
          class="size-6 flex-none grid place-items-center rounded text-ink-ghost opacity-0 group-hover:opacity-100 hover:bg-paper-2 hover:text-ink transition-all cursor-pointer border-none bg-transparent"
          aria-label="Edit caption"
          title="Edit caption"
        >
          <Icon icon="pencil" size="xs" />
        </button>
        <form method="POST" action="?/deleteDocument" use:enhance={() => async ({ update }) => update()}>
          <input type="hidden" name="id" value={document.id} />
          <button
            type="submit"
            class="size-6 flex-none grid place-items-center rounded text-ink-ghost opacity-0 group-hover:opacity-100 hover:bg-paper-2 hover:text-accent-deep transition-all cursor-pointer border-none bg-transparent"
            aria-label="Delete file"
            title="Delete file"
          >
            <Icon icon="trash" size="xs" />
          </button>
        </form>
      </div>
    {/if}
  </div>
</div>
