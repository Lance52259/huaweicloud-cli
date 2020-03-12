package util

import (
	"encoding/json"
	"testing"
)

var data []byte = []byte(`{"Name":"Barron Trump","Age":12,
	"Parents":[{"first":"Melania", "last":"Trump"},{"Fist":"Donald","Last":"Trump"}], 
	"Address": {"City":"New York", "Street":"Carlton Rd"},
	"Citizenship": ["China","USA","Canada"] }`)
var dataArray = []byte(`["China","USA","Canada"]`)

func TestJsonObject(t *testing.T) {
	var omap interface{}
	err := json.Unmarshal(data, &omap)
	if err != nil {
		t.Fatal("Unmarshal failed.", err)
	}

	t.Log(omap)
	if !IsJsonObject(omap) {
		t.Fatal("It should be JsonObject")
	}

	Set(omap, "Address.ZipCode", "L3R 1Z5")
	Set(omap, "Address.StreetNum", 68)
	Set(omap, "Hometown", "Markham")
	t.Log(omap)

	if GetString(omap, "Hometown") != "Markham" {
		t.Fatal("Set String Failed.")
	}

	if v := GetInt(omap, "Address.StreetNum"); v != 68 {
		t.Fatal("Set/Get Int Failed.", v)
	}

}

func TestJsonArray(t *testing.T) {
	var da interface{}
	err := json.Unmarshal(dataArray, &da)
	if err != nil {
		t.Fatal("Unmarshal failed.", err)
	}

	t.Log(da)
	if IsJsonObject(da) {
		t.Fatal("It should not be JsonObject. (It should be an JsonArray.")
	}

}
