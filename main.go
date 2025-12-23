package main

import (
	"encoding/json"
	"os"
)

const macsFile = "macs.json"

type Device struct {
	MAC      string `json:"mac"`
	Alias    string `json:"alias"`
	IP       string `json:"ip"`
	Username string `json:"username"`
}

func loadMACs() ([]Device, error) {
	data, err := os.ReadFile(macsFile)
	if err != nil {
		if os.IsNotExist(err) {
			return []Device{}, nil
		}
		return nil, err
	}
	var devices []Device
	err = json.Unmarshal(data, &devices)
	if err != nil {
		// Try legacy format []string
		var legacyMacs []string
		if err2 := json.Unmarshal(data, &legacyMacs); err2 == nil {
			for _, m := range legacyMacs {
				devices = append(devices, Device{MAC: m, Alias: ""})
			}
			return devices, nil
		}
		return nil, err
	}
	return devices, err
}

func saveMACs(devices []Device) error {
	data, err := json.Marshal(devices)
	if err != nil {
		return err
	}
	return os.WriteFile(macsFile, data, 0644)
}

func main() {
	runGUI()
}
