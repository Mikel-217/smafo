package global

import "errors"

var (
	ERR_STRING_EMPTY   = errors.New("ERROR: string is empty!")
	ERR_TOO_MUCH       = errors.New("ERROR: too much data returned!")
	ERR_ID_INVALID     = errors.New("ERROR: id invalid")
	ERR_CACHE_OUTDATED = errors.New("ERROR: cache outdated")
)
