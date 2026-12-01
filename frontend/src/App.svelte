<script>
  import { onMount } from "svelte";

  const TOKEN_KEY = "go-svelte-starter.token";
  const THEME_KEY = "go-svelte-starter.theme";

  let theme = "dark";
  let authRequired = false;
  let token = "";
  let tokenInput = "";
  let authenticated = false;
  let errorMsg = "";

  let status = null;
  let items = [];
  let events = [];
  let category = "all";
  let query = "";

  let newTitle = "";
  let newCategory = "ops";
  let streamAbort = null;

  const categories = ["all", "core", "ui", "ops", "general"];

  function applyTheme(next) {
    theme = next === "light" ? "light" : "dark";
    document.documentElement.dataset.theme = theme;
    try {
      sessionStorage.setItem(THEME_KEY, theme);
    } catch {
      // Ignore storage errors.
    }
  }

  function toggleTheme() {
    applyTheme(theme === "dark" ? "light" : "dark");
  }

  async function apiFetch(path, opts = {}) {
    const headers = { ...(opts.headers ?? {}) };
    if (token) headers.Authorization = `Bearer ${token}`;
    const res = await fetch(path, { ...opts, headers });
    if (res.status === 401) {
      authenticated = false;
      throw new Error("Unauthorized — check your access token.");
    }
    if (!res.ok) throw new Error(`HTTP ${res.status}`);
    return res.status === 204 ? null : res.json();
  }

  async function refresh() {
    try {
      errorMsg = "";
      const [st, list] = await Promise.all([
        apiFetch("/api/v1/status"),
        apiFetch("/api/v1/items"),
      ]);
      status = st;
      items = list.items ?? [];
      authenticated = true;
    } catch (err) {
      errorMsg = err.message;
    }
  }

  async function addItem(e) {
    e.preventDefault();
    if (!newTitle.trim()) return;
    try {
      await apiFetch("/api/v1/items", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ title: newTitle.trim(), category: newCategory }),
      });
      newTitle = "";
      await refresh();
    } catch (err) {
      errorMsg = err.message;
    }
  }

  async function removeItem(id) {
    try {
      await apiFetch(`/api/v1/items/${id}`, { method: "DELETE" });
      await refresh();
    } catch (err) {
      errorMsg = err.message;
    }
  }

  async function startStream() {
    streamAbort?.abort();
    const ctrl = new AbortController();
    streamAbort = ctrl;
    try {
      const headers = { Accept: "text/event-stream" };
      if (token) headers.Authorization = `Bearer ${token}`;
      const res = await fetch("/api/v1/events/stream", {
        headers,
        signal: ctrl.signal,
      });
      if (!res.ok || !res.body) return;
      const reader = res.body.getReader();
      const dec = new TextDecoder();
      let buf = "";
      while (true) {
        const { done, value } = await reader.read();
        if (done) break;
        buf += dec.decode(value, { stream: true });
        const parts = buf.split("\n\n");
        buf = parts.pop() ?? "";
        for (const chunk of parts) {
          const line = chunk.split("\n").find((l) => l.startsWith("data: "));
          if (!line) continue;
          try {
            const ev = JSON.parse(line.slice(6));
            events = [ev, ...events].slice(0, 20);
          } catch {
            // Ignore malformed keepalive.
          }
        }
      }
    } catch {
      // Stream closed.
    }
  }

  async function login(e) {
    e.preventDefault();
    token = tokenInput.trim();
    if (token) sessionStorage.setItem(TOKEN_KEY, token);
    await refresh();
    if (authenticated) void startStream();
  }

  $: filteredItems = items.filter((it) => {
    if (category !== "all" && it.category !== category) return false;
    const q = query.trim().toLowerCase();
    if (!q) return true;
    return `${it.title} ${it.category}`.toLowerCase().includes(q);
  });

  onMount(() => {
    const savedTheme = sessionStorage.getItem(THEME_KEY);
    if (savedTheme === "light" || savedTheme === "dark") {
      applyTheme(savedTheme);
    } else if (window.matchMedia?.("(prefers-color-scheme: light)").matches) {
      applyTheme("light");
    } else {
      applyTheme("dark");
    }

    (async () => {
      const health = await fetch("/healthz").then((r) => r.json());
      authRequired = Boolean(health.auth_required);
      token = sessionStorage.getItem(TOKEN_KEY) ?? "";
      if (!authRequired || token) {
        await refresh();
        if (authenticated) void startStream();
      }
    })();

    return () => streamAbort?.abort();
  });
