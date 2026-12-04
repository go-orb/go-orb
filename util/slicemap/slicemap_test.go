package slicemap

import "testing"

func TestSetValueNilIntermediateMap(t *testing.T) {
	data := map[string]any{
		"a": map[string]any(nil),
	}

	SetValue(data, []string{"a", "b"}, "ok")

	got, err := Lookup(data, []string{"a", "b"})
	if err != nil || got != "ok" {
		t.Fatalf("Lookup(a.b) = %v, %v; want ok, nil", got, err)
	}
}

func TestCopyMapDeepCopiesSlices(t *testing.T) {
	orig := map[string]any{
		"strs": []string{"a", "b"},
		"list": []any{map[string]any{"k": "v"}},
	}

	cp := CopyMap(orig)

	cpStrs, ok := cp["strs"].([]string)
	if !ok {
		t.Fatal("expected []string")
	}

	cpStrs[0] = "mutated"

	cpList, ok := cp["list"].([]any)
	if !ok {
		t.Fatal("expected []any")
	}

	cpElem, ok := cpList[0].(map[string]any)
	if !ok {
		t.Fatal("expected map[string]any")
	}

	cpElem["k"] = "mutated"

	origStrs, ok := orig["strs"].([]string)
	if !ok || origStrs[0] != "a" {
		t.Fatal("mutating copied []string mutated original")
	}

	origList, ok := orig["list"].([]any)
	if !ok {
		t.Fatal("expected []any")
	}

	origElem, ok := origList[0].(map[string]any)
	if !ok || origElem["k"] != "v" {
		t.Fatal("mutating copied map inside []any mutated original")
	}
}
