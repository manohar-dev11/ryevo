<script lang="ts">
  import Scoreboard from '../components/Scoreboard.svelte';
  import type { GameViewProps } from './registry';
  import { parseTrivia } from './triviaView';

  let { projection, players, viewerId, canAct, submit, playSound }: GameViewProps = $props();
  let quiz = $derived(parseTrivia(projection));
  let isPlayer = $derived(
    players.some((player) => player.memberId === viewerId && !player.forfeited),
  );
  let lastStage: string | undefined;
  let lastChoice: number | undefined;
  const letters = ['A', 'B', 'C', 'D'];

  $effect(() => {
    if (lastStage === 'answering' && quiz?.stage === 'reveal') playSound('reveal');
    else if (
      lastStage === 'answering' &&
      quiz?.stage === 'answering' &&
      lastChoice === undefined &&
      quiz.ownChoice !== undefined
    )
      playSound('move');
    lastStage = quiz?.stage;
    lastChoice = quiz?.ownChoice;
  });
</script>

{#if quiz}
  <div class="quiz-heading">
    <p>Question <strong>{quiz.number}</strong> of {quiz.total}</p>
    {#if quiz.stage !== 'intermission'}<p>{quiz.category}</p>{/if}
  </div>
  {#if quiz.stage === 'intermission'}
    <h3 role="status">Next question coming up</h3>
  {:else}
    <h3 class="quiz-question" aria-live="polite">{quiz.prompt}</h3>
    <div class="quiz-answers" role="group" aria-label="Answer choices">
      {#each quiz.choices as choice, i (i)}
        {#if isPlayer && quiz.stage === 'answering'}
          <button
            class="quiz-answer"
            type="button"
            aria-pressed={quiz.ownChoice === i}
            disabled={!canAct || quiz.ownChoice !== undefined}
            onclick={() => submit({ choice: i })}
          >
            <span class="choice-letter">{letters[i]}</span> <span>{choice}</span>
          </button>
        {:else}
          <div
            class="quiz-answer"
            class:correct={quiz.stage === 'reveal' && quiz.correct === i}
            class:incorrect={quiz.stage === 'reveal' && quiz.ownChoice === i && quiz.correct !== i}
          >
            <span class="choice-letter">{letters[i]}</span> <span>{choice}</span>
            {#if quiz.stage === 'reveal' && quiz.correct === i}<strong class="answer-mark">
                {quiz.ownChoice === i ? 'Your answer · Correct' : 'Correct'}
              </strong>
            {:else if quiz.stage === 'reveal' && quiz.ownChoice === i}
              <strong class="answer-mark">Your answer · Incorrect</strong>
            {/if}
          </div>
        {/if}
      {/each}
    </div>
    {#if quiz.stage === 'answering'}
      <div class="quiz-progress">
        <progress
          aria-label="Answers locked"
          max={Math.max(1, quiz.eligible)}
          value={quiz.submitted}
        ></progress>
        <span>{quiz.submitted} of {quiz.eligible} locked</span>
      </div>
      {#if quiz.ownChoice !== undefined}<p role="status">
          Answer locked · {letters[quiz.ownChoice]}
        </p>{/if}
    {:else}
      <div class="answer-reveal" role="status">
        <strong>Correct answer</strong>
        <p>{quiz.explanation}</p>
        {#if quiz.source}<a href={quiz.source} target="_blank" rel="noreferrer">
            Question reference
          </a>{/if}
      </div>
    {/if}
  {/if}
  <section aria-label="Current standings">
    <h3>Leaderboard</h3>
    <Scoreboard
      standings={quiz.standings}
      earned={quiz.stage === 'reveal' ? quiz.earned : undefined}
    />
  </section>
{:else}
  <p role="alert">The quiz view could not be read. Reload to reconnect.</p>
{/if}
