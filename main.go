package main

import (
	"encoding/base64"
	"favapps/app"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/atotto/clipboard"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

var (
	tviewApp        *tview.Application
	appScreen       tcell.Screen
	list            *tview.List
	details         *tview.TextView
	cmdView         *tview.TextView
	flex            *tview.Flex
	pages           *tview.Pages
	apps            []app.App
	filteredIndices []int
	selectedIndices map[string]bool // Track multi-selected items by app name

	lastSearchText   string            // Store last search text for restoration
	searchBoxVisible bool              // Track if search box is currently visible
	searchInput      *tview.InputField // Reference to search input field

	// Palette uses the terminal's default foreground/background plus ANSI
	// colors that stay readable on both light and dark terminal themes.
	titleColor          = "green::b"
	helpColor           = "teal"
	borderNormalColor   = tcell.ColorGray
	borderSelectedColor = tcell.ColorGreen
)

func main() {
	var err error
	app.LoadConfig()

	apps, err = app.LoadApps()
	if err != nil {
		panic(err)
	}
	resetFilteredIndices()
	selectedIndices = make(map[string]bool)

	tviewApp = tview.NewApplication()
	pages = tview.NewPages()
	tviewApp.SetBeforeDrawFunc(func(screen tcell.Screen) bool {
		appScreen = screen
		return false
	})

	tview.Styles = tview.Theme{
		PrimitiveBackgroundColor:    tcell.ColorDefault,
		ContrastBackgroundColor:     tcell.ColorDefault,
		MoreContrastBackgroundColor: tcell.ColorGreen,
		BorderColor:                 borderNormalColor,
		TitleColor:                  tcell.ColorDefault,
		GraphicsColor:               borderNormalColor,
		PrimaryTextColor:            tcell.ColorDefault,
		SecondaryTextColor:          tcell.ColorOlive,
		TertiaryTextColor:           tcell.ColorGreen,
		InverseTextColor:            tcell.ColorBlack,
		ContrastSecondaryTextColor:  tcell.ColorTeal,
	}

	list = tview.NewList().ShowSecondaryText(false).
		SetMainTextStyle(tcell.StyleDefault).
		SetSelectedStyle(tcell.StyleDefault.Background(tcell.ColorGreen).Foreground(tcell.ColorBlack).Bold(true))
	list.SetBorder(true).SetTitle(fmt.Sprintf("[%s] Favourite Apps ", titleColor)).SetTitleAlign(tview.AlignLeft)
	list.SetFocusFunc(func() { list.SetBorderColor(borderSelectedColor) })
	list.SetBlurFunc(func() { list.SetBorderColor(borderNormalColor) })

	details = tview.NewTextView().
		SetDynamicColors(true).
		SetRegions(true).
		SetWordWrap(true)
	details.SetBorder(true).SetTitle(fmt.Sprintf("[%s] Description ", titleColor)).SetTitleAlign(tview.AlignLeft)

	cmdView = tview.NewTextView().
		SetDynamicColors(true).
		SetWordWrap(true)
	cmdView.SetBorder(true).SetTitle(fmt.Sprintf("[%s] Install Command ", titleColor)).SetTitleAlign(tview.AlignLeft)

	refreshList(0)

	list.SetSelectedFunc(func(index int, mainText string, secondaryText string, shortcut rune) {
		// This can be used to edit, but we'll use shortcuts instead
	})

	list.SetChangedFunc(func(index int, mainText string, secondaryText string, shortcut rune) {
		updateDetails(index)
	})

	flex = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(tview.NewFlex().
			AddItem(list, 0, 1, true).
			AddItem(tview.NewFlex().SetDirection(tview.FlexRow).
				AddItem(cmdView, 0, 1, false).
				AddItem(details, 0, 3, false), 0, 2, false), 0, 1, true).
		AddItem(tview.NewTextView().
			SetTextAlign(tview.AlignCenter).
			SetDynamicColors(true).
			SetText(helpBar(
				"a", "Add", "e", "Edit", "d", "Delete", "Space", "Select", "Enter", "Run",
				"c", "Copy", "/", "Search", "p", "Path", "q", "Quit")), 1, 1, false)

	pages.AddPage("main", flex, true, true)

	tviewApp.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		frontPage, _ := pages.GetFrontPage()
		if frontPage != "main" {
			return event
		}

		if event.Key() == tcell.KeyEsc {
			// ESC pressed: clear selected items if any
			if len(selectedIndices) > 0 {
				selectedIndices = make(map[string]bool)
				refreshList(list.GetCurrentItem())
				return nil
			}
			// If no selections, reset filter if active
			if lastSearchText != "" {
				resetFilter()
				return nil
			}
			return event
		}

		if event.Key() == tcell.KeyRune {
			switch event.Rune() {
			case 'q':
				tviewApp.Stop()
				return nil
			case 'p':
				showConfigForm()
				return nil
			case 'a':
				showForm(-1)
				return nil
			case 'e':
				if len(filteredIndices) > 0 {
					showForm(list.GetCurrentItem())
					return nil
				}
			case 'd':
				if len(filteredIndices) > 0 {
					showDeleteConfirm()
					return nil
				}
			case 'c':
				if len(filteredIndices) > 0 {
					copyInstallCmd(list.GetCurrentItem())
					return nil
				}
			case ' ':
				if len(filteredIndices) > 0 {
					toggleSelection(list.GetCurrentItem())
					return nil
				}
			case '/':
				showSearch()
				return nil
			}
		}
		// Enter to run install command
		if event.Key() == tcell.KeyEnter {
			if len(filteredIndices) > 0 {
				showRunConfirm(list.GetCurrentItem())
				return nil
			}
		}
		return event
	})

	if err := tviewApp.SetRoot(pages, true).Run(); err != nil {
		panic(err)
	}
}

