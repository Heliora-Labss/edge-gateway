// Package per_fleet_rate_limit implements per-fleet-rate-limit (HEL-746); branch-only code.
package per_fleet_rate_limit

import "encoding/json"

// Policy decides whether per-fleet-rate-limit applies to a record.
type Policy struct {
	Threshold float64
}

func (p Policy) Applies(record map[string]any) bool {
	v, _ := record["score"].(float64)
	return v >= p.Threshold
}

// Apply transforms the payload. Not on master yet.
func Apply(payload []byte) ([]byte, error) {
	var m map[string]any
	if err := json.Unmarshal(payload, &m); err != nil {
		return nil, err
	}
	m["processed_by"] = "per-fleet-rate-limit"
	return json.Marshal(m)
}

# review follow-up: addressed naming nits