</script>

<main class="shell">
  <header class="topbar">
    <div class="brand">
      <p class="eyebrow">Single-binary Go + Svelte 5 Blueprint</p>
      <h1>Go + Svelte Starter</h1>
    </div>
    <div class="actions">
      <button class="btn" onclick={toggleTheme}>
        {theme === "dark" ? "☀ Light" : "☾ Dark"}
      </button>
      {#if authenticated}
        <button class="btn" onclick={refresh}>↻ Refresh</button>
        <span class="status-pill">● Live</span>
      {/if}
    </div>
  </header>

  {#if errorMsg}
    <p class="muted" role="alert">{errorMsg}</p>
  {/if}

  {#if authRequired && !authenticated}
    <section class="card auth-box">
      <h2>Sign in</h2>
      <p class="muted">
        Enter the configured <code>APP_AUTH_TOKEN</code> to access the API.
      </p>
      <form class="form-row" onsubmit={login}>
        <input
          type="password"
          bind:value={tokenInput}
          placeholder="Access token"
          autocomplete="off"
          required
        />
        <button class="btn btn-primary" type="submit">Connect</button>
      </form>
    </section>
  {:else}
    <section class="toolbar" aria-label="Filter items">
      <div class="pills" role="group" aria-label="Category filter">
        {#each categories as cat}
          <button
            class:active={category === cat}
            onclick={() => (category = cat)}>{cat}</button
          >
        {/each}
      </div>
      <input
        class="search"
        type="search"
        bind:value={query}
        placeholder="Filter items…"
        aria-label="Search items"
      />
    </section>

    <section class="kpi-grid" aria-label="Runtime metrics">
      <article class="card kpi">
        <span>Items</span><strong>{status?.items ?? 0}</strong>
      </article>
      <article class="card kpi">
        <span>Uptime</span><strong>{status?.uptime_sec ?? 0}s</strong>
      </article>
      <article class="card kpi">
        <span>Heap Alloc</span><strong>{status?.heap_alloc_kb ?? 0} KB</strong>
      </article>
      <article class="card kpi">
        <span>Goroutines</span><strong>{status?.goroutines ?? 0}</strong>
      </article>
    </section>

    <section class="tiles">
      <article class="card span-7">
        <h2>Items ({filteredItems.length})</h2>
        <form class="form-row" onsubmit={addItem}>
          <input
            type="text"
            bind:value={newTitle}
            placeholder="Add a new item…"
            maxlength="160"
            required
          />
          <select bind:value={newCategory} aria-label="Category">
            <option value="ops">ops</option>
            <option value="core">core</option>
            <option value="ui">ui</option>
            <option value="general">general</option>
          </select>
          <button class="btn btn-primary" type="submit">Add</button>
        </form>

        <ul class="item-list">
          {#each filteredItems as it}
            <li class="item-row">
              <div>
                <span class="badge">{it.category}</span>
                <span>{it.title}</span>
              </div>
              <button
                class="btn"
                onclick={() => removeItem(it.id)}
                aria-label="Delete item">×</button
              >
            </li>
          {:else}
            <li class="muted">No matching items.</li>
          {/each}
        </ul>
      </article>

      <article class="card span-5">
        <h2>Live SSE Events</h2>
        <ul class="event-list">
          {#each events as ev}
            <li class="item-row">
              <div>
                <span class="badge">{ev.type}</span>
                <span>{ev.message}</span>
              </div>
            </li>
          {:else}
            <li class="muted">
              Connected to <code>/api/v1/events/stream</code>. Add or delete an
              item to see live events appear here.
            </li>
          {/each}
        </ul>
      </article>
    </section>
  {/if}
</main>
