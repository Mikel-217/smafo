package structs

import "time"

// We just hold this in cache
// To lazy to make a table...
type AuthToken struct {
	UserId  uint
	Value   string
	Expires time.Time
}
