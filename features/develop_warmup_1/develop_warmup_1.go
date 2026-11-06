// Package develop_warmup_1 implements develop-warmup-1 (HEL-699); branch-only code.
package develop_warmup_1

import "encoding/json"

// Policy decides whether develop-warmup-1 applies to a record.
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
	m["processed_by"] = "develop-warmup-1"
	return json.Marshal(m)
}
