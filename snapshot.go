package allisall

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

// CalculationSnapshot is the ROI result a calculation froze when it was
// created. It is never rewritten, so it keeps the shape of the version it
// was stored in. Read SnapshotVersion first: V1 is set when it is 1, and V2
// when it is 2.
//
// Version 2 is the [RoiResult] shape, which every calculation created now
// stores. Version 1 is the [RoiResultV1] shape: its token rates are per
// 1,000 tokens, and its coverage counts uncosted model events.
//
// The API may serve a later version without a new API version. Such a
// snapshot decodes without an error: SnapshotVersion holds its version, V1
// and V2 are nil, and Raw holds the snapshot's JSON as received, so money
// in it keeps every digit. Handle a version you do not know in the default
// case of a switch on SnapshotVersion, relying on nothing in Raw but
// snapshot_version.
type CalculationSnapshot struct {
	// SnapshotVersion is the version the snapshot was stored in.
	SnapshotVersion int
	// V1 is the snapshot when SnapshotVersion is 1, and nil otherwise.
	V1 *CalculationSnapshotV1
	// V2 is the snapshot when SnapshotVersion is 2, and nil otherwise.
	V2 *CalculationSnapshotV2
	// Raw is the snapshot's JSON, as received, when SnapshotVersion is
	// neither 1 nor 2, and nil otherwise.
	Raw json.RawMessage
}

// UnmarshalJSON reads snapshot_version, then decodes the snapshot into the
// type of that version, or keeps its JSON in Raw for a later version. A
// JSON null leaves s as it is. An absent or null snapshot_version, or one
// that is not an integer, is an error.
func (s *CalculationSnapshot) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var head struct {
		SnapshotVersion *int `json:"snapshot_version"`
	}
	if err := json.Unmarshal(data, &head); err != nil {
		return err
	}
	if head.SnapshotVersion == nil {
		return errors.New("snapshot_version is absent or null")
	}
	switch version := *head.SnapshotVersion; version {
	case 1:
		var v CalculationSnapshotV1
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		*s = CalculationSnapshot{SnapshotVersion: 1, V1: &v}
	case 2:
		var v CalculationSnapshotV2
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		*s = CalculationSnapshot{SnapshotVersion: 2, V2: &v}
	default:
		*s = CalculationSnapshot{SnapshotVersion: version, Raw: bytes.Clone(data)}
	}
	return nil
}

// MarshalJSON writes the version the snapshot holds, as the API sent it:
// V1, V2, or Raw for any other version. The zero CalculationSnapshot, which
// a JSON null decodes to, is written as null. A value whose fields do not
// match its version is refused.
func (s CalculationSnapshot) MarshalJSON() ([]byte, error) {
	switch {
	case s.SnapshotVersion == 0 && s.V1 == nil && s.V2 == nil && s.Raw == nil:
		return []byte("null"), nil
	case s.SnapshotVersion == 1 && s.V1 != nil && s.V2 == nil && s.Raw == nil:
		return json.Marshal(s.V1)
	case s.SnapshotVersion == 2 && s.V2 != nil && s.V1 == nil && s.Raw == nil:
		return json.Marshal(s.V2)
	case s.SnapshotVersion != 1 && s.SnapshotVersion != 2 && s.V1 == nil && s.V2 == nil && s.Raw != nil:
		return s.Raw, nil
	}
	return nil, fmt.Errorf("allisall: a CalculationSnapshot of snapshot_version %d must hold that version alone", s.SnapshotVersion)
}
