package trivia

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"ryevo/internal/bot"
	"ryevo/internal/game"
)

func TestComputerSimulationAccuracyAndIsolation(t *testing.T) {
	rules, ctx := library(t), quizContext(3)
	opening := startQuiz(t, rules, ctx, Settings{})
	s := opening.State
	seat := ctx.Players[0]
	seat.Computer = true
	correct := s.questions[0].Correct
	for _, level := range bot.Levels() {
		hits, different := 0, 0
		for seed := range uint64(2000) {
			answer, ok := simulate(ctx, Settings{}, s, seat, level, seed)
			if !ok || answer < 0 || answer > 3 {
				t.Fatalf("%s produced illegal answer %d", level, answer)
			}
			repeated, _ := simulate(ctx, Settings{}, s, seat, level, seed)
			if repeated != answer {
				t.Fatal("same seed changed a simulated answer")
			}
			other, _ := simulate(ctx, Settings{}, s, ctx.Players[1], level, seed^0xbf58476d1ce4e5b9)
			if other != answer {
				different++
			}
			if int(answer) == correct {
				hits++
			}
		}
		if percent := hits * 100 / 2000; percent < accuracy(level)-4 || percent > accuracy(level)+4 || different < 200 {
			t.Fatalf("%s produced %d%% correct and %d distinct paired answers", level, percent, different)
		}
	}
	answer, _ := simulate(ctx, Settings{}, s, seat, bot.Medium, 452)
	plan, ok := bot.Prepare(simulation{}, answer, bot.Medium, 452, func(a Action) (json.RawMessage, error) {
		return json.Marshal(a)
	})
	if !ok {
		t.Fatal("trusted proposal could not be planned")
	}
	var action Action
	if err := json.Unmarshal(plan.Decide(context.Background()), &action); err != nil || action.Choice == nil || *action.Choice != int(answer) {
		t.Fatal("strategy did not use the isolated proposal")
	}
	ctx.Now = ctx.Now.Add(time.Second)
	if err := rules.ValidateAction(ctx, s, seat, action); err != nil {
		t.Fatal(err)
	}
	rules.ApplyAction(ctx, s, seat, action)
	if _, ok := simulate(ctx, Settings{}, s, seat, bot.Medium, 453); ok || rules.ValidateAction(ctx, s, seat, action) == nil {
		t.Fatal("computer could answer the same question twice")
	}
	late := ctx
	late.Now = s.deadline
	if _, ok := simulate(late, Settings{}, s, game.Participant{MemberID: ctx.Players[1].MemberID}, bot.Expert, 12); ok {
		t.Fatal("computer prepared a late answer")
	}
}
