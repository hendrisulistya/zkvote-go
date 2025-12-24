/*
 * ZK Vote GUI - Desktop Interface for ZK Vote
 * Copyright (c) 2024 JoSoft
 *
 * This program is free software; you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation; either version 2 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 */

package main

import (
	"fmt"
	"image/color"
	"os/exec"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Custom theme for modern, clean look - overrides all system colors
type modernTheme struct{}

func (m modernTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	// Force light theme for all variants
	switch name {
	case theme.ColorNamePrimary:
		return color.NRGBA{R: 66, G: 133, B: 244, A: 255} // Google Blue
	case theme.ColorNameButton:
		return color.NRGBA{R: 66, G: 133, B: 244, A: 255}
	case theme.ColorNameHover:
		return color.NRGBA{R: 25, G: 118, B: 210, A: 255} // Darker blue on hover
	case theme.ColorNameFocus:
		return color.NRGBA{R: 66, G: 133, B: 244, A: 255}
	case theme.ColorNameBackground:
		return color.NRGBA{R: 255, G: 255, B: 255, A: 255} // Pure white - always
	case theme.ColorNameForeground:
		return color.NRGBA{R: 33, G: 33, B: 33, A: 255} // Dark gray text
	case theme.ColorNameDisabled:
		return color.NRGBA{R: 189, G: 189, B: 189, A: 255}
	case theme.ColorNameDisabledButton:
		return color.NRGBA{R: 189, G: 189, B: 189, A: 255}
	case theme.ColorNamePlaceHolder:
		return color.NRGBA{R: 158, G: 158, B: 158, A: 255}
	case theme.ColorNameScrollBar:
		return color.NRGBA{R: 224, G: 224, B: 224, A: 255}
	case theme.ColorNameShadow:
		return color.NRGBA{R: 0, G: 0, B: 0, A: 30}
	case theme.ColorNameInputBackground:
		return color.NRGBA{R: 255, G: 255, B: 255, A: 255} // White input background
	case theme.ColorNameInputBorder:
		return color.NRGBA{R: 224, G: 224, B: 224, A: 255}
	case theme.ColorNameMenuBackground:
		return color.NRGBA{R: 255, G: 255, B: 255, A: 255} // White menu
	case theme.ColorNameOverlayBackground:
		return color.NRGBA{R: 0, G: 0, B: 0, A: 128} // Semi-transparent overlay
	case theme.ColorNameSelection:
		return color.NRGBA{R: 66, G: 133, B: 244, A: 77} // Semi-transparent blue
	case theme.ColorNameSeparator:
		return color.NRGBA{R: 238, G: 238, B: 238, A: 255}
	case theme.ColorNameSuccess:
		return color.NRGBA{R: 76, G: 175, B: 80, A: 255} // Green
	case theme.ColorNameWarning:
		return color.NRGBA{R: 255, G: 152, B: 0, A: 255} // Orange
	case theme.ColorNameError:
		return color.NRGBA{R: 244, G: 67, B: 54, A: 255} // Red
	// Additional overrides for dialogs
	case theme.ColorNameHeaderBackground:
		return color.NRGBA{R: 255, G: 255, B: 255, A: 255} // White header
	case theme.ColorNameHyperlink:
		return color.NRGBA{R: 66, G: 133, B: 244, A: 255}
	case theme.ColorNamePressed:
		return color.NRGBA{R: 25, G: 118, B: 210, A: 255}
	default:
		// Fallback to white background for unknown colors
		return color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	}
}

func (m modernTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (m modernTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (m modernTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNamePadding:
		return 8
	case theme.SizeNameInlineIcon:
		return 20
	default:
		return theme.DefaultTheme().Size(name)
	}
}

func (m modernTheme) Variant() fyne.ThemeVariant {
	// Always return light variant to prevent dark theme
	return theme.VariantLight
}

func main() {
	myApp := app.NewWithID("com.josoft.zkvote")
	myApp.Settings().SetTheme(&modernTheme{})

	myWindow := myApp.NewWindow("ZK Vote - Distributed Election System")
	myWindow.Resize(fyne.NewSize(900, 650))
	myWindow.CenterOnScreen()

	// Create header
	header := createHeader()

	// Create tabs with icons
	tabs := container.NewAppTabs(
		container.NewTabItemWithIcon("Genesis", theme.DocumentCreateIcon(), makeGenesisTab(myWindow)),
		container.NewTabItemWithIcon("Node", theme.ComputerIcon(), makeNodeTab(myWindow)),
		container.NewTabItemWithIcon("Status", theme.InfoIcon(), makeStatusTab(myWindow)),
	)
	tabs.SetTabLocation(container.TabLocationTop)

	// Main content with header
	content := container.NewBorder(header, nil, nil, nil, tabs)

	myWindow.SetContent(content)
	myWindow.ShowAndRun()
}

// Create header with branding
func createHeader() *fyne.Container {
	title := canvas.NewText("ZK Vote", color.NRGBA{R: 66, G: 133, B: 244, A: 255})
	title.TextSize = 22
	title.TextStyle = fyne.TextStyle{Bold: true}

	subtitle := canvas.NewText("Distributed Election System", color.NRGBA{R: 97, G: 97, B: 97, A: 255})
	subtitle.TextSize = 11

	headerContent := container.NewVBox(
		title,
		subtitle,
	)

	header := container.NewPadded(headerContent)

	// Subtle separator
	separator := canvas.NewRectangle(color.NRGBA{R: 238, G: 238, B: 238, A: 255})
	separator.SetMinSize(fyne.NewSize(0, 1))

	return container.NewBorder(nil, separator, nil, nil, header)
}

// Show date-time picker in a new window with white background
func showDateTimePicker(parentWindow fyne.Window, targetEntry *widget.Entry) {
	// Create a new window instead of dialog to ensure theme is applied
	pickerWindow := fyne.CurrentApp().NewWindow("Select Voting Start Time")
	pickerWindow.Resize(fyne.NewSize(450, 450))
	pickerWindow.CenterOnScreen()

	// Get current time in UTC+7 as default
	utcPlus7 := time.FixedZone("UTC+7", 7*60*60)
	now := time.Now().In(utcPlus7)
	selectedDate := now

	// Create calendar date display
	dateLabel := widget.NewLabel(now.Format("2006-01-02"))
	dateLabel.Alignment = fyne.TextAlignCenter
	dateLabel.TextStyle = fyne.TextStyle{Bold: true}

	// Month/Year navigation
	currentMonth := now.Month()
	currentYear := now.Year()
	currentDay := now.Day()

	// Month selector
	months := []string{"January", "February", "March", "April", "May", "June",
		"July", "August", "September", "October", "November", "December"}
	monthSelect := widget.NewSelect(months, func(s string) {
		for i, m := range months {
			if m == s {
				currentMonth = time.Month(i + 1)
				selectedDate = time.Date(currentYear, currentMonth, currentDay,
					selectedDate.Hour(), selectedDate.Minute(), 0, 0, time.UTC)
				dateLabel.SetText(selectedDate.Format("2006-01-02"))
				break
			}
		}
	})
	monthSelect.SetSelected(months[int(currentMonth)-1])

	// Year selector
	years := []string{}
	for y := currentYear - 1; y <= currentYear+5; y++ {
		years = append(years, fmt.Sprintf("%d", y))
	}
	yearSelect := widget.NewSelect(years, func(s string) {
		fmt.Sscanf(s, "%d", &currentYear)
		selectedDate = time.Date(currentYear, currentMonth, currentDay,
			selectedDate.Hour(), selectedDate.Minute(), 0, 0, time.UTC)
		dateLabel.SetText(selectedDate.Format("2006-01-02"))
	})
	yearSelect.SetSelected(fmt.Sprintf("%d", currentYear))

	// Day selector (1-31)
	days := []string{}
	for d := 1; d <= 31; d++ {
		days = append(days, fmt.Sprintf("%02d", d))
	}
	daySelect := widget.NewSelect(days, func(s string) {
		fmt.Sscanf(s, "%d", &currentDay)
		selectedDate = time.Date(currentYear, currentMonth, currentDay,
			selectedDate.Hour(), selectedDate.Minute(), 0, 0, time.UTC)
		dateLabel.SetText(selectedDate.Format("2006-01-02"))
	})
	daySelect.SetSelected(fmt.Sprintf("%02d", now.Day()))

	// Hour selector (0-23)
	hourSelect := widget.NewSelect([]string{
		"00", "01", "02", "03", "04", "05", "06", "07", "08", "09", "10", "11",
		"12", "13", "14", "15", "16", "17", "18", "19", "20", "21", "22", "23",
	}, nil)
	hourSelect.SetSelected(fmt.Sprintf("%02d", now.Hour()))

	// Minute selector (0-59, every 5 minutes)
	minutes := []string{}
	for i := 0; i < 60; i += 5 {
		minutes = append(minutes, fmt.Sprintf("%02d", i))
	}
	minuteSelect := widget.NewSelect(minutes, nil)
	minuteSelect.SetSelected(fmt.Sprintf("%02d", (now.Minute()/5)*5))

	// Time zone info
	tzLabel := widget.NewLabel("Time in UTC+7 (will be converted to UTC)")
	tzLabel.TextStyle = fyne.TextStyle{Italic: true}

	// Calendar card
	calendarCard := widget.NewCard("Select Date", "", container.NewVBox(
		container.NewGridWithColumns(3,
			monthSelect,
			daySelect,
			yearSelect,
		),
		container.NewCenter(dateLabel),
	))

	// Time card
	timeCard := widget.NewCard("Select Time", "", container.NewVBox(
		widget.NewForm(
			widget.NewFormItem("Hour (24h)", hourSelect),
			widget.NewFormItem("Minute", minuteSelect),
		),
	))

	// Buttons
	setBtn := widget.NewButtonWithIcon("Set", theme.ConfirmIcon(), func() {
		month := monthSelect.Selected
		day := daySelect.Selected
		year := yearSelect.Selected
		hour := hourSelect.Selected
		minute := minuteSelect.Selected

		if month == "" || day == "" || year == "" || hour == "" || minute == "" {
			dialog.ShowError(fmt.Errorf("please select all fields"), pickerWindow)
			return
		}

		// Find month number
		monthNum := 1
		for i, m := range months {
			if m == month {
				monthNum = i + 1
				break
			}
		}

		// Parse hour and minute
		var hourVal, minuteVal int
		fmt.Sscanf(hour, "%d", &hourVal)
		fmt.Sscanf(minute, "%d", &minuteVal)

		// Format to RFC3339 - convert UTC+7 to UTC
		// Parse the selected time in UTC+7
		utcPlus7 := time.FixedZone("UTC+7", 7*60*60)
		localTime := time.Date(currentYear, time.Month(monthNum), currentDay,
			hourVal, minuteVal, 0, 0, utcPlus7)

		// Convert to UTC for storage
		utcTime := localTime.UTC()
		dateTimeStr := utcTime.Format(time.RFC3339)

		targetEntry.SetText(dateTimeStr)
		pickerWindow.Close()
	})
	setBtn.Importance = widget.HighImportance

	cancelBtn := widget.NewButton("Cancel", func() {
		pickerWindow.Close()
	})

	buttonBar := container.NewGridWithColumns(2, cancelBtn, setBtn)

	content := container.NewBorder(
		nil,
		container.NewPadded(buttonBar),
		nil,
		nil,
		container.NewVScroll(container.NewVBox(
			calendarCard,
			timeCard,
			tzLabel,
		)),
	)

	pickerWindow.SetContent(container.NewPadded(content))
	pickerWindow.Show()
}

// Genesis Tab - Enhanced
func makeGenesisTab(w fyne.Window) fyne.CanvasObject {
	// Section title
	sectionTitle := widget.NewLabelWithStyle("Create Genesis Block", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})

	// Form fields with better styling
	titleEntry := widget.NewEntry()
	titleEntry.SetPlaceHolder("e.g., Community Head Election 2024")

	descEntry := widget.NewEntry()
	descEntry.SetPlaceHolder("Brief description of the election")

	candidatesEntry := widget.NewMultiLineEntry()
	candidatesEntry.SetPlaceHolder("Alice,Bob,Charlie")
	candidatesEntry.SetMinRowsVisible(3)

	nodesFileEntry := widget.NewEntry()
	nodesFileEntry.SetPlaceHolder("Select nodes CSV file...")
	nodesFileEntry.Disable()

	votingStartEntry := widget.NewEntry()
	votingStartEntry.SetPlaceHolder("Click calendar to select date & time")

	// Date-time picker button
	datePickerBtn := widget.NewButtonWithIcon("", theme.ContentAddIcon(), func() {
		showDateTimePicker(w, votingStartEntry)
	})

	votingHoursEntry := widget.NewEntry()
	votingHoursEntry.SetText("8")

	aggHoursEntry := widget.NewEntry()
	aggHoursEntry.SetText("24")

	outputEntry := widget.NewEntry()
	outputEntry.SetText("genesis.json")

	// Browse button with icon
	browseBtn := widget.NewButtonWithIcon("Browse", theme.FolderOpenIcon(), func() {
		dialog.ShowFileOpen(func(file fyne.URIReadCloser, err error) {
			if err == nil && file != nil {
				nodesFileEntry.SetText(file.URI().Path())
				file.Close()
			}
		}, w)
	})

	// Create genesis button with icon
	createBtn := widget.NewButtonWithIcon("Create Genesis", theme.DocumentCreateIcon(), func() {
		title := titleEntry.Text
		desc := descEntry.Text
		candidates := candidatesEntry.Text
		nodesFile := nodesFileEntry.Text
		votingStart := votingStartEntry.Text
		votingHours := votingHoursEntry.Text
		aggHours := aggHoursEntry.Text
		output := outputEntry.Text

		if title == "" || candidates == "" || nodesFile == "" || votingStart == "" {
			dialog.ShowError(fmt.Errorf("please fill all required fields"), w)
			return
		}

		// Show progress
		progress := dialog.NewProgressInfinite("Creating Genesis", "Please wait...", w)
		progress.Show()

		go func() {
			cmd := exec.Command("./zkvote", "genesis", "create",
				"--title", title,
				"--description", desc,
				"--candidates", candidates,
				"--nodes", nodesFile,
				"--voting-start", votingStart,
				"--voting-hours", votingHours,
				"--aggregation-hours", aggHours,
				"--output", output,
			)

			cmdOutput, err := cmd.CombinedOutput()
			progress.Hide()

			if err != nil {
				dialog.ShowError(fmt.Errorf("failed: %s\n%s", err, string(cmdOutput)), w)
				return
			}

			dialog.ShowInformation("✓ Success", string(cmdOutput), w)
		}()
	})
	createBtn.Importance = widget.HighImportance

	// Generate shares button
	genSharesBtn := widget.NewButtonWithIcon("Generate Shares", theme.DocumentSaveIcon(), func() {
		genesisFile := outputEntry.Text

		progress := dialog.NewProgressInfinite("Generating Shares", "Please wait...", w)
		progress.Show()

		go func() {
			cmd := exec.Command("./zkvote", "genesis", "generate-shares",
				"--genesis", genesisFile,
				"--output-dir", "trustee-shares",
			)

			output, err := cmd.CombinedOutput()
			progress.Hide()

			if err != nil {
				dialog.ShowError(fmt.Errorf("failed: %s\n%s", err, output), w)
				return
			}

			dialog.ShowInformation("✓ Success", string(output), w)
		}()
	})

	// Card-style layout
	formCard := container.NewVBox(
		widget.NewCard("Election Details", "", container.NewVBox(
			widget.NewForm(
				widget.NewFormItem("Title *", titleEntry),
				widget.NewFormItem("Description", descEntry),
				widget.NewFormItem("Candidates *", candidatesEntry),
			),
		)),
		widget.NewCard("Configuration", "", container.NewVBox(
			widget.NewForm(
				widget.NewFormItem("Nodes CSV *", container.NewBorder(nil, nil, nil, browseBtn, nodesFileEntry)),
				widget.NewFormItem("Voting Start *", container.NewBorder(nil, nil, nil, datePickerBtn, votingStartEntry)),
				widget.NewFormItem("Voting Hours", votingHoursEntry),
				widget.NewFormItem("Aggregation Hours", aggHoursEntry),
				widget.NewFormItem("Output File", outputEntry),
			),
		)),
	)

	buttonBar := container.NewHBox(
		createBtn,
		genSharesBtn,
	)

	content := container.NewBorder(
		container.NewVBox(sectionTitle, widget.NewSeparator()),
		container.NewPadded(buttonBar),
		nil,
		nil,
		container.NewVScroll(formCard),
	)

	return container.NewPadded(content)
}

// Node Tab - Enhanced
func makeNodeTab(w fyne.Window) fyne.CanvasObject {
	sectionTitle := widget.NewLabelWithStyle("Node Operations", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})

	// Form fields
	genesisFileEntry := widget.NewEntry()
	genesisFileEntry.SetPlaceHolder("Select genesis.json file...")
	genesisFileEntry.Disable()

	nodeIDEntry := widget.NewEntry()
	nodeIDEntry.SetPlaceHolder("e.g., node-01")

	coordinatorEntry := widget.NewEntry()
	coordinatorEntry.SetPlaceHolder("Coordinator full name")

	// Browse button
	browseBtn := widget.NewButtonWithIcon("Browse", theme.FolderOpenIcon(), func() {
		dialog.ShowFileOpen(func(file fyne.URIReadCloser, err error) {
			if err == nil && file != nil {
				genesisFileEntry.SetText(file.URI().Path())
				file.Close()
			}
		}, w)
	})

	// Import button
	importBtn := widget.NewButtonWithIcon("Import Genesis", theme.DownloadIcon(), func() {
		genesisFile := genesisFileEntry.Text
		nodeID := nodeIDEntry.Text
		coordinator := coordinatorEntry.Text

		if genesisFile == "" || nodeID == "" || coordinator == "" {
			dialog.ShowError(fmt.Errorf("please fill all fields"), w)
			return
		}

		progress := dialog.NewProgressInfinite("Importing", "Please wait...", w)
		progress.Show()

		go func() {
			cmd := exec.Command("./zkvote", "node", "import",
				"--genesis", genesisFile,
				"--node-id", nodeID,
				"--coordinator", coordinator,
			)

			output, err := cmd.CombinedOutput()
			progress.Hide()

			if err != nil {
				dialog.ShowError(fmt.Errorf("failed: %s\n%s", err, output), w)
				return
			}

			dialog.ShowInformation("✓ Success", string(output), w)
		}()
	})
	importBtn.Importance = widget.HighImportance

	// Status button
	statusBtn := widget.NewButtonWithIcon("Check Status", theme.InfoIcon(), func() {
		cmd := exec.Command("./zkvote", "node", "status")
		output, err := cmd.CombinedOutput()
		if err != nil {
			dialog.ShowError(fmt.Errorf("failed: %s\n%s", err, output), w)
			return
		}

		dialog.ShowInformation("Node Status", string(output), w)
	})

	// Export button
	exportBtn := widget.NewButtonWithIcon("Export Votes", theme.UploadIcon(), func() {
		outputFile := fmt.Sprintf("%s-votes.zkv", nodeIDEntry.Text)

		progress := dialog.NewProgressInfinite("Exporting", "Please wait...", w)
		progress.Show()

		go func() {
			cmd := exec.Command("./zkvote", "node", "export",
				"--output", outputFile,
			)

			output, err := cmd.CombinedOutput()
			progress.Hide()

			if err != nil {
				dialog.ShowError(fmt.Errorf("failed: %s\n%s", err, output), w)
				return
			}

			dialog.ShowInformation("✓ Success", string(output), w)
		}()
	})

	// Card layout
	formCard := widget.NewCard("Node Setup", "", container.NewVBox(
		widget.NewForm(
			widget.NewFormItem("Genesis File *", container.NewBorder(nil, nil, nil, browseBtn, genesisFileEntry)),
			widget.NewFormItem("Node ID *", nodeIDEntry),
			widget.NewFormItem("Coordinator *", coordinatorEntry),
		),
	))

	buttonBar := container.NewHBox(
		importBtn,
		statusBtn,
		exportBtn,
	)

	content := container.NewBorder(
		container.NewVBox(sectionTitle, widget.NewSeparator()),
		container.NewPadded(buttonBar),
		nil,
		nil,
		container.NewVScroll(formCard),
	)

	return container.NewPadded(content)
}

