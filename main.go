package main

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type Profile struct {
	ID    int
	Name  string
	Email string
	Age   string
	Phone string
}

var profiles []Profile
var nextID int = 1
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
	list.SetBorder(true).SetTitle(" User Profile Manager ")
	list.AddItem("Add New Profile", "Create a new user profile", '1', func() {
		showAddProfileForm()
	})
	list.AddItem("View All Profiles", "Browse all saved profiles", '2', func() {
		showProfileList()
	})
	list.AddItem("Search Profile", "Find a profile by name", '3', func() {
		showSearch()
	})
	list.AddItem("Exit", "Close the application", 'q', func() {
		app.Stop()
	})
	list.SetSelectedFunc(func(index int, mainText, secondaryText string, shortcut rune) {
		switch index {
		case 0:
			showAddProfileForm()
		case 1:
			showProfileList()
		case 2:
			showSearch()
		case 3:
			app.Stop()
		}
	})
	return list
}

func addPage(name string, item tview.Primitive) {
	if pages.HasPage(name) {
		pages.RemovePage(name)
	}
	pages.AddPage(name, item, true, false)
}

func showAddProfileForm() {
	form := tview.NewForm()

	var nameField, emailField, ageField, phoneField *tview.InputField

	nameField = tview.NewInputField().SetPlaceholder("Enter name")
	emailField = tview.NewInputField().SetPlaceholder("Enter email")
	ageField = tview.NewInputField().SetPlaceholder("Enter age")
	phoneField = tview.NewInputField().SetPlaceholder("Enter phone")

	form.AddFormItem(nameField)
	form.AddFormItem(emailField)
	form.AddFormItem(ageField)
	form.AddFormItem(phoneField)

	form.AddButton("Save", func() {
		name := nameField.GetText()
		email := emailField.GetText()
		age := ageField.GetText()
		phone := phoneField.GetText()

		if name == "" {
			showError("Name is required", "add")
			return
		}

		profile := Profile{
			ID:    nextID,
			Name:  name,
			Email: email,
			Age:   age,
			Phone: phone,
		}
		profiles = append(profiles, profile)
		nextID++

		showStatus("Profile added successfully!", "main", true)
	})
	form.AddButton("Cancel", func() {
		pages.SwitchToPage("main")
	})

	form.SetBorder(true).SetTitle(" Add New Profile ")
	form.SetTitleAlign(tview.AlignLeft)

	addPage("add", form)
	pages.SwitchToPage("add")
}

func showProfileList() {
	if len(profiles) == 0 {
		flex := tview.NewFlex().SetDirection(tview.FlexRow)
		text := tview.NewTextView().
			SetText("No profiles found.").
			SetTextAlign(tview.AlignCenter)
		backBtn := tview.NewButton("← Back to Menu").SetSelectedFunc(func() {
			pages.SwitchToPage("main")
		})
		flex.AddItem(text, 0, 1, false)
		flex.AddItem(backBtn, 1, 0, true)
		flex.SetBorder(true).SetTitle(" All Profiles ")
		addPage("list", flex)
		pages.SwitchToPage("list")
		return
	}

	list := tview.NewList()
	for _, p := range profiles {
		p := p
		list.AddItem(p.Name, fmt.Sprintf("%s | %s", p.Email, p.Age), 0, func() {
			showProfileDetail(p)
		})
	}

	list.AddItem("← Back to Menu", "Return to main menu", 0, func() {
		pages.SwitchToPage("main")
	})

	flex := tview.NewFlex().SetDirection(tview.FlexRow)
	flex.AddItem(list, 0, 1, true)

	addPage("list", flex)
	pages.SwitchToPage("list")
}

func showProfileDetail(p Profile) {
	text := fmt.Sprintf(`Name:  %s
Email: %s
Age:   %s
Phone: %s`, p.Name, p.Email, p.Age, p.Phone)

	form := tview.NewForm()
	form.AddTextView("", text, 40, 6, true, false)

	form.AddButton("Edit", func() {
		showEditProfileForm(p)
	})
	form.AddButton("Delete", func() {
		deleteProfile(p.ID)
		showStatus("Profile deleted!", "main", true)
	})
	form.AddButton("← Back", func() {
		showProfileList()
	})

	form.SetBorder(true).SetTitle(fmt.Sprintf(" Profile: %s ", p.Name))
	addPage("detail", form)
	pages.SwitchToPage("detail")
}

