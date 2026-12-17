package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

// https://lamzu.net/Config/env-models.json — only operational USB IDs.
// Shared receivers identify the link, not the paired model.
//
//go:embed lamzu_models.json
var lamzuModelJSON []byte

var lamzuMice = loadLamzuMice()

func loadLamzuMice() map[usbID]usbMouseProfile {
	profiles := make(map[usbID]usbMouseProfile)
	var models []struct {
		Name             string
		Wired, Receivers []string
	}
	if err := json.Unmarshal(lamzuModelJSON, &models); err != nil {
		panic(err)
	}
	for _, model := range models {
		for i, ids := range [][]string{model.Wired, model.Receivers} {
			for _, id := range ids {
				var vid, pid uint16
				if _, err := fmt.Sscanf(id, "%04x:%04x", &vid, &pid); err != nil || pid == 0 || len(id) != 9 {
					panic("invalid LAMZU USB ID: " + id)
				}
				protocol := lamzuAurora
				switch vid {
				case 0x25a7:
					protocol = compXSplit
				case 0x3554:
					protocol = compX
				case 0x373e, 0x37b0:
				default:
					panic("unknown LAMZU VID: " + id)
				}
				key := usbID{vid, pid}
				if _, exists := profiles[key]; exists {
					panic("duplicate LAMZU USB ID: " + id)
				}
				profiles[key] = usbMouseProfile{"lamzu", "LAMZU " + model.Name, protocol, i == 1}
			}
		}
	}
	return profiles
}

// First-generation Atlantis OG shares its identifiers with other brands.
// Require an explicit product string on both HID collections.
func lamzuOG(key usbID, product string) bool {
	return key.vid == 0x25a7 && lamzuMice[key].protocol == compXSplit &&
		strings.EqualFold(strings.TrimSpace(product), "LAMZU Atlantis OG")
}

// Aurora uses unnumbered 64-byte Feature reports. The leading zero is the
// Windows report ID. Keep the read path separate from configuration writes.
func lamzuQuery(cmd, profile byte) []byte {
	q := make([]byte, 65)
	q[3], q[4], q[6] = 2, 2, cmd
	switch cmd {
	case 0x83, 0x85: // battery, active profile
		if profile != 0 {
			return nil
		}
		if cmd == 0x85 {
			q[4] = 1
		}
	case 0x80, 0x81, 0x82, 0x8d: // rate, DPI table, active stage, independent axes
		if profile < 1 || profile > 5 {
			return nil
		}
		q[5], q[7] = 1, profile
		if cmd == 0x81 {
			q[4], q[8] = 10, 5
		}
	default:
		return nil
	}
	return q
}

func validLamzuQuery(q []byte) bool {
	return len(q) == 65 && bytes.Equal(q, lamzuQuery(q[6], q[7]))
}

func lamzuRead(read reportReader, cmd, profile byte) ([]byte, error) {
	q := lamzuQuery(cmd, profile)
	if q == nil {
		return nil, errUnsupported
	}
	payload := func(b []byte) []byte {
		if len(b) == 65 && b[0] == 0 {
			b = b[1:]
		}
		if (len(b) != 64 && len(b) != 65) || b[0] != 0xa1 || b[4] != q[5] || b[5] != cmd {
			return nil
		}
		n := int(b[3])
		if cmd == 0x81 {
			if b[7] < 1 || b[7] > 5 || n < 2+4*int(b[7]) || n > 58 {
				return nil
			}
		} else if n != int(q[4]) {
			return nil
		}
		if profile != 0 && b[6] != profile {
			return nil
		}
		return b[6 : 6+n]
	}
	b, err := read(q, func(b []byte) bool { return payload(b) != nil })
	if err != nil {
		return nil, err
	}
	p := payload(b)
	if p == nil {
		return nil, errFrame
	}
	return p, nil
}

func lamzuBattery(read reportReader, protocol mouseProtocol, key usbID) (reading, error) {
	if protocol == lamzuAurora {
		b, err := lamzuRead(read, 0x83, 0)
		if err != nil {
			return reading{}, err
		}
		return batteryValue(b[1], b[0])
	}
	b, err := read(batteryQuery(protocol), func(b []byte) bool {
		_, err := parseExtraBattery(protocol, key, b)
		return err == nil
	})
	if err != nil {
		return reading{}, err
	}
	return parseExtraBattery(protocol, key, b)
}
