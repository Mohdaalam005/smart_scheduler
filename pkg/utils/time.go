package utils

import "time"

// MustParseRFC3339 parses or panics (test helpers)
func MustParseRFC3339(s string) time.Time {
    t, err := time.Parse(time.RFC3339, s)
    if err != nil {
        panic(err)
    }
    return t
}


