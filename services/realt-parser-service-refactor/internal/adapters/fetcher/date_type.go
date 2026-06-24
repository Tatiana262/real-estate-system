package fetcher

import (
	"fmt"
	"strings"
	"time"
)

type DateOnly time.Time

// UnmarshalJSON вызывается АВТОМАТИЧЕСКИ, когда json.Unmarshal читает данные от Realt API.
func (d *DateOnly) UnmarshalJSON(b []byte) error {
	str := strings.Trim(string(b), `"`)

	if str == "null" || str == "" {
		return nil
	}

	t, err := time.Parse(time.RFC3339, str)
	if err != nil {
		t, err = time.Parse("2006-01-02", str)
		if err != nil {
			return fmt.Errorf("error DateOnly parsing: %w", err)
		}
	}

	*d = DateOnly(t)
	return nil
}

// MarshalJSON вызывается АВТОМАТИЧЕСКИ, когда вы конвертируете итоговую структуру обратно в JSON
func (d DateOnly) MarshalJSON() ([]byte, error) {
	t := time.Time(d)

	if t.IsZero() {
		return []byte("null"), nil
	}

	formatted := fmt.Sprintf(`"%s"`, t.Format("2006-01-02"))
	return []byte(formatted), nil
}
