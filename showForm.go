package main

import (
	"fmt"
	"strings"

	"favapps/app"

	"github.com/atotto/clipboard"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func showForm(index int) {
	name := ""
	cmd := ""
	description := ""
	cmdMac := ""
	cmdLinux := ""

	if index >= 0 && index < len(filteredIndices) {
		name = apps[filteredIndices[index]].Name
		cmd = apps[filteredIndices[index]].InstallCmd
		description = apps[filteredIndices[index]].Description
		cmdMac = apps[filteredIndices[index]].CmdMac
		cmdLinux = apps[filteredIndices[index]].CmdLinux
	}

	nameInput := tview.NewInputField().
		SetText(name).
		SetFieldBackgroundColor(tcell.ColorReset).SetFieldTextColor(tcell.ColorDefault)
	nameInput.SetBorder(true).SetTitle(fmt.Sprintf("[%s] Name ", titleColor)).SetTitleAlign(tview.AlignLeft)
	nameInput.SetFocusFunc(func() { nameInput.SetBorderColor(borderSelectedColor) })
	nameInput.SetBlurFunc(func() { nameInput.SetBorderColor(borderNormalColor) })

	cmdInput := tview.NewInputField().
		SetText(cmd).
		SetFieldBackgroundColor(tcell.ColorReset).SetFieldTextColor(tcell.ColorDefault)
	cmdInput.SetBorder(true).SetTitle(fmt.Sprintf("[%s] Install Cmd ", titleColor)).SetTitleAlign(tview.AlignLeft)
	cmdInput.SetFocusFunc(func() { cmdInput.SetBorderColor(borderSelectedColor) })
	cmdInput.SetBlurFunc(func() { cmdInput.SetBorderColor(borderNormalColor) })

	descInput := tview.NewTextArea().
		SetText(description, false).SetTextStyle(tcell.StyleDefault.Foreground(tcell.ColorDefault))
	descInput.SetBorder(true).SetTitle(fmt.Sprintf("[%s] Description [gray::-]│ [%s]<Ctrl+s> Save <Esc> Cancel ", titleColor, helpColor)).SetTitleAlign(tview.AlignLeft)
	descInput.SetFocusFunc(func() { descInput.SetBorderColor(borderSelectedColor) })
	descInput.SetBlurFunc(func() { descInput.SetBorderColor(borderNormalColor) })

	cmdMacInput := tview.NewInputField().
		SetText(cmdMac).
		SetFieldBackgroundColor(tcell.ColorReset).SetFieldTextColor(tcell.ColorDefault)
	cmdMacInput.SetBorder(true).SetTitle(fmt.Sprintf("[%s] Install Cmd (Mac) ", titleColor)).SetTitleAlign(tview.AlignLeft)
	cmdMacInput.SetFocusFunc(func() { cmdMacInput.SetBorderColor(borderSelectedColor) })
	cmdMacInput.SetBlurFunc(func() { cmdMacInput.SetBorderColor(borderNormalColor) })

	cmdLinuxInput := tview.NewInputField().
		SetText(cmdLinux).
		SetFieldBackgroundColor(tcell.ColorReset).SetFieldTextColor(tcell.ColorDefault)
	cmdLinuxInput.SetBorder(true).SetTitle(fmt.Sprintf("[%s] Install Cmd (Linux) ", titleColor)).SetTitleAlign(tview.AlignLeft)
	cmdLinuxInput.SetFocusFunc(func() { cmdLinuxInput.SetBorderColor(borderSelectedColor) })
	cmdLinuxInput.SetBlurFunc(func() { cmdLinuxInput.SetBorderColor(borderNormalColor) })

	errorText := tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignCenter)

	// Layout like lazygit commit message
	formFlex := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nameInput, 3, 1, true).
		AddItem(cmdInput, 3, 1, false).
		AddItem(cmdMacInput, 3, 1, false).
		AddItem(cmdLinuxInput, 3, 1, false).
		AddItem(descInput, 0, 1, false).
		AddItem(errorText, 2, 1, false)

	// Input capture for name input to handle Enter
	nameInput.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEnter {
			if nameInput.GetText() == "" {
				errorText.SetText("[red]Name cannot be empty")
				return nil
			}
			errorText.SetText("")
			tviewApp.SetFocus(cmdInput)
			return nil
		}
		return event
	})

	// Input capture for the form
	formFlex.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEsc {
			pages.RemovePage("form")
			return nil
		}
		// Ctrl+V to paste
		if event.Key() == tcell.KeyCtrlV {
			text, err := clipboard.ReadAll()
			if err != nil {
				errorText.SetText(fmt.Sprintf("[red]Paste failed: %v (install wl-clipboard/xclip)", err))
				return nil
			}
			if text != "" {
				errorText.SetText("")
				if nameInput.HasFocus() {
					nameInput.SetText(nameInput.GetText() + text)
				} else if cmdInput.HasFocus() {
					cmdInput.SetText(cmdInput.GetText() + text)
				} else if cmdMacInput.HasFocus() {
					cmdMacInput.SetText(cmdMacInput.GetText() + text)
				} else if cmdLinuxInput.HasFocus() {
					cmdLinuxInput.SetText(cmdLinuxInput.GetText() + text)
				} else if descInput.HasFocus() {
					descInput.SetText(descInput.GetText()+text, true)
				}
			}
			return nil
		}
		// Ctrl+S to save
		if event.Key() == tcell.KeyCtrlS {
			newName := nameInput.GetText()
			newCmd := cmdInput.GetText()
			newDesc := descInput.GetText()
			newCmdMac := cmdMacInput.GetText()
			newCmdLinux := cmdLinuxInput.GetText()
			if newName == "" {
				errorText.SetText("[red]Name cannot be empty")
				return nil
			}

			// Check for duplicate name
			for i, a := range apps {
				if index >= 0 && i == filteredIndices[index] {
					continue // skip current app when editing
				}
				if strings.EqualFold(a.Name, newName) {
					errorText.SetText("[red]Name already exists")
					return nil
				}
			}

			newApp := app.App{Name: newName, InstallCmd: newCmd, Description: newDesc, CmdMac: newCmdMac, CmdLinux: newCmdLinux}
			if index >= 0 {
				apps[filteredIndices[index]] = newApp
			} else {
				apps = append(apps, newApp)
				index = len(apps) - 1
			}
			app.SaveApps(apps)
			resetFilteredIndices()
			refreshList(index)
			pages.RemovePage("form")
			return nil
		}
		// Tab to switch between fields (legacy support)
		if event.Key() == tcell.KeyTab {
			if nameInput.HasFocus() {
				tviewApp.SetFocus(cmdInput)
			} else if cmdInput.HasFocus() {
				tviewApp.SetFocus(cmdMacInput)
			} else if cmdMacInput.HasFocus() {
				tviewApp.SetFocus(cmdLinuxInput)
			} else if cmdLinuxInput.HasFocus() {
				tviewApp.SetFocus(descInput)
			} else {
				tviewApp.SetFocus(nameInput)
			}
			return nil
		}
		return event
	})

	pages.AddPage("form", modal(formFlex, 60, 23), true, true)
	tviewApp.SetFocus(nameInput)
}
