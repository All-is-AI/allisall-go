package allisall

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"testing"
)

const (
	snapshotV1JSON = `{"snapshot_version":1,"client_id":"client-1","cost":{"token_lines":[` +
		`{"model":"m","events":2,"tokens_in":10,"tokens_out":5,"in_rate":0.000000123456789,"out_rate":0.0006,"total":1.5}],` +
		`"coverage":{"uncosted_model_events":4}}}`
	snapshotV2JSON = `{"snapshot_version":2,"client_id":"client-1","cost":{"token_lines":[` +
		`{"model":"m","prompt_tokens_over":200000,"events":2,"tokens_in":10,"tokens_in_cache_read":4,` +
		`"tokens_in_cache_write":0,"tokens_in_cache_write_long":0,"tokens_out":5,` +
		`"input_per_million":0.123456,"output_per_million":0.60,"cache_read_per_million":null,` +
		`"cache_write_per_million":0.000001,"cache_write_long_per_million":null,"total":1.5}],` +
		`"coverage":{"untokened_events":3,"unpriceable_models":[{"model":"m","events":1,"reason":"cache_rate_missing"}]}}}`
)

func calculationWith(snapshot string) string {
	return `{"id":"calc-1","state":"draft","snapshot":` + snapshot + `}`
}

func TestCalculationSnapshotDecodesTheTypeOfItsVersion(t *testing.T) {
	t.Run("version 1", func(t *testing.T) {
		var c Calculation
		if err := json.Unmarshal([]byte(calculationWith(snapshotV1JSON)), &c); err != nil {
			t.Fatal(err)
		}
		s := c.Snapshot
		if s.SnapshotVersion != 1 || s.V1 == nil || s.V2 != nil {
			t.Fatalf("snapshot = %+v, want version 1 with V1 alone", s)
		}
		line := s.V1.Cost.TokenLines[0]
		if line.InRate.String() != "0.000000123456789" || line.OutRate.String() != "0.0006" {
			t.Errorf("rates = %s, %s; want each rate's digits", line.InRate, line.OutRate)
		}
		if s.V1.Cost.Coverage.UncostedModelEvents != 4 {
			t.Errorf("uncosted_model_events = %d, want 4", s.V1.Cost.Coverage.UncostedModelEvents)
		}
	})
	t.Run("version 2", func(t *testing.T) {
		var c Calculation
		if err := json.Unmarshal([]byte(calculationWith(snapshotV2JSON)), &c); err != nil {
			t.Fatal(err)
		}
		s := c.Snapshot
		if s.SnapshotVersion != 2 || s.V2 == nil || s.V1 != nil {
			t.Fatalf("snapshot = %+v, want version 2 with V2 alone", s)
		}
		line := s.V2.Cost.TokenLines[0]
		if line.InputPerMillion.String() != "0.123456" || line.OutputPerMillion.String() != "0.60" {
			t.Errorf("rates = %s, %s; want each rate's digits", line.InputPerMillion, line.OutputPerMillion)
		}
		if line.CacheReadPerMillion != nil || line.CacheWritePerMillion == nil || line.CacheWritePerMillion.String() != "0.000001" {
			t.Errorf("cache rates = %v, %v; want nil and 0.000001", line.CacheReadPerMillion, line.CacheWritePerMillion)
		}
		if line.PromptTokensOver == nil || *line.PromptTokensOver != 200000 || line.TokensInCacheRead != 4 {
			t.Errorf("line = %+v, want the tier's threshold and the cache count", line)
		}
		if s.V2.Cost.Coverage.UntokenedEvents != 3 {
			t.Errorf("untokened_events = %d, want 3", s.V2.Cost.Coverage.UntokenedEvents)
		}
	})
}

