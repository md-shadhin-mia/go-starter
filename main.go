package main

import (
	"github.com/md-shadhin-mia/go-games-ai/ui"
	"github.com/rivo/tview"
)

var app *tview.Application
var pages *tview.Pages

func main() {
	app = tview.NewApplication()
	pages = tview.NewPages()
	app.EnableMouse(true)

	mainMenu := createMainMenu()

	pages.AddPage("main", mainMenu, true, true)

	app.SetRoot(pages, true)

	if err := app.Run(); err != nil {
		panic(err)
	}
}

func createMainMenu() *tview.List {
	list := tview.NewList()
	list.SetBorder(true).SetTitle(" Game Collection ")
	list.AddItem("Number Grid Capture", "First to claim 5 numbers with valid equations", '1', func() {
		ui.ShowNumberGridGame(pages)
	})
	list.AddItem("Block the Path", "Block your opponent's path on a 7x7 grid", '2', func() {
		ui.ShowBlockPathGame(pages)
	})
	list.AddItem("Reverse Tic-Tac-Toe", "Misère version - avoid getting 3 in a row!", '3', func() {
		ui.ShowReverseTicTacToeGame(pages)
	})
	list.AddItem("Word Bridge", "Change one letter to make new words", '4', func() {
		ui.ShowWordBridgeGame(pages)
	})
	list.AddItem("Minesweeper Duel", "Reveal cells and guess opponent's mines", '5', func() {
		ui.ShowMinesweeperDuelGame(pages)
	})
	list.AddItem("Exit", "Close the application", 'q', func() {
		app.Stop()
	})
	list.SetSelectedFunc(func(index int, mainText, secondaryText string, shortcut rune) {
		switch index {
		case 0:
			ui.ShowNumberGridGame(pages)
		case 1:
			ui.ShowBlockPathGame(pages)
		case 2:
			ui.ShowReverseTicTacToeGame(pages)
		case 3:
			ui.ShowWordBridgeGame(pages)
		case 4:
			ui.ShowMinesweeperDuelGame(pages)
		case 5:
			app.Stop()
		}
	})
	return list
}