func resetFilteredIndices() {
	filteredIndices = nil
	for i := range apps {
		filteredIndices = append(filteredIndices, i)
	}
}

func resetFilter() {
	lastSearchText = ""
	searchBoxVisible = false
	selectedIndices = make(map[string]bool)
	resetFilteredIndices()
	refreshList(0)
}

func showConfigForm() {
	input := tview.NewInputField().
		SetText(app.AppsFilePath).
		SetFieldWidth(40).
		SetFieldBackgroundColor(tcell.ColorReset).SetFieldTextColor(tcell.ColorDefault)
	input.SetBorder(true).
		SetTitle(fmt.Sprintf("[%s] App storage path [json] [gray::-]│[%s] <Enter> Save <Esc> Cancel ", titleColor, helpColor)).
		SetTitleAlign(tview.AlignLeft)
	input.SetFocusFunc(func() { input.SetBorderColor(borderSelectedColor) })
	input.SetBlurFunc(func() { input.SetBorderColor(borderNormalColor) })

	input.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEsc {
			pages.RemovePage("config")
			return nil
		}
		if event.Key() == tcell.KeyEnter {
			newPath := input.GetText()
			if newPath != "" {
				app.AppsFilePath = newPath
				app.SaveConfig(app.Config{AppsFile: newPath})
				var err error
				apps, err = app.LoadApps()
				if err != nil {
					// Handle error, maybe show alert, but for now just refresh
				}
				resetFilteredIndices()
				refreshList(0)
				pages.RemovePage("config")
			}
			return nil
		}
		return event
	})

	pages.AddPage("config", modal(input, 60, 3), true, true)
	tviewApp.SetFocus(input)
}

func refreshList(selectedIndex int) {
	list.Clear()
	list.SetTitle(fmt.Sprintf("[%s] Favourite Apps (%d) ", titleColor, len(filteredIndices)))
	for i, idx := range filteredIndices {
		a := apps[idx]

		// Show selection indicator for multi-select
		selectionIndicator := " "
		if selectedIndices[a.Name] {
			selectionIndicator = "[::b]✓[::-] "
		}

		// Use tview's markup for serial vs name
		list.AddItem(fmt.Sprintf("[::d]%3d[::-] %s%s ", i+1, selectionIndicator, tview.Escape(a.Name)), "", 0, nil)
	}

	if len(filteredIndices) > 0 {
		if selectedIndex < 0 {
			selectedIndex = 0
		} else if selectedIndex >= len(filteredIndices) {
			selectedIndex = len(filteredIndices) - 1
		}
		list.SetCurrentItem(selectedIndex)
		updateDetails(selectedIndex)
	} else {
		details.Clear()
		cmdView.Clear()
	}
}

func updateDetails(index int) {
	if index >= 0 && index < len(filteredIndices) {
		details.Clear()
		fmt.Fprint(details, tview.Escape(apps[filteredIndices[index]].Description))

		cmdView.Clear()
		a := apps[filteredIndices[index]]
		currentCmd := a.Cmd()

		writeOSCmd := func(label, cmd string) {
			if cmd == "" {
				return
			}
			if cmd == currentCmd {
				fmt.Fprintf(cmdView, "[green::b]▸ %s:[-::-] %s\n", label, tview.Escape(cmd))
			} else {
				fmt.Fprintf(cmdView, "[gray]  %s:[-] [::d]%s[::-]\n", label, tview.Escape(cmd))
			}
		}
		writeOSCmd("General", a.InstallCmd)
		writeOSCmd("Mac", a.CmdMac)
		writeOSCmd("Linux", a.CmdLinux)
	}
}

