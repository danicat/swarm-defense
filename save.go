package main

// ScoreStore persists and retrieves the player's high score.
type ScoreStore interface {
	Load() int
	Save(score int)
}

// ScoreData represents the JSON structure for high score persistence.
type ScoreData struct {
	HighScore int `json:"high_score"`
}
