package main

import (
	"fmt"

	"favapps/app"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func showDeleteConfirm() {
	// Check if there are selected items (multi-select)
	if len(selectedIndices) > 0 {
		// Build list of selected app names for confirmation
		selectedNames := []string{}
		for appName := range selectedIndices {
			selectedNames = append(selectedNames, appName)
		}

		confirmText := tview.NewTextView().
			SetTextAlign(tview.AlignCenter).
			SetDynamicColors(true)

		if len(selectedNames) == 1 {
			confirmText.SetText(fmt.Sprintf("\nAre you sure you want to delete\n\n[yellow]%s[white]?", selectedNames[0]))
		} else {
			namesList := ""
			for _, name := range selectedNames {
				namesList += fmt.Sprintf("\n[yellow]• %s[white]", name)
			}
			confirmText.SetText(fmt.Sprintf("\nAre you sure you want to delete [red]%d[white] apps?%s", len(selectedNames), namesList))
		}

		confirmBox := tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(confirmText, 0, 1, true)
		confirmBox.SetBorder(true).
			SetTitle(fmt.Sprintf("[%s] Delete [white]----- [%s]<Enter> Confirm <Esc> Cancel ", titleColor, helpColor)).
			SetTitleAlign(tview.AlignLeft)
		confirmBox.SetFocusFunc(func() { confirmBox.SetBorderColor(borderSelectedColor) })
		confirmBox.SetBlurFunc(func() { confirmBox.SetBorderColor(borderNormalColor) })

		confirmBox.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
			if event.Key() == tcell.KeyEsc {
				pages.RemovePage("delete")
				return nil
			}
			if event.Key() == tcell.KeyEnter {
				// Delete selected items by name
				for appName := range selectedIndices {
					for i, app := range apps {
						if app.Name == appName {
							apps = append(apps[:i], apps[i+1:]...)
							break
						}
					}
				}

				app.SaveApps(apps)
				selectedIndices = make(map[string]bool) // Clear selection
				resetFilteredIndices()
				refreshList(0)
				pages.RemovePage("delete")
			}
			return event
		})

		pages.AddPage("delete", modal(confirmBox, 60, 12), true, true)
		return
	}

	// No selected items, delete current item (existing behavior)
	index := list.GetCurrentItem()
	if index < 0 || index >= len(filteredIndices) {
		return
	}

	appIdx := filteredIndices[index]
	confirmText := tview.NewTextView().
		SetTextAlign(tview.AlignCenter).
		SetDynamicColors(true).
		SetText(fmt.Sprintf("\nAre you sure you want to delete\n\n[yellow]%s[white]?", apps[appIdx].Name))

	confirmBox := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(confirmText, 0, 1, true)
	confirmBox.SetBorder(true).
		SetTitle(fmt.Sprintf("[%s] Delete [white]----- [%s]<Enter> Confirm <Esc> Cancel ", titleColor, helpColor)).
		SetTitleAlign(tview.AlignLeft)
	confirmBox.SetFocusFunc(func() { confirmBox.SetBorderColor(borderSelectedColor) })
	confirmBox.SetBlurFunc(func() { confirmBox.SetBorderColor(borderNormalColor) })

	confirmBox.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEsc {
			pages.RemovePage("delete")
			return nil
		}
		if event.Key() == tcell.KeyEnter {
			apps = append(apps[:appIdx], apps[appIdx+1:]...)
			app.SaveApps(apps)
			resetFilteredIndices()
			refreshList(index - 1)
			pages.RemovePage("delete")
		}
		return event
	})

	pages.AddPage("delete", modal(confirmBox, 60, 8), true, true)
}
