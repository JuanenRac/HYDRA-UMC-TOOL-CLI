// =============================================================================
// HYDRA-UMC-TOOL-CLI - src/redact/gaps_test.go
// Copyright (C) 2026 JuanenRac (Electro Hobby 3D) <electrohobby3d@gmail.com>
// GPL-3.0-or-later - see LICENSE
// =============================================================================

package redact

import (
	"reflect"
	"strings"
	"testing"
)

func TestJSONKeepsValuesThatAreNotStringsOrNumbers(t *testing.T) {
	in := map[string]any{"password": true, "token": nil, "secret": []any{"plain"}}
	out := JSON(in).(map[string]any)
	if out["password"] != true {
		t.Errorf("a boolean under a secret key is kept as it is: %v", out["password"])
	}
	if out["token"] != nil {
		t.Errorf("a null under a secret key is kept as it is: %v", out["token"])
	}
	if !reflect.DeepEqual(out["secret"], []any{"plain"}) {
		t.Errorf("a list under a secret key is walked, not hidden: %v", out["secret"])
	}
}

func TestJSONHidesEveryNumberKindUnderASecretKey(t *testing.T) {
	in := map[string]any{"password": float64(1), "token": 2, "secret": int64(3)}
	out := JSON(in).(map[string]any)
	for key := range in {
		if out[key] != Marker {
			t.Errorf("%s was not hidden: %v", key, out[key])
		}
	}
}

func TestJSONLeavesOrdinaryKeysAndOtherTypesAlone(t *testing.T) {
	in := map[string]any{"count": 3, "ratio": 0.5, "name": "hydra", "ok": false}
	if got := JSON(in); !reflect.DeepEqual(got, in) {
		t.Errorf("ordinary values changed: %v", got)
	}
	for _, value := range []any{nil, true, 7, 1.5} {
		if got := JSON(value); got != value {
			t.Errorf("%v changed into %v", value, got)
		}
	}
}

func TestJSONWalksListsOfStringsAndNestedValues(t *testing.T) {
	text := "Authorization: Bearer abcdefghijklmnop1234"
	got := JSON([]string{text, "fine"}).([]any)
	if len(got) != 2 || strings.Contains(got[0].(string), "abcdefghijklmnop1234") || got[1] != "fine" {
		t.Errorf("a list of strings must be redacted item by item: %v", got)
	}
	nested := JSON(map[string]any{"outer": []any{map[string]any{"password": "hunter2"}}}).(map[string]any)
	inner := nested["outer"].([]any)[0].(map[string]any)
	if inner["password"] != Marker {
		t.Errorf("a secret key three levels down was not hidden: %v", inner)
	}
}

func TestJSONDoesNotChangeItsInput(t *testing.T) {
	in := map[string]any{"password": "hunter2", "list": []any{"a"}}
	JSON(in)
	if in["password"] != "hunter2" || !reflect.DeepEqual(in["list"], []any{"a"}) {
		t.Errorf("the input was modified: %v", in)
	}
}

func TestJSONOfEmptyContainers(t *testing.T) {
	if got := JSON(map[string]any{}); len(got.(map[string]any)) != 0 {
		t.Errorf("an empty map must stay empty: %v", got)
	}
	if got := JSON([]any{}); len(got.([]any)) != 0 {
		t.Errorf("an empty list must stay empty: %v", got)
	}
	if got := JSON([]string{}); len(got.([]any)) != 0 {
		t.Errorf("an empty string list must stay empty: %v", got)
	}
}

func TestLinesOfNothingIsAnEmptyListNotNil(t *testing.T) {
	for _, in := range [][]string{nil, {}} {
		got := Lines(in)
		if got == nil || len(got) != 0 {
			t.Errorf("Lines(%v) must be an empty, non-nil list: %#v", in, got)
		}
	}
}

func TestLinesKeepTheirCountAndOrder(t *testing.T) {
	in := []string{"first", "", "third"}
	got := Lines(in)
	if !reflect.DeepEqual(got, in) {
		t.Errorf("lines without a secret must come back as they were: %#v", got)
	}
}

func TestLinesRecogniseAPEMBlockCutOverEntries(t *testing.T) {
	in := []string{
		"before",
		"-----" + "BEGIN PRIVATE KEY-----",
		"MIIEvQIBADANBgkqhkiG9w0BAQEFAASCBKcwggSjAgEAAoIBAQC7VJTUt9Us8cKj",
		"-----" + "END PRIVATE KEY-----",
		"after",
	}
	got := Lines(in)
	if strings.Contains(strings.Join(got, "\n"), "MIIEvQIBADANBg") {
		t.Errorf("the key body survived: %#v", got)
	}
	if got[0] != "before" || got[len(got)-1] != "after" {
		t.Errorf("the lines around the block must stay: %#v", got)
	}
}

func TestSecretsOfAnEmptyStringIsEmpty(t *testing.T) {
	if got := Secrets(""); got != "" {
		t.Errorf("got %q", got)
	}
}
