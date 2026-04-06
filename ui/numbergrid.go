package ui

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/md-shadhin-mia/go-games-ai/services/numbergrid"
	"github.com/rivo/tview"
)

func ShowNumberGridGame(pages *tview.Pages) {
	game := numbergrid.New()

	flex := tview.NewFlex().SetDirection(tview.FlexRow)

	header := tview.NewTextView().
		SetText("Number Grid Capture - First to claim 5 numbers wins!").
		SetTextAlign(tview.AlignCenter).
		SetTextColor(tcell.ColorYellow)

	statusText := tview.NewTextView().
		SetTextAlign(tview.AlignCenter)

	updateStatus := func() {
		player := game.GetCurrentPlayer()
		p1Claims := game.GetClaimedNumbers(0)
		p2Claims := game.GetClaimedNumbers(1)

		status := fmt.Sprintf("\n[blue]Player 1[-]: %d claims %v\n", len(p1Claims), p1Claims)
		status += fmt.Sprintf("[red]Player 2[-]: %d claims %v\n\n", len(p2Claims), p2Claims)
		status += fmt.Sprintf("Current Turn: %s\n", player.Name)

		if game.IsGameOver() {
			winner := game.GetWinner()
			if winner == 0 {
				status += "\n[blue]Player 1 Wins![-]"
			} else {
				status += "\n[red]Player 2 Wins![-]"
			}
		}

		statusText.SetText(status)
	}

	gridText := tview.NewTextView().
		SetTextAlign(tview.AlignCenter).
		SetDynamicColors(true)

	updateGrid := func() {
		grid := game.GetGrid()
		text := "\n   | 0 | 1 | 2 | 3 | 4 |\n"
		text += "---+---+---+---+---+---+\n"

		for row := 0; row < 5; row++ {
			text += fmt.Sprintf(" %d |", row)
			for col := 0; col < 5; col++ {
				cell := grid[row][col]
				val := fmt.Sprintf("%2d", cell.Value)
				if cell.Claimed {
					if cell.ClaimedBy == 0 {
						val = "[blue]" + val + "*[-]"
					} else {
						val = "[red]" + val + "*[-]"
					}
				}
				text += " " + val + " |"
			}
			text += "\n---+---+---+---+---+---+\n"
		}
		gridText.SetText(text)
	}

	updateGrid()
	updateStatus()

	inputField := tview.NewInputField().
		SetPlaceholder("Enter row,col (e.g., 2,3)").
		SetLabel("Select cell: ")

	equationField := tview.NewInputField().
		SetPlaceholder("Enter equation (e.g., 5+7=12)").
		SetLabel("Equation: ")

	equationLabel := tview.NewTextView().
		SetText("After claiming, enter equation using your claimed numbers").
		SetTextColor(tcell.ColorYellow)

	actionInfo := tview.NewTextView().
		SetText("Step 1: Select cell → Step 2: Enter equation").
		SetTextAlign(tview.AlignCenter)

	buttonBar := tview.NewFlex().SetDirection(tview.FlexColumn)

	claimBtn := tview.NewButton("Claim Cell").SetSelectedFunc(func() {
		text := inputField.GetText()
		var row, col int
		_, err := fmt.Sscanf(text, "%d,%d", &row, &col)
		if err != nil {
			statusText.SetText("Invalid format. Use row,col (e.g., 2,3)")
			return
		}

		err = game.ClaimCell(row, col)
		if err != nil {
			statusText.SetText(fmt.Sprintf("Error: %v", err))
			return
		}

		updateGrid()

		if game.IsGameOver() {
			updateStatus()
			return
		}

		player := game.GetCurrentPlayer()
		claims := player.Claims
		if len(claims) >= 2 {
			eq := equationField.GetText()
			err = game.ValidateEquation(eq)
			if err != nil {
				statusText.SetText(fmt.Sprintf("Equation invalid: %v\nYour claims: %v", err, claims))
				return
			}
			statusText.SetText("Equation valid!")
			equationField.SetText("")
		}

		updateStatus()
	})

	backBtn := tview.NewButton("← Back to Menu").SetSelectedFunc(func() {
		pages.SwitchToPage("main")
	})

	buttonBar.AddItem(claimBtn, 0, 1, false)
	buttonBar.AddItem(backBtn, 0, 1, false)

	flex.AddItem(header, 1, 0, false)
	flex.AddItem(statusText, 4, 0, false)
	flex.AddItem(gridText, 10, 0, false)
	flex.AddItem(actionInfo, 1, 0, false)
	flex.AddItem(inputField, 1, 0, true)
	flex.AddItem(equationLabel, 1, 0, false)
	flex.AddItem(equationField, 1, 0, false)
	flex.AddItem(buttonBar, 1, 0, false)

	flex.SetBorder(true).SetTitle(" Number Grid Capture ")

	addPage(pages, "numbergrid", flex)
	pages.SwitchToPage("numbergrid")
}

func addPage(pages *tview.Pages, name string, item tview.Primitive) {
	if pages.HasPage(name) {
		pages.RemovePage(name)
	}
	pages.AddPage(name, item, true, false)
}