func TestCalculationSnapshotWritesBackWhatItRead(t *testing.T) {
	for _, in := range []string{snapshotV1JSON, snapshotV2JSON} {
		var s CalculationSnapshot
		if err := json.Unmarshal([]byte(in), &s); err != nil {
			t.Fatal(err)
		}
		b, err := json.Marshal(s)
		if err != nil {
			t.Fatal(err)
		}
		var again CalculationSnapshot
		if err := json.Unmarshal(b, &again); err != nil {
			t.Fatalf("decode %s: %v", b, err)
		}
		if again.SnapshotVersion != s.SnapshotVersion {
			t.Errorf("version %d came back as %d", s.SnapshotVersion, again.SnapshotVersion)
		}
		for _, rate := range []string{`"in_rate":0.000000123456789`, `"input_per_million":0.123456`} {
			if strings.Contains(in, rate) && !strings.Contains(string(b), rate) {
				t.Errorf("wrote %s, which lacks %s", b, rate)
			}
		}
	}

	if b, err := json.Marshal(CalculationSnapshot{}); err != nil || string(b) != "null" {
		t.Errorf("the zero snapshot wrote %s, %v; want null", b, err)
	}
	raw := json.RawMessage(`{"snapshot_version":3}`)
	for _, bad := range []CalculationSnapshot{
		{SnapshotVersion: 2, V1: &CalculationSnapshotV1{}},
		{SnapshotVersion: 1, V1: &CalculationSnapshotV1{}, V2: &CalculationSnapshotV2{}},
		{SnapshotVersion: 3},
		{SnapshotVersion: 1, V1: &CalculationSnapshotV1{}, Raw: raw},
		{SnapshotVersion: 2, Raw: raw},
		{SnapshotVersion: 3, V2: &CalculationSnapshotV2{}, Raw: raw},
	} {
		if _, err := json.Marshal(bad); err == nil {
			t.Errorf("Marshal(%+v) succeeded, want an error", bad)
		}
	}
}

func TestCalculationSnapshotNullLeavesTheZeroValue(t *testing.T) {
	var c Calculation
	if err := json.Unmarshal([]byte(`{"id":"calc-1","snapshot":null}`), &c); err != nil {
		t.Fatal(err)
	}
	if c.Snapshot.SnapshotVersion != 0 || c.Snapshot.V1 != nil || c.Snapshot.V2 != nil || c.Snapshot.Raw != nil {
		t.Errorf("snapshot = %+v, want the zero value", c.Snapshot)
	}
}

// TestCalculationSnapshotWithoutAVersionFailsTheResponse holds a snapshot
// whose version cannot be read to a decoding error naming the snapshot: a
// missing or null version, and one of the wrong JSON type.
func TestCalculationSnapshotWithoutAVersionFailsTheResponse(t *testing.T) {
	for name, snapshot := range map[string]string{
		"no version":        `{"client_id":"client-1"}`,
		"a null version":    `{"snapshot_version":null}`,
		"a version as text": `{"snapshot_version":"2"}`,
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t, func(int, *http.Request, recorded) (*http.Response, error) {
				return newResponse(200, "application/json", calculationWith(snapshot), "X-Request-Id", "r-1"), nil
			})
			_, err := h.client.Calculations.Get(context.Background(), "calc-1")
			if err == nil {
				t.Fatal("Get succeeded, want a decoding error")
			}
			if !errors.Is(err, ErrAllisall) {
				t.Errorf("err = %v, which does not match ErrAllisall", err)
			}
			if !strings.Contains(err.Error(), "/snapshot") {
				t.Errorf("err = %v, which does not name /snapshot", err)
			}
		})
	}
}

