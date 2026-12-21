<script lang="ts">
  import type { PieceSet } from './preferences';
  let { piece, set = 'Classic' }: { piece: string; set?: PieceSet } = $props();
  const classic: Record<string, string> = {
    k: 'M13 34l2-9-5-6q-2-8 6-8 5 0 8 7 3-7 8-7 8 0 6 8l-5 6 2 9Z M24 16V3m-5 5h10',
    q: 'M12 34 8 14l8 6 8-10 8 10 8-6-4 20Z M7 11h1m8 5h1m7-9h1m7 9h1m7-5h1',
    r: 'M11 10h7v5h12v-5h7v12l-6 4 4 8H13l4-8-6-4Z M17 26h14',
    b: 'M14 34l5-7-5-6 10-14 10 14-5 6 5 7Z M24 7v-3m4 12-8 8',
    n: 'M11 35l5-8 10-7-7 1-6 5-5-4 7-12 6-2 1-5 8 7q10 5 8 25Z m12-19h2',
    p: 'M14 35q7-8 7-16a7 7 0 1 1 6 0q0 8 7 16Z',
  };
  const modern: Record<string, string> = {
    k: 'M19 5h10v10h10v10H29v12H19V25H9V15h10Z',
    q: 'M8 14l9 7 7-13 7 13 9-7-4 23H12Z M12 30h24',
    r: 'M8 10h7v8h6v-8h6v8h6v-8h7v15h-7v12H15V25H8Z',
    b: 'M24 7 39 22 24 37 9 22Z M20 26l9-9',
    n: 'M10 37V23l9-13h15l5 9-17 4 11 14Z M24 16h2',
    p: 'M24 8a8 8 0 1 0 .1 0Z M9 37a15 15 0 0 1 30 0Z',
  };
  const extras = {
    Minimal: () => import('./sets/Minimal'),
    Neo: () => import('./sets/Neo'),
    Wooden: () => import('./sets/Wooden'),
    Fantasy: () => import('./sets/Fantasy'),
  };
  let loaded = $state<{ set: PieceSet; shapes: Record<string, string> }>();
  $effect(() => {
    const requested = set;
    if (requested === 'Classic' || requested === 'Modern') return;
    let active = true;
    void extras[requested]()
      .then(({ default: shapes }) => {
        if (active) loaded = { set: requested, shapes };
      })
      .catch(() => {});
    return () => {
      active = false;
    };
  });
  let artwork = $derived(loaded?.set === set ? loaded.shapes : set === 'Modern' ? modern : classic);
  let isWhite = $derived(piece[0] === 'w');
  let shape = $derived(artwork[piece[1]]);
  let fill = $derived(
    set === 'Wooden'
      ? isWhite
        ? '#ffdb9a'
        : '#573223'
      : set === 'Fantasy'
        ? isWhite
          ? '#fdf1d1'
          : '#273058'
        : isWhite
          ? '#fff7df'
          : '#222737',
  );
</script>

<svg
  viewBox="0 0 48 48"
  aria-hidden="true"
  data-piece-set={loaded?.set === set || set === 'Modern' ? set : 'Classic'}
>
  <path
    d={shape}
    {fill}
    stroke={isWhite ? '#44384a' : '#f1e4ce'}
    stroke-width="2.3"
    stroke-linecap="round"
    stroke-linejoin="round"
  />
  {#if set === 'Classic'}<path
      d="M10 40h28"
      stroke={isWhite ? '#44384a' : '#f1e4ce'}
      stroke-width="2.5"
      stroke-linecap="round"
    />{/if}
</svg>
