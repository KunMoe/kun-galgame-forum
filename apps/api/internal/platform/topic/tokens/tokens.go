// Package tokens is a list of strings stored as JSON in a text column, empty
// text when there are none.
package tokens

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
)

type List []string

func (t List) Value() (driver.Value, error) {
	if len(t) == 0 {
		return "", nil
	}
	b, err := json.Marshal([]string(t))
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

func (t *List) Scan(src any) error {
	var s string
	switch v := src.(type) {
	case nil:
	case string:
		s = v
	case []byte:
		s = string(v)
	default:
		return fmt.Errorf("tokens.List: unsupported Scan type %T", src)
	}
	*t = nil
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return json.Unmarshal([]byte(s), (*[]string)(t))
}
