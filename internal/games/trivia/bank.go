package trivia

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

//go:embed questions.json
var questionData []byte

type question struct {
	ID          string    `json:"id"`
	Category    string    `json:"category"`
	Difficulty  string    `json:"difficulty"`
	Prompt      string    `json:"question"`
	Choices     [4]string `json:"choices"`
	Correct     int       `json:"correct"`
	Explanation string    `json:"explanation"`
	Source      string    `json:"source,omitempty"`
}

var questionID = regexp.MustCompile(`^[a-z]+-[0-9]{2}$`)

func New() (Rules, error) {
	var bank []question
	if err := json.Unmarshal(questionData, &bank); err != nil {
		return Rules{}, fmt.Errorf("decode bundled trivia questions: %w", err)
	}
	ids, prompts := make(map[string]bool, len(bank)), make(map[string]bool, len(bank))
	pools := make(map[[2]string]int)
	for _, q := range bank {
		prompt := strings.ToLower(strings.TrimSpace(q.Prompt))
		if !questionID.MatchString(q.ID) || ids[q.ID] || prompts[prompt] || len(prompt) < 5 || len(q.Prompt) > 280 ||
			strings.TrimSpace(q.Explanation) == "" || len(q.Explanation) > 500 || q.Correct < 0 || q.Correct >= len(q.Choices) ||
			categoryLabel(q.Category) == "" || !validDifficulty(q.Difficulty) || !validSource(q.Source) {
			return Rules{}, fmt.Errorf("invalid bundled trivia question %q", q.ID)
		}
		options := make(map[string]bool, len(q.Choices))
		for _, choice := range q.Choices {
			canonical := strings.ToLower(strings.TrimSpace(choice))
			if canonical == "" || len(choice) > 100 || options[canonical] {
				return Rules{}, fmt.Errorf("invalid choices in bundled trivia question %q", q.ID)
			}
			options[canonical] = true
		}
		ids[q.ID], prompts[prompt] = true, true
		pools[[2]string{q.Category, q.Difficulty}]++
	}
	if len(bank) < 120 {
		return Rules{}, fmt.Errorf("the bundled trivia bank requires at least 120 questions")
	}
	for _, category := range categories[1:] {
		for _, difficulty := range difficulties[1:] {
			if pools[[2]string{category.key, difficulty.key}] < 5 {
				return Rules{}, fmt.Errorf("bundled trivia pool %s/%s needs five questions", category.key, difficulty.key)
			}
		}
	}
	return Rules{bank}, nil
}

func categoryLabel(key string) string {
	for _, category := range categories[1:] {
		if category.key == key {
			return category.label
		}
	}
	return ""
}

func validDifficulty(key string) bool {
	for _, difficulty := range difficulties[1:] {
		if difficulty.key == key {
			return true
		}
	}
	return false
}

func validSource(value string) bool {
	if value == "" {
		return true
	}
	u, err := url.Parse(value)
	return err == nil && u.Scheme == "https" && u.Host != "" && u.User == nil && len(value) <= 300
}
