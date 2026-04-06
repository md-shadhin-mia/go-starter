package minesweeperduel

import (
	"fmt"
	"math/rand"
)

type CellState int

const (
	Hidden CellState = iota
	Revealed
	Mine
	Guessed
)

type Cell struct {
	State    CellState
	IsMine   bool
	Neighbor int
}

type GameState struct {
	Grid     [6][6]Cell
	Lives    [2]int
	Turn     int
	Winner   int
	GameOver bool
	Phase    string
}

func New() *GameState {
	grid := [6][6]Cell{}
	mines := generateMines(10)

	for _, m := range mines {
		grid[m.Row][m.Col].IsMine = true
	}

	for i := 0; i < 6; i++ {
		for j := 0; j < 6; j++ {
			if !grid[i][j].IsMine {
				grid[i][j].Neighbor = countNeighbors(grid, i, j)
			}
			grid[i][j].State = Hidden
		}
	}

	return &GameState{
		Grid:     grid,
		Lives:    [2]int{3, 3},
		Turn:     0,
		Winner:   -1,
		GameOver: false,
		Phase:    "reveal",
	}
}

type MinePos struct {
	Row int
	Col int
}

func generateMines(count int) []MinePos {
	var mines []MinePos
	positions := make(map[int]bool)

	for len(mines) < count {
		pos := rand.Intn(36)
		if !positions[pos] {
			positions[pos] = true
			mines = append(mines, MinePos{Row: pos / 6, Col: pos % 6})
		}
	}

	return mines
}

func countNeighbors(grid [6][6]Cell, row, col int) int {
	count := 0
	for i := row - 1; i <= row+1; i++ {
		for j := col - 1; j <= col+1; j++ {
			if i >= 0 && i < 6 && j >= 0 && j < 6 && grid[i][j].IsMine {
				count++
			}
		}
	}
	return count
}

func (g *GameState) Init() *GameState {
	return New()
}

func (g *GameState) GetGrid() [6][6]Cell {
	return g.Grid
}

func (g *GameState) GetCell(row, col int) *Cell {
	if row >= 0 && row < 6 && col >= 0 && col < 6 {
		return &g.Grid[row][col]
	}
	return nil
}

func (g *GameState) GetCurrentPlayer() int {
	return g.Turn
}

func (g *GameState) GetPhase() string {
	return g.Phase
}

func (g *GameState) GetLives() [2]int {
	return g.Lives
}

func (g *GameState) GetPlayerLives(playerID int) int {
	if playerID >= 0 && playerID < 2 {
		return g.Lives[playerID]
	}
	return 0
}

func (g *GameState) RevealCell(row, col int) error {
	if g.GameOver {
		return fmt.Errorf("game is over")
	}
	if g.Phase != "reveal" {
		return fmt.Errorf("not in reveal phase")
	}
	if row < 0 || row >= 6 || col < 0 || col >= 6 {
		return fmt.Errorf("invalid cell position")
	}
	if g.Grid[row][col].State != Hidden {
		return fmt.Errorf("cell already revealed or guessed")
	}

	if g.Grid[row][col].IsMine {
		g.Winner = 1 - g.Turn
		g.GameOver = true
		return fmt.Errorf("you hit a mine! game over")
	}

	g.Grid[row][col].State = Revealed
	g.Phase = "guess"

	return nil
}

func (g *GameState) GuessMine(row, col int) error {
	if g.GameOver {
		return fmt.Errorf("game is over")
	}
	if g.Phase != "guess" {
		return fmt.Errorf("not in guess phase")
	}
	if row < 0 || row >= 6 || col < 0 || col >= 6 {
		return fmt.Errorf("invalid cell position")
	}
	if g.Grid[row][col].State != Hidden {
		return fmt.Errorf("cell already revealed or guessed")
	}

	opponent := 1 - g.Turn

	if g.Grid[row][col].IsMine {
		g.Lives[opponent]--
		g.Grid[row][col].State = Guessed

		if g.Lives[opponent] <= 0 {
			g.Winner = g.Turn
			g.GameOver = true
			return nil
		}
	} else {
		g.Grid[row][col].State = Guessed
	}

	g.Turn = opponent
	g.Phase = "reveal"

	return nil
}

func (g *GameState) GetRevealedCells() [][2]int {
	var revealed [][2]int
	for i := 0; i < 6; i++ {
		for j := 0; j < 6; j++ {
			if g.Grid[i][j].State == Revealed {
				revealed = append(revealed, [2]int{i, j})
			}
		}
	}
	return revealed
}

func (g *GameState) GetHiddenCells() [][2]int {
	var hidden [][2]int
	for i := 0; i < 6; i++ {
		for j := 0; j < 6; j++ {
			if g.Grid[i][j].State == Hidden {
				hidden = append(hidden, [2]int{i, j})
			}
		}
	}
	return hidden
}

func (g *GameState) GetGuessedCells() [][2]int {
	var guessed [][2]int
	for i := 0; i < 6; i++ {
		for j := 0; j < 6; j++ {
			if g.Grid[i][j].State == Guessed {
				guessed = append(guessed, [2]int{i, j})
			}
		}
	}
	return guessed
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
