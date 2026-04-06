package ui

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/md-shadhin-mia/go-games-ai/services/reversetictactoe"
	"github.com/rivo/tview"
)

func ShowReverseTicTacToeGame(pages *tview.Pages) {
	game := reversetictactoe.New()

	flex := tview.NewFlex().SetDirection(tview.FlexRow)

	header := tview.NewTextView().
		SetText("Reverse Tic-Tac-Toe (Misère) - Get 3 in a row to LOSE!").
		SetTextAlign(tview.AlignCenter).
		SetTextColor(tcell.ColorYellow)

	statusText := tview.NewTextView().
		SetTextAlign(tview.AlignCenter)

	gridText := tview.NewTextView().
		SetTextAlign(tview.AlignCenter).
		SetDynamicColors(true)

	updateGrid := func() {
		grid := game.GetGrid()
		text := "\n   | 0 | 1 | 2 |\n"
		text += "---+---+---+---+\n"

		for row := 0; row < 3; row++ {
			text += fmt.Sprintf(" %d |", row)
			for col := 0; col < 3; col++ {
				cell := grid[row][col]
				val := " . "
				switch cell {
				case reversetictactoe.X:
					val = "[blue] X [-]"
				case reversetictactoe.O:
					val = "[red] O [-]"
				}
				text += " " + val + " |"
			}
			text += "\n---+---+---+---+\n"
		}
		gridText.SetText(text)
	}

	updateStatus := func() {
		turn := game.GetCurrentPlayer()
		symbol := "X"
		if turn == 1 {
			symbol = "O"
		}

		status := fmt.Sprintf("Current Turn: %s\n", symbol)

		if game.HasForcedMove() {
			moves := game.GetForcedMoves()
			status += fmt.Sprintf("\n[yellow]FORCED! You must play one of these: %v[-]\n", moves)
		}

		if game.IsGameOver() {
			winner := game.GetWinner()
			if winner == 0 {
				status += "\n[blue]X Wins! (O got 3 in a row)[-]"
			} else {
				status += "\n[red]O Wins! (X got 3 in a row)[-]"
			}
		}

		statusText.SetText(status)
	}

	updateGrid()
	updateStatus()

	inputField := tview.NewInputField().
		SetPlaceholder("Enter row,col (e.g., 1,1)").
		SetLabel("Place mark: ")

	buttonBar := tview.NewFlex().SetDirection(tview.FlexColumn)

	moveBtn := tview.NewButton("Place Mark").SetSelectedFunc(func() {
		text := inputField.GetText()
		var row, col int
		_, err := fmt.Sscanf(text, "%d,%d", &row, &col)
		if err != nil {
			statusText.SetText("Invalid format. Use row,col (e.g., 1,1)")
			return
		}

		err = game.MakeMove(row, col)
		if err != nil {
			statusText.SetText(fmt.Sprintf("Error: %v", err))
			return
		}

		updateGrid()
		updateStatus()
	})

	backBtn := tview.NewButton("← Back to Menu").SetSelectedFunc(func() {
		pages.SwitchToPage("main")
	})

	buttonBar.AddItem(moveBtn, 0, 1, false)
	buttonBar.AddItem(backBtn, 0, 1, false)

	flex.AddItem(header, 1, 0, false)
	flex.AddItem(statusText, 3, 0, false)
	flex.AddItem(gridText, 8, 0, false)
	flex.AddItem(inputField, 1, 0, true)
	flex.AddItem(buttonBar, 1, 0, false)

	flex.SetBorder(true).SetTitle(" Reverse Tic-Tac-Toe ")

	addPage(pages, "reversetictactoe", flex)
	pages.SwitchToPage("reversetictactoe")
}
