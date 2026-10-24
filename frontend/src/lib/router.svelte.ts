export type Route = { name: 'home' } | { name: 'tool'; id: string };

/** Parses a location hash into a route; anything odd falls back home. */
export function parseHash(hash: string): Route {
  const match = hash.match(/^#\/tool\/([a-z0-9-]+)$/);
  return match ? { name: 'tool', id: match[1] } : { name: 'home' };
}

export const router = $state({ route: parseHash(location.hash) });

window.addEventListener('hashchange', () => {
  router.route = parseHash(location.hash);
});

export function navigate(path: string): void {
  location.hash = path;
}

export function goHome(): void {
  navigate('/');
}
