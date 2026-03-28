<script lang="ts">
  import '../app.css';
  import { onMount } from 'svelte';

  let { children } = $props();
  let ready = $state(false);

  onMount(() => {
    const tg = window.Telegram?.WebApp;
    if (tg) {
      tg.ready();
      tg.expand();
      tg.disableVerticalSwipes?.();
      document.documentElement.style.setProperty('--tg-theme-bg', tg.themeParams?.bg_color || '#0a0a0f');
    }
    ready = true;
  });
</script>

{#if ready}
  <main class="container animate-in">
    {@render children()}
  </main>
{:else}
  <div class="container" style="display:flex;align-items:center;justify-content:center;height:100vh;">
    <div class="shimmer" style="width:200px;height:40px;border-radius:10px;"></div>
  </div>
{/if}
