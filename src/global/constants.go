package global

import "time"

// For context keys
const (
	REQUEST_ID_KEY = "REQ_ID"
)

// For path param keys
const (
	LANG_PATH_KEY         = "lang_id"
	PACKAGE_TYPE_PATH_KEY = "packg_id"
	OS_PATH_KEY           = "os_id"
	OS_PATH_KEY_NAME      = "os_name"
	APP_PATH_KEY          = "app_id"
)

const (
	REQUEST_TIMEOUT = 2 * time.Second
)
