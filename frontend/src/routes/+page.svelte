<script lang="ts">
  import { onMount } from 'svelte';

  let items = $state<any[]>([]);
  let loading = $state(true);
  let newTitle = $state('');

  const API = import.meta.env.VITE_API_URL || '';

  onMount(async () => {
    try {
      const res = await fetch(`${API}/api/v1/items`);
      if (res.ok) items = await res.json();
    } catch (e) {
      console.warn('API not connected yet');
    } finally {
      loading = false;
    }
  });

  async function addItem() {
    if (!newTitle.trim()) return;
    try {
      const res = await fetch(`${API}/api/v1/items`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ title: newTitle, content: '' })
      });
      if (res.ok) {
        const item = await res.json();
        items = [...items, item];
        newTitle = '';
      }
    } catch (e) { console.error(e); }
  }
</script>

<div class="page">
  <header class="header">
    <span class="badge">Dev Tools</span>
    <h1>Webhook Tester</h1>
    <p class="subtitle">Test and debug webhooks with request inspection</p>
  </header>

  <section class="hero-card card">
    <div class="hero-icon" style="background: var(--primary-light);">
      <svg width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="var(--primary)" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
        <circle cx="12" cy="12" r="10"/>
        <path d="m9 12 2 2 4-4"/>
      </svg>
    </div>
    <div class="hero-stats">
      <div class="stat">
        <span class="stat-value">{items.length}</span>
        <span class="stat-label">Items</span>
      </div>
      <div class="stat">
        <span class="stat-value">freemium</span>
        <span class="stat-label">Model</span>
      </div>
    </div>
  </section>

  <section class="add-section">
    <div class="input-group">
      <input
        class="input"
        type="text"
        placeholder="Add new item..."
        bind:value={newTitle}
        onkeydown={(e) => e.key === 'Enter' && addItem()}
      />
      <button class="btn btn-primary" onclick={addItem}>+</button>
    </div>
  </section>

  <section class="items-list">
    {#if loading}
      {#each [1,2,3] as _}
        <div class="card shimmer" style="height:72px;margin-bottom:12px;"></div>
      {/each}
    {:else if items.length === 0}
      <div class="empty-state">
        <p>No items yet. Add your first one above!</p>
      </div>
    {:else}
      {#each items as item, i}
        <div class="card item-card" style="animation-delay: {i * 50}ms">
          <h3>{item.title}</h3>
          {#if item.content}<p>{item.content}</p>{/if}
        </div>
      {/each}
    {/if}
  </section>

  <footer class="footer">
    <p>Part of <strong>SPRUT Universe</strong> · Planet {capitalize("uranus")}</p>
  </footer>
</div>

<script context="module" lang="ts">
  function capitalize(s: string) { return s.charAt(0).toUpperCase() + s.slice(1); }
</script>

<style>
  .page { padding-bottom: 40px; }
  .header { text-align: center; margin-bottom: 24px; padding-top: 12px; }
  .header h1 { margin: 12px 0 8px; }
  .subtitle { color: var(--text-secondary); font-size: 15px; line-height: 1.5; }

  .hero-card {
    display: flex; align-items: center; gap: 20px;
    margin-bottom: 24px;
  }
  .hero-icon {
    width: 64px; height: 64px; border-radius: 16px;
    display: flex; align-items: center; justify-content: center;
    flex-shrink: 0;
  }
  .hero-stats { display: flex; gap: 24px; }
  .stat { display: flex; flex-direction: column; }
  .stat-value { font-size: 24px; font-weight: 700; color: var(--primary); }
  .stat-label { font-size: 12px; color: var(--text-secondary); text-transform: uppercase; letter-spacing: 0.5px; }

  .input-group { display: flex; gap: 8px; margin-bottom: 20px; }
  .input-group .input { flex: 1; }
  .input-group .btn { width: 48px; height: 48px; padding: 0; font-size: 24px; }

  .items-list { display: flex; flex-direction: column; gap: 12px; }
  .item-card { animation: slideUp 0.3s ease forwards; opacity: 0; }
  .item-card h3 { font-size: 16px; }
  .item-card p { color: var(--text-secondary); font-size: 14px; margin-top: 4px; }

  .empty-state {
    text-align: center; padding: 48px 20px;
    color: var(--text-secondary); font-size: 15px;
  }

  .footer {
    text-align: center; margin-top: 40px; padding-top: 20px;
    border-top: 1px solid var(--border);
    color: var(--text-secondary); font-size: 13px;
  }
</style>
