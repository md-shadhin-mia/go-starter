package wordbridge

import "fmt"

type GameState struct {
	CurrentWord string
	WordHistory []string
	Turn        int
	Winner      int
	GameOver    bool
}

func New() *GameState {
	return &GameState{
		CurrentWord: "FISH",
		WordHistory: []string{"FISH"},
		Turn:        0,
		Winner:      -1,
		GameOver:    false,
	}
}

func (g *GameState) Init() *GameState {
	return New()
}

func (g *GameState) InitWithWord(word string) *GameState {
	upperWord := toUpper(word)
	if !g.IsValidWord(upperWord) {
		upperWord = "FISH"
	}
	return &GameState{
		CurrentWord: upperWord,
		WordHistory: []string{upperWord},
		Turn:        0,
		Winner:      -1,
		GameOver:    false,
	}
}

func (g *GameState) GetCurrentWord() string {
	return g.CurrentWord
}

func (g *GameState) GetWordHistory() []string {
	return g.WordHistory
}

func (g *GameState) GetCurrentPlayer() int {
	return g.Turn
}

func (g *GameState) IsValidWord(word string) bool {
	upperWord := toUpper(word)
	for _, w := range WordList {
		if w == upperWord {
			return true
		}
	}
	return false
}

func (g *GameState) CountDifferences(word1, word2 string) int {
	count := 0
	for i := 0; i < len(word1) && i < len(word2); i++ {
		if word1[i] != word2[i] {
			count++
		}
	}
	return count
}

func (g *GameState) ChangeLetter(position int, newChar rune) error {
	if g.GameOver {
		return fmt.Errorf("game is over")
	}
	if position < 0 || position >= len(g.CurrentWord) {
		return fmt.Errorf("invalid position: must be 0-3")
	}

	newWord := g.CurrentWord
	runes := []rune(newWord)
	runes[position] = newChar
	newWord = string(runes)
	newWord = toUpper(newWord)

	if !g.IsValidWord(newWord) {
		return fmt.Errorf("%s is not a valid word", newWord)
	}

	if g.hasBeenUsed(newWord) {
		return fmt.Errorf("%s has already been used", newWord)
	}

	if g.CountDifferences(g.CurrentWord, newWord) != 1 {
		return fmt.Errorf("must change exactly one letter")
	}

	g.CurrentWord = newWord
	g.WordHistory = append(g.WordHistory, newWord)
	g.Turn = (g.Turn + 1) % 2

	return nil
}

func (g *GameState) MakeMove(newWord string) error {
	if g.GameOver {
		return fmt.Errorf("game is over")
	}

	newWord = toUpper(newWord)

	if !g.IsValidWord(newWord) {
		return fmt.Errorf("%s is not a valid word", newWord)
	}

	if g.hasBeenUsed(newWord) {
		return fmt.Errorf("%s has already been used", newWord)
	}

	if g.CountDifferences(g.CurrentWord, newWord) != 1 {
		return fmt.Errorf("must change exactly one letter")
	}

	g.CurrentWord = newWord
	g.WordHistory = append(g.WordHistory, newWord)
	g.Turn = (g.Turn + 1) % 2

	return nil
}

func (g *GameState) hasBeenUsed(word string) bool {
	for _, w := range g.WordHistory {
		if w == word {
			return true
		}
	}
	return false
}

func (g *GameState) GetAvailableMoves() []string {
	var moves []string
	current := g.CurrentWord

	for pos := 0; pos < len(current); pos++ {
		for _, c := range "ABCDEFGHIJKLMNOPQRSTUVWXYZ" {
			if rune(current[pos]) == c {
				continue
			}
			testWord := current
			runes := []rune(testWord)
			runes[pos] = c
			testWord = string(runes)

			if g.IsValidWord(testWord) && !g.hasBeenUsed(testWord) {
				moves = append(moves, testWord)
			}
		}
	}

	return moves
}

func (g *GameState) HasValidMove() bool {
	return len(g.GetAvailableMoves()) > 0
}

func (g *GameState) EndTurn() {
	if !g.HasValidMove() {
		g.Winner = 1 - g.Turn
		g.GameOver = true
	}
}

func (g *GameState) GetWinner() int {
	return g.Winner
}

func (g *GameState) IsGameOver() bool {
	return g.GameOver
}

func (g *GameState) SetPlayerName(playerID int, name string) {
}

func (g *GameState) GetPlayerName(playerID int) string {
	if playerID == 0 {
		return "Player 1"
	}
	return "Player 2"
}

func toUpper(s string) string {
	result := ""
	for _, c := range s {
		if c >= 'a' && c <= 'z' {
			result += string(c - 'a' + 'A')
		} else {
			result += string(c)
		}
	}
	return result
}
