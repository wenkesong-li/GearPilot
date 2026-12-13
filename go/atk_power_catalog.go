package main

import (
	_ "embed"
	"encoding/json"
	"strconv"
)

// ATK HUB 型号与公开 CompX 电量设备表的交集。设置页与 HID 枚举共用此表。
//go:embed atk_power_models.json
var atkModelJSON []byte

func loadATKPowerNames() map[uint16]string {
	var entries map[string]string
	if err := json.Unmarshal(atkModelJSON, &entries); err != nil {
		panic(err)
	}
	models := make(map[uint16]string, len(entries))
	for key, name := range entries {
		pid, err := strconv.ParseUint(key, 16, 16)
		if err != nil {
			panic(err)
		}
		models[uint16(pid)] = name
	}
	return models
}