func showEditProfileForm(p Profile) {
	form := tview.NewForm()

	var nameField, emailField, ageField, phoneField *tview.InputField

	nameField = tview.NewInputField().SetPlaceholder("Enter name").SetText(p.Name)
	emailField = tview.NewInputField().SetPlaceholder("Enter email").SetText(p.Email)
	ageField = tview.NewInputField().SetPlaceholder("Enter age").SetText(p.Age)
	phoneField = tview.NewInputField().SetPlaceholder("Enter phone").SetText(p.Phone)

	form.AddFormItem(nameField)
	form.AddFormItem(emailField)
	form.AddFormItem(ageField)
	form.AddFormItem(phoneField)

	form.AddButton("Update", func() {
		name := nameField.GetText()
		email := emailField.GetText()
		age := ageField.GetText()
		phone := phoneField.GetText()

		if name == "" {
			showError("Name is required", "edit")
			return
		}

		for i, profile := range profiles {
			if profile.ID == p.ID {
				profiles[i].Name = name
				profiles[i].Email = email
				profiles[i].Age = age
				profiles[i].Phone = phone
				break
			}
		}

		showStatus("Profile updated!", "main", true)
	})
	form.AddButton("Cancel", func() {
		showProfileDetail(p)
	})

	flex := tview.NewFlex().SetDirection(tview.FlexRow)
	flex.AddItem(form, 0, 1, true)

	flex.SetBorder(true).SetTitle(" Edit Profile ")
	addPage("edit", flex)
	pages.SwitchToPage("edit")
}

func showSearch() {
	inputField := tview.NewInputField().
		SetPlaceholder("Enter name to search...").
		SetFieldTextColor(tcell.ColorYellow)

	resultList := tview.NewList()

	flex := tview.NewFlex().SetDirection(tview.FlexRow)
	flex.AddItem(inputField, 3, 0, true)
	flex.AddItem(resultList, 0, 1, false)

	form := tview.NewForm()
	form.AddButton("Search", func() {
		text := inputField.GetText()
		resultList.Clear()
		matched := false
		for _, p := range profiles {
			if strings.Contains(strings.ToLower(p.Name), strings.ToLower(text)) {
				p := p
				resultList.AddItem(p.Name, fmt.Sprintf("%s | %s", p.Email, p.Phone), 0, func() {
					showProfileDetail(p)
				})
				matched = true
			}
		}
		if !matched {
			resultList.AddItem("No results found", "", 0, nil)
		}
		resultList.AddItem("← Back to Menu", "Return to main menu", 0, func() {
			pages.SwitchToPage("main")
		})
		app.SetFocus(resultList)
	})
	form.AddButton("← Back to Menu", func() {
		pages.SwitchToPage("main")
	})

	container := tview.NewFlex().SetDirection(tview.FlexRow)
	container.AddItem(flex, 0, 1, true)
	container.AddItem(form, 3, 0, false)

	container.SetBorder(true).SetTitle(" Search Profile ")
	addPage("search", container)
	pages.SwitchToPage("search")
}

func showStatus(msg, goPage string, isSuccess bool) {
	var color tcell.Color
	if isSuccess {
		color = tcell.ColorGreen
	} else {
		color = tcell.ColorRed
	}

	flex := tview.NewFlex().SetDirection(tview.FlexRow)
	text := tview.NewTextView().
		SetText(msg).
		SetTextColor(color).
		SetTextAlign(tview.AlignCenter)
	backBtn := tview.NewButton("OK").SetSelectedFunc(func() {
		pages.SwitchToPage(goPage)
	})
	flex.AddItem(text, 0, 1, false)
	flex.AddItem(backBtn, 1, 0, true)
	flex.SetBorder(true).SetTitle(" Status ")

	addPage("status", flex)
	pages.SwitchToPage("status")
}

func showError(msg, goPage string) {
	flex := tview.NewFlex().SetDirection(tview.FlexRow)
	text := tview.NewTextView().
		SetText(msg).
		SetTextColor(tcell.ColorRed).
		SetTextAlign(tview.AlignCenter)
	backBtn := tview.NewButton("OK").SetSelectedFunc(func() {
		pages.SwitchToPage(goPage)
	})
	flex.AddItem(text, 0, 1, false)
	flex.AddItem(backBtn, 1, 0, true)
	flex.SetBorder(true).SetTitle(" Error ")

	addPage("error", flex)
	pages.SwitchToPage("error")
}

func deleteProfile(id int) {
	for i, p := range profiles {
		if p.ID == id {
			profiles = append(profiles[:i], profiles[i+1:]...)
			return
		}
	}
}
