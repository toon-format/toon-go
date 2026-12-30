package toon_test

import (
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/toon-format/toon-go"
)

func TestMarshalNormalization(t *testing.T) {
	payload := struct {
		Timestamp time.Time `toon:"timestamp"`
		NotANum   float64   `toon:"nan"`
		Big       *big.Int  `toon:"big"`
	}{
		Timestamp: time.Date(2025, 10, 31, 12, 0, 0, 0, time.UTC),
		NotANum:   math.NaN(),
		Big:       big.NewInt(0).Exp(big.NewInt(10), big.NewInt(6), nil),
	}

	doc, err := toon.MarshalString(payload)
	if err != nil {
		t.Fatalf("MarshalString: %v", err)
	}

	lines := strings.Split(doc, "\n")
	if !slices.Contains(lines, "timestamp: \"2025-10-31T12:00:00Z\"") {
		t.Fatalf("timestamp line missing: %v", lines)
	}
	if !slices.Contains(lines, "nan: null") {
		t.Fatalf("NaN normalization missing: %v", lines)
	}
	if !slices.Contains(lines, "big: 1000000") {
		t.Fatalf("big int normalization missing: %v", lines)
	}
}

func TestMarshalLargeIntegerPrecision(t *testing.T) {
	payload := map[string]any{
		"safe":  int64(9007199254740991),
		"large": int64(9007199254740993),
		"huge":  big.NewInt(0).Exp(big.NewInt(10), big.NewInt(18), nil),
	}

	doc, err := toon.MarshalString(payload)
	if err != nil {
		t.Fatalf("MarshalString: %v", err)
	}

	lines := strings.Split(doc, "\n")
	if !slices.Contains(lines, "safe: 9007199254740991") {
		t.Fatalf("safe integer should remain numeric: %v", lines)
	}
	if !slices.Contains(lines, "large: \"9007199254740993\"") {
		t.Fatalf("large integer should be quoted: %v", lines)
	}
	if !slices.Contains(lines, "huge: \"1000000000000000000\"") {
		t.Fatalf("huge integer should be quoted: %v", lines)
	}

	value, err := toon.DecodeString(doc)
	if err != nil {
		t.Fatalf("DecodeString: %v", err)
	}
	root := value.(map[string]any)
	if root["large"] != "9007199254740993" {
		t.Fatalf("large integer decode mismatch: %#v", root["large"])
	}
	if root["huge"] != "1000000000000000000" {
		t.Fatalf("huge integer decode mismatch: %#v", root["huge"])
	}
}

func TestMarshalFloat32ShortestDigits(t *testing.T) {
	doc, err := toon.MarshalString([]float32{0.1, 1e-6, 3.4e38})
	if err != nil {
		t.Fatalf("MarshalString: %v", err)
	}
	expectLines(t, doc, "[3]: 0.1,0.000001,3.4e+38")
}

func TestNamedTypesRoundTrip(t *testing.T) {
	type (
		role    string
		enabled bool
		id      int
		flags   uint8
		score   float64
		weight  float32
	)
	type record struct {
		Role    role        `toon:"role"`
		Enabled enabled     `toon:"enabled"`
		ID      id          `toon:"id"`
		Flags   flags       `toon:"flags"`
		Score   score       `toon:"score"`
		Weight  weight      `toon:"weight"`
		Next    *role       `toon:"next"`
		Roles   []role      `toon:"roles"`
		Counts  map[role]id `toon:"counts"`
	}

	next := role("user")
	want := record{
		Role:    "admin",
		Enabled: true,
		ID:      -7,
		Flags:   3,
		Score:   1.5,
		Weight:  0.1,
		Next:    &next,
		Roles:   []role{"admin", "user"},
		Counts:  map[role]id{"admin": 1, "user": 2},
	}
	doc, err := toon.MarshalString(want)
	if err != nil {
		t.Fatalf("MarshalString: %v", err)
	}
	expectLines(t, doc,
		"role: admin",
		"enabled: true",
		"id: -7",
		"flags: 3",
		"score: 1.5",
		"weight: 0.1",
		"next: user",
		"roles[2]: admin,user",
		"counts:",
		"  admin: 1",
		"  user: 2",
	)

	var got record
	if err := toon.UnmarshalString(doc, &got); err != nil {
		t.Fatalf("UnmarshalString: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("round trip mismatch: got %#v, want %#v", got, want)
	}
}

func TestMarshalNamedLargeInteger(t *testing.T) {
	type id int64
	type hash uint64
	doc, err := toon.MarshalString([]any{id(-1 << 60), hash(1 << 63)})
	if err != nil {
		t.Fatalf("MarshalString: %v", err)
	}
	expectLines(t, doc, "[2]: \"-1152921504606846976\",\"9223372036854775808\"")
}

func TestUnmarshalNamedMapKey(t *testing.T) {
	type key string
	var got map[key]int
	if err := toon.UnmarshalString("a: 1", &got); err != nil {
		t.Fatalf("UnmarshalString: %v", err)
	}
	if got["a"] != 1 {
		t.Fatalf("unexpected map: %#v", got)
	}
}

func TestMarshalCustomTimeFormatter(t *testing.T) {
	ts := time.Date(2024, 1, 2, 3, 4, 5, 6, time.UTC)
	doc, err := toon.MarshalString(map[string]any{"ts": ts, "ptr": &ts}, toon.WithTimeFormatter(func(t time.Time) string {
		return t.Format(time.RFC822)
	}))
	if err != nil {
		t.Fatalf("MarshalString: %v", err)
	}
	expectLines(t, doc, "ptr: \"02 Jan 24 03:04 UTC\"", "ts: \"02 Jan 24 03:04 UTC\"")
}

func TestMarshalJSONNumberPointer(t *testing.T) {
	n := json.Number("123")
	doc, err := toon.MarshalString(map[string]any{"v": n, "p": &n})
	if err != nil {
		t.Fatalf("MarshalString: %v", err)
	}
	expectLines(t, doc, "p: 123", "v: 123")
}

func TestStringerNormalization(t *testing.T) {
	val := struct {
		ID fmt.Stringer `toon:"id"`
	}{
		ID: stringer("abc-123"),
	}
	doc, err := toon.MarshalString(val)
	if err != nil {
		t.Fatalf("MarshalString: %v", err)
	}
	expectLines(t, doc, "id: abc-123")
}

func TestMarshalNilStringerPointer(t *testing.T) {
	val := struct {
		When *time.Time `toon:"when"`
		ID   *stringer  `toon:"id"`
	}{}
	doc, err := toon.MarshalString(val)
	if err != nil {
		t.Fatalf("MarshalString: %v", err)
	}
	expectLines(t, doc, "when: null", "id: null")
}

type stringer string

func (s stringer) String() string {
	return string(s)
}
