<script lang="ts">
  import type { GameViewProps } from './registry';
  let { projection, players, viewerId, canAct, submit, playSound }: GameViewProps = $props();
  let v = $derived(
    projection as unknown as {
      colors: number[];
      tokens: number[][];
      places: number[];
      turn: string;
      die: number;
      safe: number[] | null;
      legal: number[] | null;
      notice: string;
    },
  );
  const colors = ['#a73345', '#357955', '#ba811b', '#355f9b'];
  const names = ['Red', 'Green', 'Gold', 'Blue'];
  const segment = [
    [1, 6],
    [2, 6],
    [3, 6],
    [4, 6],
    [5, 6],
    [6, 5],
    [6, 4],
    [6, 3],
    [6, 2],
    [6, 1],
    [6, 0],
    [7, 0],
    [8, 0],
  ];
  function rotate(point: number[], turns: number) {
    let [x, y] = point;
    for (let i = 0; i < turns; i++) [x, y] = [14 - y, x];
    return [x, y];
  }
  const track = Array.from({ length: 52 }, (_, i) => rotate(segment[i % 13], Math.floor(i / 13)));
  function at(position: number, color: number, token: number) {
    if (position < 0)
      return rotate([1.5 + (token % 2) * 2, 1.5 + Math.floor(token / 2) * 2], color);
    if (position >= 52) return rotate([position - 51, 7], color);
    return track[(position + color * 13) % 52];
  }
  let me = $derived(players.findIndex((p) => p.memberId === viewerId && !p.forfeited));
  let turn = $derived(players.find((p) => p.memberId === v.turn));
  let prev = 0;
  $effect(() => {
    if (v.die && prev !== v.die) playSound('move');
    prev = v.die;
  });
</script>

<section class="ludo" aria-label="Ludo">
  <p role="status">
    {viewerId === v.turn ? 'Your turn' : turn?.name + ' rolls or moves'}{v.die
      ? ' · Rolled ' + v.die
      : ''}{v.notice ? ' · ' + v.notice : ''}
  </p>
  <svg class="board" viewBox="0 0 15 15" role="img" aria-label="Ludo board and token positions">
    <rect width="15" height="15" fill="#f1e9d9" />
    {#each colors as color, n (color)}
      {@const [x, y] = rotate([2.5, 2.5], n)}
      <rect x={x - 2.55} y={y - 2.55} width="6.1" height="6.1" fill={color} />
      <rect x={x - 1.6} y={y - 1.6} width="4.2" height="4.2" rx=".45" fill="#f8ead4" />
      {#each [1, 2, 3, 4, 5] as i (i)}
        {@const [laneX, laneY] = rotate([i, 7], n)}<rect
          x={laneX}
          y={laneY}
          width="1"
          height="1"
          fill={color}
          opacity=".65"
          stroke="#43352b"
          stroke-width=".04"
        />
      {/each}
    {/each}
    {#each track as [x, y], i (i)}
      <rect
        {x}
        {y}
        width="1"
        height="1"
        fill={i % 13 === 0 ? colors[Math.floor(i / 13)] : '#fffff4'}
        stroke="#584833"
        stroke-width=".045"
      />
      {#if v.safe?.includes(i)}<text
          x={x + 0.5}
          y={y + 0.68}
          font-size=".58"
          text-anchor="middle"
          fill="#332c27"
        >
          ✦
        </text>{/if}
    {/each}
    <path d="M6 6 7.5 7.5 6 9Z" fill={colors[0]} /><path
      d="M6 6 9 6 7.5 7.5Z"
      fill={colors[1]}
    /><path d="M9 6 9 9 7.5 7.5Z" fill={colors[2]} /><path d="M6 9 9 9 7.5 7.5Z" fill={colors[3]} />
    {#each v.tokens as tokens, seat (seat)}
      {#each tokens as position, token (token)}
        {@const [x, y] = at(position, v.colors[seat], token)}
        <g
          class="token"
          style:transform={`translate(${x + 0.36 + (token % 2) * 0.23}px,${y + 0.36 + Math.floor(token / 2) * 0.23}px)`}
        >
          <circle r=".31" stroke="#221b16" stroke-width=".06" fill={colors[v.colors[seat]]} /><text
            y=".13"
            text-anchor="middle"
            fill="white"
            font-weight="bold"
            font-size=".36"
          >
            {token + 1}
          </text>
        </g>
      {/each}
    {/each}
  </svg>
  {#if me >= 0 && viewerId === v.turn}
    <div class="room-actions-bar">
      {#if !v.die}<button
          class="room-button primary"
          type="button"
          disabled={!canAct}
          onclick={() => submit({ roll: true })}
        >
          Roll dice
        </button>
      {:else}{#each v.legal ?? [] as token (token)}<button
            class="room-button"
            type="button"
            disabled={!canAct}
            onclick={() => submit({ token })}
          >
            Move token {token + 1}
          </button>{/each}{/if}
    </div>
  {/if}
  <ul aria-label="Ludo standings">
    {#each players as p, i (p.memberId)}<li>
        <b>{p.name}</b> · {names[v.colors[i]]}{p.computer ? ' · Computer' : ''} · {v.tokens[
          i
        ].filter((pos) => pos === 57).length} home{v.places[i] ? ' · Place ' + v.places[i] : ''}
      </li>{/each}
  </ul>
</section>

<style>
  .ludo {
    display: grid;
    gap: 0.6rem;
  }
  .board {
    width: min(100%, 35rem);
    height: auto;
    aspect-ratio: 1;
    border: 2px solid #7c654d;
    border-radius: 0.6rem;
  }
  .token {
    transition: transform 0.25s ease-out;
  }
  ul {
    display: flex;
    flex-wrap: wrap;
    gap: 0.4rem 1rem;
    list-style: none;
    padding: 0;
    margin: 0.25rem 0;
  }
  @media (prefers-reduced-motion: reduce) {
    .token {
      transition: none;
    }
  }
</style>
