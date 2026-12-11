<script lang="ts">
  import type { GameViewProps } from './registry';
  import BackbenchScores from './BackbenchScores.svelte';
  import './backbench.css';
  import { faces } from './cardArt';
  let { projection, players, viewerId, canAct, submit }: GameViewProps = $props();
  let v = $derived(
    projection as unknown as {
      columns: number;
      theme: number;
      cards: number[];
      owners: number[];
      scores: number[];
      remaining: number;
      turn: string;
      reveal: boolean;
    },
  );
  const names = [
    'Circle Square Triangle Arc Oval Star Diamond Cube Cone Wave Spiral Ring Hexagon Prism Sphere Kite Rhombus Heart Arrow Cross Crescent Pyramid Ellipse Dot',
    'Moon Star Comet Orbit Meteor Rocket Planet Galaxy Flare Sun Pulsar Venus Mars Earth Saturn Crater Nova Probe Shuttle Nebula Cosmos Eclipse Rover Lander',
    'Apple Pear Plum Peach Melon Berry Cherry Kiwi Mango Lime Bread Corn Rice Bean Pasta Pizza Soup Toast Egg Taco Cake Mint Date Fig',
    'Fox Cat Owl Bee Frog Dog Bear Duck Seal Mole Wolf Lynx Hare Deer Goat Swan Crab Crow Wren Moth Ant Bat Carp Newt',
    'Heart Spade Club Diamond Bolt Bell Key Crown Anchor Leaf Flag Feather Shield Shell Flower Compass Wheel Cup Book Lamp Coin Moon Eye Sun',
  ].map((x) => x.split(' '));
</script>

<section class="backbench-game" aria-label="Memory Cards">
  <BackbenchScores {players} scores={v.scores} turn={v.turn} unit="pairs" />
  <p role="status">
    {v.remaining} pairs left · {v.reveal
      ? 'Memorize these cards'
      : v.turn === viewerId
        ? 'Your turn'
        : (players.find((p) => p.memberId === v.turn)?.name ?? 'Player') + ' is choosing'}
  </p>
  <div class="cards" style:--cols={v.columns}>
    {#each v.cards as card, i (i)}
      <button
        type="button"
        aria-label={`Card ${i + 1}, ${card ? names[v.theme][card - 1] : 'face down'}${v.owners[i] ? ', claimed by ' + players[v.owners[i] - 1]?.name : ''}`}
        aria-disabled={!canAct || viewerId !== v.turn || !!card || v.reveal}
        data-up={!!card}
        onclick={() => canAct && viewerId === v.turn && !card && !v.reveal && submit({ card: i })}
      >
        {#if card}<svg
            aria-hidden="true"
            viewBox="0 0 24 24"
            style:color={`hsl(${card * 47} 44% 48%)`}
          >
            <path
              fill="none"
              stroke="currentColor"
              stroke-width="1.8"
              stroke-linejoin="round"
              stroke-linecap="round"
              d={faces[v.theme][card - 1]}
            />
          </svg><small>{names[v.theme][card - 1]}</small>{#if v.owners[i]}<b>
              P{v.owners[i]}
            </b>{/if}{:else}<span aria-hidden="true">◇</span>{/if}
      </button>{/each}
  </div>
</section>

<style>
  .cards {
    display: grid;
    width: min(100%, 36rem);
    grid-template-columns: repeat(var(--cols), minmax(0, 1fr));
    gap: clamp(2px, 0.6vw, 8px);
  }
  button {
    position: relative;
    display: grid;
    place-content: center;
    justify-items: center;
    min-height: 44px;
    aspect-ratio: 1;
    min-width: 0;
    border: 1px solid currentColor;
    border-radius: 0.45rem;
    color: inherit;
    background: transparent;
    font: inherit;
    cursor: pointer;
  }
  button[data-up='true'] {
    background: color-mix(in srgb, currentColor 10%, transparent);
    animation: flip 0.18s ease-out;
  }
  button span {
    font-size: 1.4rem;
  }
  svg {
    width: clamp(14px, 3vw, 38px);
  }
  small {
    font-size: clamp(0.56rem, 1.4vw, 0.85rem);
  }
  b {
    position: absolute;
    top: 1px;
    right: 2px;
    font-size: 0.6rem;
  }
  @keyframes flip {
    from {
      transform: scaleX(0.4);
    }
    to {
      transform: scaleX(1);
    }
  }
  @media (prefers-reduced-motion: reduce) {
    button[data-up='true'] {
      animation: none;
    }
  }
</style>