func showSearch() {
	searchBoxVisible = true
	input := tview.NewInputField().
		SetText(lastSearchText).
		SetFieldBackgroundColor(tcell.ColorReset).SetFieldTextColor(tcell.ColorDefault)
	input.SetBorder(true).
		SetTitle(fmt.Sprintf("[%s] Search [gray::-]│ [%s]<Esc> Hide <Enter> Close ", titleColor, helpColor)).
		SetTitleAlign(tview.AlignLeft)
	input.SetFocusFunc(func() { input.SetBorderColor(borderSelectedColor) })
	input.SetBlurFunc(func() { input.SetBorderColor(borderNormalColor) })

	searchInput = input

	input.SetChangedFunc(func(text string) {
		lastSearchText = text
		filteredIndices = nil
		searchLower := strings.ToLower(text)
		for i, a := range apps {
			if text == "" ||
				strings.Contains(strings.ToLower(a.Name), searchLower) ||
				strings.Contains(strings.ToLower(a.InstallCmd), searchLower) ||
				strings.Contains(strings.ToLower(a.Description), searchLower) ||
				strings.Contains(strings.ToLower(a.CmdMac), searchLower) ||
				strings.Contains(strings.ToLower(a.CmdLinux), searchLower) {
				filteredIndices = append(filteredIndices, i)
			}
		}
		refreshList(0)
	})

	input.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEsc {
			// Hide search box but keep filter active
			searchBoxVisible = false
			pages.RemovePage("search")
			tviewApp.SetFocus(list)
			return nil
		}
		if event.Key() == tcell.KeyEnter || event.Key() == tcell.KeyUp || event.Key() == tcell.KeyDown {
			// Close search but keep filter active
			pages.RemovePage("search")
			tviewApp.SetFocus(list)
			return nil
		}
		return event
	})

	pages.AddPage("search", modal(input, 60, 3), true, true)
	tviewApp.SetFocus(input)
}

func copyInstallCmd(index int) {
	if index < 0 || index >= len(filteredIndices) {
		return
	}
	appIdx := filteredIndices[index]
	cmd := apps[appIdx].Cmd()
	if cmd == "" {
		return
	}
	// Try primary clipboard (xclip/xsel/wl-copy via atotto)
	if err := clipboard.WriteAll(cmd); err == nil {
		cmdView.Clear()
		fmt.Fprintf(cmdView, "[teal]%s [green](Copied!)", tview.Escape(cmd))
		return
	}
	// Fallback: try tcell Screen clipboard (OSC 52) if available
	if appScreen != nil {
		appScreen.SetClipboard([]byte(cmd))
		cmdView.Clear()
		fmt.Fprintf(cmdView, "[teal]%s [olive](Copied via terminal!)", tview.Escape(cmd))
		return
	}
	// Last resort: OSC 52 directly via stderr
	b64 := base64.StdEncoding.EncodeToString([]byte(cmd))
	fmt.Fprintf(os.Stderr, "\x1b]52;c;%s\x07", b64)
	cmdView.Clear()
	fmt.Fprintf(cmdView, "[teal]%s [olive](Copy attempted via OSC52)\n[red]If paste fails, install wl-clipboard (Wayland) or xclip/xsel (X11)", tview.Escape(cmd))
}

func toggleSelection(index int) {
	if index < 0 || index >= len(filteredIndices) {
		return
	}
	appIdx := filteredIndices[index]
	appName := apps[appIdx].Name
	// Toggle selection state
	if selectedIndices[appName] {
		delete(selectedIndices, appName)
	} else {
		selectedIndices[appName] = true
	}
	refreshList(index)
}

