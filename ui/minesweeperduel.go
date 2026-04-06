package ui

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/md-shadhin-mia/go-games-ai/services/minesweeperduel"
	"github.com/rivo/tview"
)

func ShowMinesweeperDuelGame(pages *tview.Pages) {
	game := minesweeperduel.New()

	flex := tview.NewFlex().SetDirection(tview.FlexRow)

	header := tview.NewTextView().
		SetText("Minesweeper Duel - 10 mines, 3 lives each. Don't hit a mine!").
		SetTextAlign(tview.AlignCenter).
		SetTextColor(tcell.ColorYellow)

	statusText := tview.NewTextView().
		SetTextAlign(tview.AlignCenter)

	gridText := tview.NewTextView().
		SetTextAlign(tview.AlignCenter).
		SetDynamicColors(true)

	updateGrid := func() {
		grid := game.GetGrid()
		text := "\n   | 0 | 1 | 2 | 3 | 4 | 5 |\n"
		text += "---+---+---+---+---+---+---+\n"

		for row := 0; row < 6; row++ {
			text += fmt.Sprintf(" %d |", row)
			for col := 0; col < 6; col++ {
				cell := grid[row][col]
				var val string
				switch cell.State {
				case minesweeperduel.Hidden:
					val = " . "
				case minesweeperduel.Revealed:
					if cell.Neighbor == 0 {
						val = "   "
					} else {
						val = fmt.Sprintf(" %d ", cell.Neighbor)
					}
				case minesweeperduel.Guessed:
					val = "[yellow] ? [-]"
				}
				text += " " + val + " |"
			}
			text += "\n---+---+---+---+---+---+---+\n"
		}
		gridText.SetText(text)
	}

	updateStatus := func() {
		turn := game.GetCurrentPlayer()
		phase := game.GetPhase()
		lives := game.GetLives()

		status := fmt.Sprintf("Current Turn: Player %d\n", turn+1)
		status += fmt.Sprintf("Phase: [yellow]%s[-]\n", phase)
		status += fmt.Sprintf("Lives - P1: %d | P2: %d\n", lives[0], lives[1])

		if game.IsGameOver() {
			winner := game.GetWinner()
			status += fmt.Sprintf("\n[green]Player %d Wins![-]\n", winner+1)
		}

		statusText.SetText(status)
	}

	updateGrid()
	updateStatus()

	inputField := tview.NewInputField().
		SetPlaceholder("Enter row,col (e.g., 2,3)").
		SetLabel("Select cell: ")

	buttonBar := tview.NewFlex().SetDirection(tview.FlexColumn)

	actionBtn := tview.NewButton("Reveal/Guess").SetSelectedFunc(func() {
		text := inputField.GetText()
		var row, col int
		_, err := fmt.Sscanf(text, "%d,%d", &row, &col)
		if err != nil {
			statusText.SetText("Invalid format. Use row,col (e.g., 2,3)")
			return
		}

		phase := game.GetPhase()
		var actionErr error

		if phase == "reveal" {
			actionErr = game.RevealCell(row, col)
		} else {
			actionErr = game.GuessMine(row, col)
		}

		if actionErr != nil {
			statusText.SetText(fmt.Sprintf("Error: %v", actionErr))
			return
		}

		updateGrid()
		updateStatus()
	})

	backBtn := tview.NewButton("← Back to Menu").SetSelectedFunc(func() {
		pages.SwitchToPage("main")
	})

	buttonBar.AddItem(actionBtn, 0, 1, false)
	buttonBar.AddItem(backBtn, 0, 1, false)

	flex.AddItem(header, 1, 0, false)
	flex.AddItem(statusText, 4, 0, false)
	flex.AddItem(gridText, 14, 0, false)
	flex.AddItem(inputField, 1, 0, true)
	flex.AddItem(buttonBar, 1, 0, false)

	flex.SetBorder(true).SetTitle(" Minesweeper Duel ")

	addPage(pages, "minesweeperduel", flex)
	pages.SwitchToPage("minesweeperduel")
}
