export const appState = $state({
  loading: false,
  error: null as string | null,
  user: null as any,
});

export function setLoading(v: boolean) { appState.loading = v; }
export function setError(e: string | null) { appState.error = e; }