func showRunConfirm(index int) {
	// Priority: selected items > highlighted item
	if len(selectedIndices) > 0 {
		// Build list of selected apps with commands
		selectedApps := []struct {
			name string
			cmd  string
		}{}
		for appName := range selectedIndices {
			for _, app := range apps {
				if app.Name == appName && app.Cmd() != "" {
					selectedApps = append(selectedApps, struct {
						name string
						cmd  string
					}{app.Name, app.Cmd()})
					break
				}
			}
		}

		if len(selectedApps) == 0 {
			return
		}

		confirmText := tview.NewTextView().
			SetTextAlign(tview.AlignCenter).
			SetDynamicColors(true)

		var confirmBox *tview.Flex

		if len(selectedApps) == 1 {
			// Single selected item - show its command
			confirmText.SetText(fmt.Sprintf("\nRun this command?\n\n[teal]%s", selectedApps[0].cmd))
			confirmBox = tview.NewFlex().SetDirection(tview.FlexRow).
				AddItem(confirmText, 0, 1, true)
			confirmBox.SetBorder(true).
				SetTitle(fmt.Sprintf("[%s] Confirm [gray::-]│ [%s]<Enter> Run <Esc> Cancel ", titleColor, helpColor)).
				SetTitleAlign(tview.AlignLeft)
		} else {
			// Multiple selected items
			text := fmt.Sprintf("\nRun commands for [green]%d[-] selected apps?\n\n", len(selectedApps))
			for _, app := range selectedApps {
				text += fmt.Sprintf("[olive]• %s[-]\n", app.name)
			}
			confirmText.SetText(text)
			confirmBox = tview.NewFlex().SetDirection(tview.FlexRow).
				AddItem(confirmText, 0, 1, true)
			confirmBox.SetBorder(true).
				SetTitle(fmt.Sprintf("[%s] Confirm [gray::-]│ [%s]<Enter> Run All <Esc> Cancel ", titleColor, helpColor)).
				SetTitleAlign(tview.AlignLeft)
		}

		confirmBox.SetFocusFunc(func() { confirmBox.SetBorderColor(borderSelectedColor) })
		confirmBox.SetBlurFunc(func() { confirmBox.SetBorderColor(borderNormalColor) })

		confirmBox.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
			if event.Key() == tcell.KeyEsc {
				pages.RemovePage("runConfirm")
				return nil
			}
			if event.Key() == tcell.KeyEnter {
				pages.RemovePage("runConfirm")
				if len(selectedApps) == 1 {
					// Find and run the selected app's command
					for i, idx := range filteredIndices {
						if apps[idx].Name == selectedApps[0].name {
							runInstallCmd(i)
							break
						}
					}
				} else {
					runAllSelectedCmds()
				}
				return nil
			}
			return event
		})

		height := 10
		if len(selectedApps) > 1 {
			height = 14
		}
		pages.AddPage("runConfirm", modal(confirmBox, 80, height), true, true)
		return
	}

	// No selection, use current highlighted item
	if index < 0 || index >= len(filteredIndices) {
		return
	}
	appIdx := filteredIndices[index]
	cmd := apps[appIdx].Cmd()
	if cmd == "" {
		return
	}

	confirmText := tview.NewTextView().
		SetTextAlign(tview.AlignCenter).
		SetDynamicColors(true).
		SetText(fmt.Sprintf("\nRun this command?\n\n[teal]%s", cmd))

	confirmBox := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(confirmText, 0, 1, true)
	confirmBox.SetBorder(true).
		SetTitle(fmt.Sprintf("[%s] Confirm [gray::-]│ [%s]<Enter> Run <Esc> Cancel ", titleColor, helpColor)).
		SetTitleAlign(tview.AlignLeft)
	confirmBox.SetFocusFunc(func() { confirmBox.SetBorderColor(borderSelectedColor) })
	confirmBox.SetBlurFunc(func() { confirmBox.SetBorderColor(borderNormalColor) })

	confirmBox.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEsc {
			pages.RemovePage("runConfirm")
			return nil
		}
		if event.Key() == tcell.KeyEnter {
			pages.RemovePage("runConfirm")
			runInstallCmd(index)
			return nil
		}
		return event
	})

	pages.AddPage("runConfirm", modal(confirmBox, 80, 10), true, true)
}

