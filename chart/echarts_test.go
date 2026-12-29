package chart

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"strings"
	"testing"
)

func TestOutsideTooltipMetadata(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		data, err := json.Marshal(EChartsConfig{TooltipOutside: enabled})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), `"tooltipOutside":true`) != enabled {
			t.Fatalf("outside tooltip opt-in %v serialized as %s", enabled, data)
		}
	}
}

func TestNativeOptionsRejectLegacyAndExecutableValues(t *testing.T) {
	for _, value := range []any{nil, []int{1}, "not an object", EChartsOption{"datasets": []int{1}}, EChartsOption{"x": func() {}}} {
		if _, err := MarshalEChartsOption(value); err == nil {
			t.Errorf("Accepted invalid option %T", value)
		}
	}
}

func TestNativeOptionWireFormat(t *testing.T) {
	type sample struct {
		Hidden bool  `json:"hidden,omitempty"`
		Values []int `json:"values"`
	}
	got, err := MarshalEChartsOption(EChartsOption{"z": "<>&", "a": sample{}})
	if err != nil || got != `{"a":{"values":null},"z":"\u003c\u003e\u0026"}` {
		t.Fatalf("option = %s, %v", got, err)
	}
	for _, raw := range []jsontext.Value{jsontext.Value(`{"x":1,"x":2}`), jsontext.Value("{\"x\":\"\xff\"}")} {
		if _, err := MarshalEChartsOption(raw); err == nil {
			t.Errorf("accepted %q", raw)
		}
	}
	zero := 0
	data, err := json.Marshal(EChartsConfig{Events: EChartsEvents{Zoom: true}, Formats: []EChartsFormatBinding{{Format: EChartsValueFormat{Precision: &zero}}}})
	if err != nil || string(data) != `{"formats":[{"target":"","format":{"precision":0}}],"events":{"zoom":true}}` {
		t.Fatalf("config = %s, %v", data, err)
	}
}
