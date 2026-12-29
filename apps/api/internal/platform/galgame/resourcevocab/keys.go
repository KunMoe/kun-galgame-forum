package resourcevocab

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

type Keys []string

func (k *Keys) Scan(src any) error {
	*k = Keys{}
	switch v := src.(type) {
	case nil:
		return nil
	case []byte:
		if len(v) == 0 {
			return nil
		}
		return json.Unmarshal(v, (*[]string)(k))
	case string:
		if v == "" {
			return nil
		}
		return json.Unmarshal([]byte(v), (*[]string)(k))
	default:
		return fmt.Errorf("resourcevocab: cannot scan %T into Keys", src)
	}
}

func (k Keys) Value() (driver.Value, error) {
	if k == nil {
		return "[]", nil
	}
	b, err := json.Marshal([]string(k))
	if err != nil {
		return nil, err
	}
	return string(b), nil
}
