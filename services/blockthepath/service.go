package blockthepath

import "fmt"

type CellType int

const (
	Empty CellType = iota
	Wall
	Path
)

type PlayerType int

const (
	Horizontal PlayerType = iota
	Vertical
)

type Cell struct {
	Type CellType
	X    int
	Y    int
}

type GameState struct {
	Grid     [7][7]Cell
	Turn     int
	Winner   int
	GameOver bool
}

func New() *GameState {
	grid := [7][7]Cell{}
	for i := 0; i < 7; i++ {
		for j := 0; j < 7; j++ {
			grid[i][j] = Cell{Type: Empty, X: j, Y: i}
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

func (g *GameState) GetGrid() [7][7]Cell {
	return g.Grid
}

func (g *GameState) GetCell(row, col int) *Cell {
	if row >= 0 && row < 7 && col >= 0 && col < 7 {
		return &g.Grid[row][col]
	}
	return nil
}

func (g *GameState) GetCurrentPlayer() int {
	return g.Turn
}

func (g *GameState) GetPlayerType(playerID int) PlayerType {
	if playerID == 0 {
		return Horizontal
	}
	return Vertical
}

func (g *GameState) PlaceWall(row, col int) error {
	if g.GameOver {
		return fmt.Errorf("game is over")
	}
	if row < 0 || row >= 7 || col < 0 || col >= 7 {
		return fmt.Errorf("invalid cell position")
	}
	if g.Grid[row][col].Type != Empty {
		return fmt.Errorf("cell is not empty")
	}

	g.Grid[row][col].Type = Wall

	if g.checkWin(Horizontal) {
		g.Winner = 0
		g.GameOver = true
		return nil
	}
	if g.checkWin(Vertical) {
		g.Winner = 1
		g.GameOver = true
		return nil
	}

	g.Turn = (g.Turn + 1) % 2
	return nil
}

func (g *GameState) checkWin(playerType PlayerType) bool {
	if playerType == Horizontal {
		return g.hasPath(0, 0, 6, 6, true)
	}
	return g.hasPath(0, 0, 6, 6, false)
}

func (g *GameState) hasPath(startX, startY, endX, endY int, horizontal bool) bool {
	visited := make(map[string]bool)
	return g.dfsPath(startX, startY, endX, endY, horizontal, visited)
}

func (g *GameState) dfsPath(x, y, endX, endY int, horizontal bool, visited map[string]bool) bool {
	key := fmt.Sprintf("%d,%d", x, y)
	if visited[key] {
		return false
	}
	if x < 0 || x >= 7 || y < 0 || y >= 7 {
		return false
	}
	if g.Grid[y][x].Type == Wall {
		return false
	}

	visited[key] = true

	if x == endX && y == endY {
		return true
	}

	if horizontal {
		return g.dfsPath(x+1, y, endX, endY, horizontal, visited) ||
			g.dfsPath(x-1, y, endX, endY, horizontal, visited) ||
			g.dfsPath(x, y+1, endX, endY, horizontal, visited) ||
			g.dfsPath(x, y-1, endX, endY, horizontal, visited)
	}
	return g.dfsPath(x, y+1, endX, endY, horizontal, visited) ||
		g.dfsPath(x, y-1, endX, endY, horizontal, visited) ||
		g.dfsPath(x+1, y, endX, endY, horizontal, visited) ||
		g.dfsPath(x-1, y, endX, endY, horizontal, visited)
}

func (g *GameState) CheckPath(playerID int) bool {
	playerType := g.GetPlayerType(playerID)
	return g.checkWin(playerType)
}

func (g *GameState) GetWinner() int {
	return g.Winner
}

func (g *GameState) IsGameOver() bool {
	return g.GameOver
}

func (g *GameState) SetPlayerName(playerID int, name string) {
}

func (g *GameState) GetPlayerName(playerID string) string {
	if playerID == "0" {
		return "Horizontal Player"
	}
	return "Vertical Player"
}