// TestTheTokenPricingSetsAreOpen decodes a cost basis and an unpriceable
// reason the SDK does not list: each keeps the value sent.
func TestTheTokenPricingSetsAreOpen(t *testing.T) {
	var event AttributedEvent
	if err := json.Unmarshal([]byte(`{"id":"e-1","cost_basis":"a_basis_added_later"}`), &event); err != nil {
		t.Fatal(err)
	}
	if event.CostBasis == nil || *event.CostBasis != "a_basis_added_later" || event.CostBasis.Valid() {
		t.Errorf("cost_basis = %v, want the unlisted value, not Valid", event.CostBasis)
	}
	if err := json.Unmarshal([]byte(`{"id":"e-1","cost_basis":"price_table"}`), &event); err != nil {
		t.Fatal(err)
	}
	if event.CostBasis == nil || *event.CostBasis != CostBasisPriceTable || !event.CostBasis.Valid() {
		t.Errorf("cost_basis = %v, want CostBasisPriceTable", event.CostBasis)
	}

	var model UnpriceableModel
	if err := json.Unmarshal([]byte(`{"model":"m","events":2,"reason":"a_reason_added_later"}`), &model); err != nil {
		t.Fatal(err)
	}
	if model.Reason != "a_reason_added_later" || model.Reason.Valid() {
		t.Errorf("reason = %q, want the unlisted value, not Valid", model.Reason)
	}
	if err := json.Unmarshal([]byte(`{"model":"m","events":2,"reason":"cache_rate_missing"}`), &model); err != nil {
		t.Fatal(err)
	}
	if model.Reason != UnpriceableReasonCacheRateMissing {
		t.Errorf("reason = %q, want UnpriceableReasonCacheRateMissing", model.Reason)
	}
}

// TestAPublicReportKeepsAnUnlistedSnapshotVersion decodes the public
// report's snapshot_version, an integer: a later version decodes too.
func TestAPublicReportKeepsAnUnlistedSnapshotVersion(t *testing.T) {
	for _, version := range []int{1, 2, 3} {
		var report PublicReport
		body := `{"client_name":"Acme","snapshot":{"snapshot_version":` + strconv.Itoa(version) + `}}`
		if err := json.Unmarshal([]byte(body), &report); err != nil {
			t.Fatalf("version %d: %v", version, err)
		}
		if report.Snapshot.SnapshotVersion != version {
			t.Errorf("snapshot_version = %d, want %d", report.Snapshot.SnapshotVersion, version)
		}
	}
}

// laterSnapshot is a snapshot of a version this SDK does not know, with
// members no known version has and money of 20 significant digits.
const laterSnapshot = `{"snapshot_version":3,"client_id":"client-1","cost":{"total":0.12345678901234567890,"lines_by_hour":[{"hour":1}]}}`

// TestCalculationSnapshotOfALaterVersionDecodes holds a later version to
// what the API may serve without a new API version: the response decodes,
// the version is read, and the snapshot is kept as received.
func TestCalculationSnapshotOfALaterVersionDecodes(t *testing.T) {
	h := newHarness(t, func(int, *http.Request, recorded) (*http.Response, error) {
		return newResponse(200, "application/json", calculationWith(laterSnapshot)), nil
	})
	c, err := h.client.Calculations.Get(context.Background(), "calc-1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	s := c.Snapshot
	if s.SnapshotVersion != 3 || s.V1 != nil || s.V2 != nil {
		t.Fatalf("snapshot = %+v, want version 3 with V1 and V2 nil", s)
	}
	if string(s.Raw) != laterSnapshot {
		t.Errorf("Raw = %s\nwant  %s", s.Raw, laterSnapshot)
	}

	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var again CalculationSnapshot
	if err := json.Unmarshal(b, &again); err != nil {
		t.Fatal(err)
	}
	if again.SnapshotVersion != 3 || string(again.Raw) != laterSnapshot {
		t.Errorf("written back and read again: version %d, Raw %s", again.SnapshotVersion, again.Raw)
	}

	for _, known := range []string{snapshotV1JSON, snapshotV2JSON} {
		var k CalculationSnapshot
		if err := json.Unmarshal([]byte(known), &k); err != nil {
			t.Fatal(err)
		}
		if k.Raw != nil {
			t.Errorf("version %d kept Raw %s, want nil", k.SnapshotVersion, k.Raw)
		}
	}
}
