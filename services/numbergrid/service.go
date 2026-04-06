package numbergrid

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"
)

type Cell struct {
	Value     int
	Claimed   bool
	ClaimedBy int
}

type Player struct {
	ID     int
	Name   string
	Claims []int
}

type GameState struct {
	Grid     [5][5]Cell
	Players  [2]Player
	Turn     int
	Winner   int
	GameOver bool
}

func New() *GameState {
	grid := [5][5]Cell{}
	rand.Seed(int64(rand.Intn(10000)))

	for i := 0; i < 5; i++ {
		for j := 0; j < 5; j++ {
			grid[i][j].Value = rand.Intn(50) + 1
		}
	}

	return &GameState{
		Grid: grid,
		Players: [2]Player{
			{ID: 0, Name: "Player 1"},
			{ID: 1, Name: "Player 2"},
		},
		Turn:     0,
		Winner:   -1,
		GameOver: false,
	}
}

func (g *GameState) Init() *GameState {
	return New()
}

func (g *GameState) GetGrid() [5][5]Cell {
	return g.Grid
}

func (g *GameState) GetCurrentPlayer() *Player {
	return &g.Players[g.Turn]
}

func (g *GameState) GetOpponent() *Player {
	opponentIdx := (g.Turn + 1) % 2
	return &g.Players[opponentIdx]
}

func (g *GameState) GetCell(row, col int) *Cell {
	if row >= 0 && row < 5 && col >= 0 && col < 5 {
		return &g.Grid[row][col]
	}
	return nil
}

func (g *GameState) ClaimCell(row, col int) error {
	if g.GameOver {
		return fmt.Errorf("game is over")
	}
	if row < 0 || row >= 5 || col < 0 || col >= 5 {
		return fmt.Errorf("invalid cell position")
	}
	if g.Grid[row][col].Claimed {
		return fmt.Errorf("cell already claimed")
	}

	g.Grid[row][col].Claimed = true
	g.Grid[row][col].ClaimedBy = g.Turn
	g.Players[g.Turn].Claims = append(g.Players[g.Turn].Claims, g.Grid[row][col].Value)

	if len(g.Players[g.Turn].Claims) >= 5 {
		g.Winner = g.Turn
		g.GameOver = true
	}

	g.Turn = (g.Turn + 1) % 2
	return nil
}

func (g *GameState) ValidateEquation(equation string) error {
	equation = strings.TrimSpace(equation)
	equation = strings.ReplaceAll(equation, " ", "")

	if len(g.Players[g.Turn].Claims) < 2 {
		return fmt.Errorf("need at least 2 claimed numbers to form equation")
	}

	parts := strings.Split(equation, "=")
	if len(parts) != 2 {
		return fmt.Errorf("equation must contain exactly one '='")
	}

	leftSide := parts[0]
	rightSide := parts[1]

	rightVal, err := strconv.Atoi(rightSide)
	if err != nil {
		return fmt.Errorf("right side must be a number")
	}

	claimedNums := g.Players[g.Turn].Claims
	if !contains(claimedNums, rightVal) {
		return fmt.Errorf("right side %d must be one of your claimed numbers: %v", rightVal, claimedNums)
	}

	result := evaluateExpression(leftSide)
	if result == math.MaxInt {
		return fmt.Errorf("invalid expression: %s", leftSide)
	}

	if result != rightVal {
		return fmt.Errorf("equation is incorrect: %s = %d (expected %d)", equation, result, rightVal)
	}

	return nil
}

func contains(slice []int, val int) bool {
	for _, v := range slice {
		if v == val {
			return true
		}
	}
	return false
}

func evaluateExpression(expr string) int {
	expr = strings.ReplaceAll(expr, " ", "")

	if strings.Contains(expr, "+") {
		parts := strings.Split(expr, "+")
		a, _ := strconv.Atoi(parts[0])
		b, _ := strconv.Atoi(parts[1])
		return a + b
	}
	if strings.Contains(expr, "-") {
		parts := strings.Split(expr, "-")
		a, _ := strconv.Atoi(parts[0])
		b, _ := strconv.Atoi(parts[1])
		return a - b
	}
	if strings.Contains(expr, "*") {
		parts := strings.Split(expr, "*")
		a, _ := strconv.Atoi(parts[0])
		b, _ := strconv.Atoi(parts[1])
		return a * b
	}
	if strings.Contains(expr, "/") {
		parts := strings.Split(expr, "/")
		a, _ := strconv.Atoi(parts[0])
		b, _ := strconv.Atoi(parts[1])
		if b == 0 {
			return math.MaxInt
		}
		return a / b
	}

	val, err := strconv.Atoi(expr)
	if err != nil {
		return math.MaxInt
	}
	return val
}

func (g *GameState) GetClaimedNumbers(playerID int) []int {
	if playerID >= 0 && playerID < 2 {
		return g.Players[playerID].Claims
	}
	return nil
}

func (g *GameState) GetWinner() int {
	return g.Winner
}

func (g *GameState) IsGameOver() bool {
	return g.GameOver
}

func (g *GameState) GetScore(playerID int) int {
	if playerID >= 0 && playerID < 2 {
		return len(g.Players[playerID].Claims)
	}
	return 0
}

func (g *GameState) SetPlayerName(playerID int, name string) {
	if playerID >= 0 && playerID < 2 {
		g.Players[playerID].Name = name
	}
}

func (g *GameState) GetPlayerName(playerID int) string {
	if playerID >= 0 && playerID < 2 {
		return g.Players[playerID].Name
	}
	return ""
}
