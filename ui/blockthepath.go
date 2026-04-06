package ui

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/md-shadhin-mia/go-games-ai/services/blockthepath"
	"github.com/rivo/tview"
)

func ShowBlockPathGame(pages *tview.Pages) {
	game := blockthepath.New()

	flex := tview.NewFlex().SetDirection(tview.FlexRow)

	header := tview.NewTextView().
		SetText("Block the Path - P1: Horizontally (Left→Right), P2: Vertically (Top→Bottom)").
		SetTextAlign(tview.AlignCenter).
		SetTextColor(tcell.ColorYellow)

	statusText := tview.NewTextView().
		SetTextAlign(tview.AlignCenter)

	gridText := tview.NewTextView().
		SetTextAlign(tview.AlignCenter).
		SetDynamicColors(true)

	updateGrid := func() {
		grid := game.GetGrid()
		text := "\n   | 0 | 1 | 2 | 3 | 4 | 5 | 6 |\n"
		text += "---+---+---+---+---+---+---+---+\n"

		for row := 0; row < 7; row++ {
			text += fmt.Sprintf(" %d |", row)
			for col := 0; col < 7; col++ {
				cell := grid[row][col]
				val := " . "
				switch cell.Type {
				case blockthepath.Wall:
					val = "[red] X [-]"
				case blockthepath.Path:
					val = "[green] * [-]"
				}
				text += " " + val + " |"
			}
			text += "\n---+---+---+---+---+---+---+---+\n"
		}
		gridText.SetText(text)
	}

	updateStatus := func() {
		turn := game.GetCurrentPlayer()
		turnName := "Horizontal Player (P1)"
		if turn == 1 {
			turnName = "Vertical Player (P2)"
		}

		status := fmt.Sprintf("Current Turn: %s\n", turnName)

		if game.IsGameOver() {
			winner := game.GetWinner()
			if winner == 0 {
				status += "\n[blue]Horizontal Player Wins![-]"
			} else {
				status += "\n[red]Vertical Player Wins![-]"
			}
		}

		statusText.SetText(status)
	}

	updateGrid()
	updateStatus()

	inputField := tview.NewInputField().
		SetPlaceholder("Enter row,col (e.g., 3,3)").
		SetLabel("Place wall: ")

	buttonBar := tview.NewFlex().SetDirection(tview.FlexColumn)

	placeBtn := tview.NewButton("Place Wall").SetSelectedFunc(func() {
		text := inputField.GetText()
		var row, col int
		_, err := fmt.Sscanf(text, "%d,%d", &row, &col)
		if err != nil {
			statusText.SetText("Invalid format. Use row,col (e.g., 3,3)")
			return
		}

		err = game.PlaceWall(row, col)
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

	buttonBar.AddItem(placeBtn, 0, 1, false)
	buttonBar.AddItem(backBtn, 0, 1, false)

	flex.AddItem(header, 1, 0, false)
	flex.AddItem(statusText, 2, 0, false)
	flex.AddItem(gridText, 16, 0, false)
	flex.AddItem(inputField, 1, 0, true)
	flex.AddItem(buttonBar, 1, 0, false)

	flex.SetBorder(true).SetTitle(" Block the Path ")

	addPage(pages, "blockthepath", flex)
	pages.SwitchToPage("blockthepath")
}
