package reversetictactoe

import "fmt"

type Player int

const (
	Empty Player = iota
	X
	O
)

type GameState struct {
	Grid     [3][3]Player
	Turn     int
	Winner   int
	GameOver bool
}

func New() *GameState {
	grid := [3][3]Player{}
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			grid[i][j] = Empty
		}
	}

	return &GameState{
		Grid:     grid,
		Turn:     0,
		Winner:   -1,
		GameOver: false,
	}
}

func (g *GameState) Init() *GameState {
	return New()
}

func (g *GameState) GetGrid() [3][3]Player {
	return g.Grid
}

func (g *GameState) GetCell(row, col int) Player {
	if row >= 0 && row < 3 && col >= 0 && col < 3 {
		return g.Grid[row][col]
	}
	return Empty
}

func (g *GameState) GetCurrentPlayer() int {
	return g.Turn
}

func (g *GameState) GetPlayerSymbol() string {
	if g.Turn == 0 {
		return "X"
	}
	return "O"
}

func (g *GameState) MakeMove(row, col int) error {
	if g.GameOver {
		return fmt.Errorf("game is over")
	}
	if row < 0 || row >= 3 || col < 0 || col >= 3 {
		return fmt.Errorf("invalid cell position")
	}
	if g.Grid[row][col] != Empty {
		return fmt.Errorf("cell already occupied")
	}

	playerSymbol := X
	if g.Turn == 1 {
		playerSymbol = O
	}
	g.Grid[row][col] = playerSymbol

	if g.hasThreeInRow(g.Turn) {
		g.Winner = 1 - g.Turn
		g.GameOver = true
		return nil
	}

	if g.isBoardFull() {
		g.GameOver = true
		return nil
	}

	g.Turn = (g.Turn + 1) % 2
	return nil
}

func (g *GameState) hasThreeInRow(playerID int) bool {
	symbol := X
	if playerID == 1 {
		symbol = O
	}

	for i := 0; i < 3; i++ {
		if g.Grid[i][0] == symbol && g.Grid[i][1] == symbol && g.Grid[i][2] == symbol {
			return true
		}
		if g.Grid[0][i] == symbol && g.Grid[1][i] == symbol && g.Grid[2][i] == symbol {
			return true
		}
	}

	if g.Grid[0][0] == symbol && g.Grid[1][1] == symbol && g.Grid[2][2] == symbol {
		return true
	}
	if g.Grid[0][2] == symbol && g.Grid[1][1] == symbol && g.Grid[2][0] == symbol {
		return true
	}

	return false
}

func (g *GameState) isBoardFull() bool {
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if g.Grid[i][j] == Empty {
				return false
			}
		}
	}
	return true
}

func (g *GameState) HasForcedMove() bool {
	currentSymbol := X
	if g.Turn == 1 {
		currentSymbol = O
	}

	moves := g.getAvailableMoves()
	for _, move := range moves {
		testGrid := g.copyGrid()
		testGrid[move.Row][move.Col] = currentSymbol
		if g.checkThreeInRowForSymbol(testGrid, currentSymbol) {
			return true
		}
	}
	return false
}

type Move struct {
	Row int
	Col int
}

func (g *GameState) getAvailableMoves() []Move {
	var moves []Move
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if g.Grid[i][j] == Empty {
				moves = append(moves, Move{Row: i, Col: j})
			}
		}
	}
	return moves
}

func (g *GameState) copyGrid() [3][3]Player {
	var newGrid [3][3]Player
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			newGrid[i][j] = g.Grid[i][j]
		}
	}
	return newGrid
}

func (g *GameState) checkThreeInRowForSymbol(grid [3][3]Player, symbol Player) bool {
	for i := 0; i < 3; i++ {
		if grid[i][0] == symbol && grid[i][1] == symbol && grid[i][2] == symbol {
			return true
		}
		if grid[0][i] == symbol && grid[1][i] == symbol && grid[2][i] == symbol {
			return true
		}
	}

	if grid[0][0] == symbol && grid[1][1] == symbol && grid[2][2] == symbol {
		return true
	}
	if grid[0][2] == symbol && grid[1][1] == symbol && grid[2][0] == symbol {
		return true
	}

	return false
}

func (g *GameState) GetForcedMoves() []Move {
	currentSymbol := X
	if g.Turn == 1 {
		currentSymbol = O
	}

	var forcedMoves []Move
	moves := g.getAvailableMoves()
	for _, move := range moves {
		testGrid := g.copyGrid()
		testGrid[move.Row][move.Col] = currentSymbol
		if g.checkThreeInRowForSymbol(testGrid, currentSymbol) {
			forcedMoves = append(forcedMoves, move)
		}
	}
	return forcedMoves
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
		return "X Player"
	}
	return "O Player"
}