func runAllSelectedCmds() {
	// Collect all commands from selected items
	type appCmd struct {
		name string
		cmd  string
	}
	var commands []appCmd

	for appName := range selectedIndices {
		for _, app := range apps {
			if app.Name == appName && app.Cmd() != "" {
				commands = append(commands, appCmd{app.Name, app.Cmd()})
				break
			}
		}
	}

	if len(commands) == 0 {
		return
	}

	// Create output view
	outputView := tview.NewTextView().
		SetDynamicColors(true).
		SetWordWrap(true)
	outputView.SetBorder(true).
		SetTitle(fmt.Sprintf("[%s] Running Commands [gray::-]│ [%s]<Esc> Close ", titleColor, helpColor)).
		SetTitleAlign(tview.AlignLeft)
	outputView.ScrollToEnd()

	outputView.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEsc {
			pages.RemovePage("runCmd")
			return nil
		}
		return event
	})

	modalView := modal(outputView, 80, 24)
	pages.AddPage("runCmd", modalView, true, true)

	// Run all commands sequentially
	go func() {
		for i, ac := range commands {
			tviewApp.QueueUpdateDraw(func() {
				fmt.Fprintf(outputView, "\n[teal][%d/%d] %s[-]\n", i+1, len(commands), ac.name)
				fmt.Fprintf(outputView, "[gray]%s[-]\n", ac.cmd)
			})

			cmdExec := exec.Command("sh", "-c", ac.cmd)
			output, err := cmdExec.CombinedOutput()
			outputStr := string(output)

			tviewApp.QueueUpdateDraw(func() {
				alreadyInstalledPatterns := []string{
					"already installed",
					"is already installed",
					"up-to-date",
					"up to date",
					"no action needed",
					"latest version",
				}

				isAlreadyInstalled := false
				outputLower := strings.ToLower(outputStr)
				for _, pattern := range alreadyInstalledPatterns {
					if strings.Contains(outputLower, pattern) {
						isAlreadyInstalled = true
						break
					}
				}

				if isAlreadyInstalled {
					fmt.Fprintf(outputView, "[olive]  Already installed![-]\n")
				} else if err != nil {
					fmt.Fprintf(outputView, "[red]  Error: %v[-]\n", err)
				} else {
					fmt.Fprintf(outputView, "[green]  Success![-]\n")
				}
			})
		}

		tviewApp.QueueUpdateDraw(func() {
			fmt.Fprintf(outputView, "\n[green]All commands completed![-]\n")
		})
	}()

	tviewApp.SetFocus(outputView)
}

func runInstallCmd(index int) {
	if index < 0 || index >= len(filteredIndices) {
		return
	}
	appIdx := filteredIndices[index]
	cmd := apps[appIdx].Cmd()
	if cmd == "" {
		return
	}

	// Create output view for command execution
	outputView := tview.NewTextView().
		SetDynamicColors(true).
		SetWordWrap(true)
	outputView.SetBorder(true).
		SetTitle(fmt.Sprintf("[%s] Running Command [gray::-]│ [%s]<Esc> Close ", titleColor, helpColor)).
		SetTitleAlign(tview.AlignLeft)

	outputView.ScrollToEnd()

	// Set up input capture for the output view
	outputView.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEsc {
			pages.RemovePage("runCmd")
			return nil
		}
		return event
	})

	// Create modal
	modalView := modal(outputView, 80, 20)
	pages.AddPage("runCmd", modalView, true, true)

	// Run command in goroutine
	go func() {
		tviewApp.QueueUpdateDraw(func() {
			fmt.Fprintf(outputView, "[olive]Executing...[-]\n")
		})

		cmdExec := exec.Command("sh", "-c", cmd)
		output, err := cmdExec.CombinedOutput()
		outputStr := string(output)

		tviewApp.QueueUpdateDraw(func() {
			// Check if already installed (common package manager messages)
			alreadyInstalledPatterns := []string{
				"already installed",
				"is already installed",
				"up-to-date",
				"up to date",
				"no action needed",
				"latest version",
			}

			isAlreadyInstalled := false
			outputLower := strings.ToLower(outputStr)
			for _, pattern := range alreadyInstalledPatterns {
				if strings.Contains(outputLower, pattern) {
					isAlreadyInstalled = true
					break
				}
			}

			if isAlreadyInstalled {
				fmt.Fprintf(outputView, "\n[olive]Already installed![-]\n")
			} else if err != nil {
				fmt.Fprintf(outputView, "\n[red]Error:[-] %v\n", err)
			} else {
				fmt.Fprintf(outputView, "\n[green]Success![-]\n")
			}
			if len(outputStr) > 0 {
				fmt.Fprintf(outputView, "\n[teal]Output:[-]\n%s", outputStr)
			}
		})
	}()

	tviewApp.SetFocus(outputView)
}

// helpBar renders key/label pairs as "key label" with the key highlighted.
func helpBar(pairs ...string) string {
	var b strings.Builder
	for i := 0; i+1 < len(pairs); i += 2 {
		if i > 0 {
			b.WriteString("  ")
		}
		fmt.Fprintf(&b, "[%s::b]%s[-::-] [gray]%s[-]", helpColor, pairs[i], pairs[i+1])
	}
	return b.String()
}

func modal(p tview.Primitive, width, height int) tview.Primitive {
	return tview.NewFlex().
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(nil, 0, 1, false).
			AddItem(p, height, 1, true).
			AddItem(nil, 0, 1, false), width, 1, true).
		AddItem(nil, 0, 1, false)
}
