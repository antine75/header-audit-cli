package main

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestWriteReportJSON(t *testing.T) {
	var buf bytes.Buffer
	results := []result{{URL: "https://archive.test", Score: 2, MaxScore: 6}}
	low := writeReport(&buf, results, true, false, 3)
	if low != 1 {
		t.Fatalf("low = %d", low)
	}
	var decoded []result
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded) != 1 || decoded[0].Score != 2 {
		t.Fatalf("decoded = %#v", decoded)
	}
}
