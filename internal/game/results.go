package game

import (
	"slices"
	"time"
)

type Outcome string
type Reason string

const (
	Win       Outcome = "win"
	Draw      Outcome = "draw"
	Scored    Outcome = "scored"
	Abandoned Outcome = "abandoned"

	Completed      Reason = "completed"
	Forfeit        Reason = "forfeit"
	LimitReached   Reason = "match_timeout"
	HostCancelled  Reason = "host_cancelled"
	RosterChanged  Reason = "roster_changed"
	AllPlayersLeft Reason = "all_players_left"
	EngineError    Reason = "engine_error"
)

type Finish struct {
	Outcome Outcome
	Reason  Reason
}

type Scores struct {
	PGN      string
	Details  map[string]string // Public, game-authored performance summaries.
	Unranked map[string]bool
	Players  map[string]int // Omitted participants have zero points.
	Teams    []TeamScore    // If supplied, teams partition the immutable roster.
}

type TeamScore struct {
	ID      int
	Points  int
	Members []string
}

type Standing struct {
	Detail    string `json:"detail,omitempty"`
	Unranked  bool   `json:"unranked,omitempty"`
	MemberID  string `json:"memberId"`
	Name      string `json:"name"`
	Score     int    `json:"score"`
	Rank      int    `json:"rank"`
	Team      int    `json:"team,omitempty"`
	Forfeited bool   `json:"forfeited,omitempty"`
	Computer  bool   `json:"computer,omitempty"`
}

type TeamStanding struct {
	ID    int `json:"id"`
	Score int `json:"score"`
	Rank  int `json:"rank"`
}

type Result struct {
	PGN          string         `json:"pgn,omitempty"`
	MatchID      string         `json:"matchId"`
	RoomID       string         `json:"roomId"`
	GameID       string         `json:"gameId"`
	Participants []Standing     `json:"participants"`
	Teams        []TeamStanding `json:"teams,omitempty"`
	Winners      []string       `json:"winners"`
	WinningTeams []int          `json:"winningTeams,omitempty"`
	Outcome      Outcome        `json:"outcome"`
	Reason       Reason         `json:"reason"`
	StartedAt    time.Time      `json:"startedAt"`
	EndedAt      time.Time      `json:"endedAt"`
	Practice     bool           `json:"practice,omitempty"`
}

func (m *Match) buildResult(now time.Time, end Finish) *Result {
	result := &Result{
		MatchID: m.id, RoomID: m.roomID, GameID: m.game.definition.Key,
		Participants: standings(m.players), Winners: []string{},
		Outcome: end.Outcome, Reason: end.Reason, StartedAt: m.startedAt, EndedAt: now, Practice: m.practice,
	}
	if validFinish(end) && end.Outcome == Abandoned {
		return result
	}
	if !validFinish(end) || m.state == nil || !result.score(m.state.results()) {
		result.Outcome, result.Reason = Abandoned, EngineError
	}
	return result
}

func standings(players []Participant) []Standing {
	result := make([]Standing, 0, len(players))
	for _, p := range players {
		result = append(result, Standing{MemberID: p.MemberID, Name: p.Name, Forfeited: p.Forfeited, Computer: p.Computer})
	}
	return result
}

// PlayerStandings is also used for public, intermediate individual leaderboards.
// Forfeited seats retain earned points and are excluded from ranks.
func PlayerStandings(players []Participant, points map[string]int) []Standing {
	result := standings(players)
	scorePlayers(result, points)
	return result
}

func scorePlayers(players []Standing, points map[string]int) {
	for i := range players {
		p := &players[i]
		p.Score = points[p.MemberID]
		if p.Forfeited || p.Unranked {
			continue
		}
		p.Rank = 1
		for _, other := range players {
			if !other.Forfeited && !other.Unranked && points[other.MemberID] > p.Score {
				p.Rank++
			}
		}
	}
}

func validFinish(end Finish) bool {
	switch end.Outcome {
	case Win, Draw, Scored:
		return end.Reason == Completed || end.Reason == Forfeit || end.Reason == LimitReached
	case Abandoned:
		return end.Reason == HostCancelled || end.Reason == RosterChanged || end.Reason == AllPlayersLeft ||
			end.Reason == LimitReached || end.Reason == EngineError
	default:
		return false
	}
}

func (r *Result) score(scores Scores) bool {
	if len(scores.PGN) > 12<<10 {
		return false
	}
	r.PGN = scores.PGN
	if len(scores.Players) > len(r.Participants) || len(scores.Teams) > len(r.Participants) {
		return false
	}
	for id := range scores.Players {
		if !slices.ContainsFunc(r.Participants, func(p Standing) bool { return p.MemberID == id }) {
			return false
		}
	}
	if len(scores.Teams) == 0 {
		for i := range r.Participants {
			p := &r.Participants[i]
			p.Detail = scores.Details[p.MemberID]
			p.Unranked = scores.Unranked[p.MemberID]
		}
		scorePlayers(r.Participants, scores.Players)
		for _, p := range r.Participants {
			if p.Rank == 1 && r.Outcome != Draw {
				r.Winners = append(r.Winners, p.MemberID)
			}
		}
		return true
	}
	teams := make(map[int]int, len(scores.Teams))
	assignment := make(map[string]int, len(r.Participants))
	for _, team := range scores.Teams {
		if _, exists := teams[team.ID]; exists || team.ID < 1 || len(team.Members) == 0 || len(team.Members) > len(r.Participants) {
			return false
		}
		teams[team.ID] = team.Points
		for _, id := range team.Members {
			if assignment[id] != 0 {
				return false
			}
			assignment[id] = team.ID
		}
	}
	if len(assignment) != len(r.Participants) {
		return false
	}
	eligible := make(map[int]bool, len(teams))
	for _, p := range r.Participants {
		if assignment[p.MemberID] == 0 {
			return false
		}
		if !p.Forfeited {
			eligible[assignment[p.MemberID]] = true
		}
	}
	points := make([]int, 0, len(teams))
	for _, team := range scores.Teams {
		if eligible[team.ID] {
			points = append(points, team.Points)
		}
	}
	slices.SortFunc(points, func(a, b int) int {
		switch {
		case a > b:
			return -1
		case a < b:
			return 1
		default:
			return 0
		}
	})
	for _, team := range scores.Teams {
		rank := 0
		if eligible[team.ID] {
			rank = slices.Index(points, team.Points) + 1
		}
		r.Teams = append(r.Teams, TeamStanding{ID: team.ID, Score: team.Points, Rank: rank})
		if rank == 1 && r.Outcome != Draw {
			r.WinningTeams = append(r.WinningTeams, team.ID)
		}
	}
	for i := range r.Participants {
		p := &r.Participants[i]
		p.Score, p.Team = scores.Players[p.MemberID], assignment[p.MemberID]
		if p.Forfeited {
			continue
		}
		p.Rank = slices.Index(points, teams[p.Team]) + 1
		if p.Rank == 1 && r.Outcome != Draw {
			r.Winners = append(r.Winners, p.MemberID)
		}
	}
	return true
}