// Status Tab - Enhanced
func makeStatusTab(w fyne.Window) fyne.CanvasObject {
	sectionTitle := widget.NewLabelWithStyle("Election Status", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})

	statusLabel := widget.NewLabel("No election loaded")
	statusLabel.Wrapping = fyne.TextWrapWord

	refreshBtn := widget.NewButtonWithIcon("Refresh Status", theme.ViewRefreshIcon(), func() {
		cmd := exec.Command("./zkvote", "node", "status")
		output, err := cmd.CombinedOutput()

		if err != nil {
			statusLabel.SetText(fmt.Sprintf("Error: %s\n%s", err, output))
		} else {
			statusLabel.SetText(string(output))
		}
	})
	refreshBtn.Importance = widget.HighImportance

	// Auto-refresh every 10 seconds
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			cmd := exec.Command("./zkvote", "node", "status")
			output, _ := cmd.CombinedOutput()
			// Use fyne.Do to update UI from goroutine
			outputStr := string(output)
			fyne.Do(func() {
				statusLabel.SetText(outputStr)
			})
		}
	}()

	// Status card
	statusCard := widget.NewCard("Current Status", "Auto-refreshes every 10 seconds",
		container.NewVScroll(statusLabel),
	)

	content := container.NewBorder(
		container.NewVBox(sectionTitle, widget.NewSeparator()),
		container.NewPadded(refreshBtn),
		nil,
		nil,
		statusCard,
	)

	return container.NewPadded(content)
}
