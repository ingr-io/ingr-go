package ingr

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

type jsonCompatibilityValue struct {
	Name    string            `json:"name"`
	Items   []string          `json:"items"`
	Labels  map[string]string `json:"labels"`
	Enabled bool              `json:"enabled,omitempty"`
	At      time.Time         `json:"at,omitempty"`
	Raw     json.RawMessage   `json:"raw"`
}

func TestRecordsWriterPreservesLegacyJSONAndFraming(t *testing.T) {
	values := []any{
		[]string(nil), map[string]string(nil),
		map[string]string{"z": "last", "a": "<first>&"},
		string([]byte{0xff}),
		jsonCompatibilityValue{Name: "value", Raw: json.RawMessage(`{"html":"<value>"}`)},
	}
	var got, want bytes.Buffer
	writer := NewRecordsWriter(&got)
	if _, err := writer.WriteHeader("compatibility", []ColDef{{Name: "value"}}); err != nil {
		t.Fatal(err)
	}
	want.WriteString("# INGR.io | compatibility: value\n")
	for i, value := range values {
		encoded, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		want.Write(encoded)
		want.WriteByte('\n')
		if _, err := writer.WriteRecords(0, NewMapRecordEntry(i, map[string]any{"value": value})); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	fmt.Fprintf(&want, "# %d records", len(values))
	if !bytes.Equal(got.Bytes(), want.Bytes()) {
		t.Fatalf("output = %q, want %q", got.Bytes(), want.Bytes())
	}
}

func TestDecoderPreservesLegacyConcreteMemberMatching(t *testing.T) {
	input := "# INGR.io | compatibility: value\n" + `{"NAME":"first","name":"last","items":null,"labels":null}` + "\n# 1 record"
	var result struct {
		Value jsonCompatibilityValue `ingr:"value"`
	}
	if err := NewDecoder(strings.NewReader(input)).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if result.Value.Name != "last" || result.Value.Items != nil || result.Value.Labels != nil {
		t.Fatalf("value = %+v, want last with nil slices and maps", result.Value)
	}
}
