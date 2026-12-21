package global

import "time"

// For cache keys
const (
	REQUEST_ID_KEY = "REQ_ID"
)

// For path param keys
const (
	LANG_PATH_KEY         = "lang_id"
	PACKAGE_TYPE_PATH_KEY = "packg_id"
)

const (
	REQUEST_TIMEOUT = 2 * time.Second
)
