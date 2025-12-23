//go:build !nocgo && cgo

package main

import (
	"net"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func runGUI() {
	myApp := app.New()
	myWindow := myApp.NewWindow("Wake-on-LAN")

	devices, _ := loadMACs()

	var selectedIndex int = -1

	headers := []string{"Alias", "MAC Address", "IP Address", "Username"}

	statusLabel := widget.NewLabel("Ready")

	wakeBtn := widget.NewButton("Wake Selected", nil)
	wakeBtn.Disable()

	deleteBtn := widget.NewButton("Delete Selected", nil)
	deleteBtn.Disable()

	poweroffBtn := widget.NewButton("Poweroff Selected", nil)
	poweroffBtn.Disable()

	table := widget.NewTable(
		func() (int, int) {
			return len(devices) + 1, len(headers)
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("Wide Content Placeholder")
		},
		func(i widget.TableCellID, o fyne.CanvasObject) {
			label := o.(*widget.Label)
			if i.Row == 0 {
				label.SetText(headers[i.Col])
				label.TextStyle = fyne.TextStyle{Bold: true}
				return
			}
			label.TextStyle = fyne.TextStyle{}
			device := devices[i.Row-1]
			switch i.Col {
			case 0:
				label.SetText(device.Alias)
			case 1:
				label.SetText(device.MAC)
			case 2:
				label.SetText(device.IP)
			case 3:
				label.SetText(device.Username)
			}
		},
	)

	table.OnSelected = func(id widget.TableCellID) {
		if id.Row == 0 {
			table.Unselect(id)
			return
		}
		selectedIndex = id.Row - 1
		wakeBtn.Enable()
		deleteBtn.Enable()
		poweroffBtn.Enable()
		statusLabel.SetText("Selected: " + devices[selectedIndex].Alias)
	}

	table.SetColumnWidth(0, 120)
	table.SetColumnWidth(1, 150)
	table.SetColumnWidth(2, 120)
	table.SetColumnWidth(3, 120)

	macEntry := widget.NewEntry()
	macEntry.SetPlaceHolder("Enter MAC address...")

	aliasEntry := widget.NewEntry()
	aliasEntry.SetPlaceHolder("Enter alias (optional)...")

	ipEntry := widget.NewEntry()
	ipEntry.SetPlaceHolder("Enter IP address (optional)...")

	usernameEntry := widget.NewEntry()
	usernameEntry.SetPlaceHolder("Enter username (optional)...")

	addBtn := widget.NewButton("Add", func() {
		mac := macEntry.Text
		if _, err := net.ParseMAC(mac); err != nil {
			statusLabel.SetText("Invalid MAC address")
			return
		}
		alias := aliasEntry.Text
		if alias == "" {
			alias = "Unknown"
		}
		ip := ipEntry.Text
		username := usernameEntry.Text
		devices = append(devices, Device{MAC: mac, Alias: alias, IP: ip, Username: username})
		saveMACs(devices)
		table.Refresh()
		macEntry.SetText("")
		aliasEntry.SetText("")
		ipEntry.SetText("")
		usernameEntry.SetText("")
		statusLabel.SetText("Added: " + alias)
	})

	wakeBtn.OnTapped = func() {
		if selectedIndex != -1 {
			device := devices[selectedIndex]
			err := Wake(device.MAC)
			if err != nil {
				statusLabel.SetText("Error: " + err.Error())
			} else {
				statusLabel.SetText("Magic packet sent to " + device.Alias)
			}
		}
	}

	deleteBtn.OnTapped = func() {
		if selectedIndex != -1 {
			alias := devices[selectedIndex].Alias
			devices = append(devices[:selectedIndex], devices[selectedIndex+1:]...)
			saveMACs(devices)
			selectedIndex = -1
			table.UnselectAll()
			table.Refresh()
			wakeBtn.Disable()
			deleteBtn.Disable()
			poweroffBtn.Disable()
			statusLabel.SetText("Deleted: " + alias)
		}
	}

	poweroffBtn.OnTapped = func() {
		if selectedIndex != -1 {
			device := devices[selectedIndex]
			statusLabel.SetText("Sending poweroff to " + device.Alias + "...")
			go func() {
				err := Poweroff(device.Username, device.IP)
				if err != nil {
					statusLabel.SetText("SSH Error: " + err.Error())
				} else {
					statusLabel.SetText("Poweroff command sent to " + device.Alias)
				}
			}()
		}
	}

	// Adjusting layout for better visibility
	listContainer := container.NewVScroll(table)
	listContainer.SetMinSize(fyne.NewSize(500, 300))

	content := container.NewVBox(
		widget.NewLabel("Save and Wake devices:"),
		macEntry,
		aliasEntry,
		ipEntry,
		usernameEntry,
		addBtn,
		widget.NewSeparator(),
		listContainer,
		container.NewHBox(wakeBtn, deleteBtn, poweroffBtn),
		statusLabel,
	)

	myWindow.SetContent(content)
	myWindow.Resize(fyne.NewSize(520, 500))
	myWindow.ShowAndRun()
}
