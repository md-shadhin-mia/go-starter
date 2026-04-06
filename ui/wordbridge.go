package ui

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/md-shadhin-mia/go-games-ai/services/wordbridge"
	"github.com/rivo/tview"
)

func ShowWordBridgeGame(pages *tview.Pages) {
	game := wordbridge.New()

	flex := tview.NewFlex().SetDirection(tview.FlexRow)

	header := tview.NewTextView().
		SetText("Word Bridge - Change one letter at a time to make new words").
		SetTextAlign(tview.AlignCenter).
		SetTextColor(tcell.ColorYellow)

	statusText := tview.NewTextView().
		SetTextAlign(tview.AlignCenter)

	wordDisplay := tview.NewTextView().
		SetTextAlign(tview.AlignCenter).
		SetTextColor(tcell.ColorGreen).
		SetText("Current: FISH")

	historyText := tview.NewTextView().
		SetTextAlign(tview.AlignCenter)

	updateStatus := func() {
		turn := game.GetCurrentPlayer()
		turnName := fmt.Sprintf("Player %d", turn+1)
		word := game.GetCurrentWord()

		status := fmt.Sprintf("Current Word: [green]%s[-]\n", word)
		status += fmt.Sprintf("Current Turn: %s\n", turnName)

		history := game.GetWordHistory()
		historyStr := "History: " + fmt.Sprintf("%v", history)
		historyText.SetText(historyStr)

		if game.IsGameOver() {
			winner := game.GetWinner()
			status += fmt.Sprintf("\n[yellow]Player %d Wins! (Opponent has no valid moves)[-]", winner+1)
		}

		statusText.SetText(status)
	}

	updateStatus()

	inputField := tview.NewInputField().
		SetPlaceholder("Enter new word (e.g., WISH)").
		SetLabel("New word: ")

	buttonBar := tview.NewFlex().SetDirection(tview.FlexColumn)

	moveBtn := tview.NewButton("Make Move").SetSelectedFunc(func() {
		newWord := inputField.GetText()
		if newWord == "" {
			statusText.SetText("Please enter a word")
			return
		}

		err := game.MakeMove(newWord)
		if err != nil {
			statusText.SetText(fmt.Sprintf("Error: %v", err))
			return
		}

		wordDisplay.SetText(fmt.Sprintf("Current: %s", game.GetCurrentWord()))
		updateStatus()

		if !game.HasValidMove() {
			game.EndTurn()
			updateStatus()
		}
	})

	backBtn := tview.NewButton("← Back to Menu").SetSelectedFunc(func() {
		pages.SwitchToPage("main")
	})

	buttonBar.AddItem(moveBtn, 0, 1, false)
	buttonBar.AddItem(backBtn, 0, 1, false)

	flex.AddItem(header, 1, 0, false)
	flex.AddItem(statusText, 3, 0, false)
	flex.AddItem(wordDisplay, 2, 0, false)
	flex.AddItem(historyText, 2, 0, false)
	flex.AddItem(inputField, 1, 0, true)
	flex.AddItem(buttonBar, 1, 0, false)

	flex.SetBorder(true).SetTitle(" Word Bridge ")

	addPage(pages, "wordbridge", flex)
	pages.SwitchToPage("wordbridge")
}
