package utils

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Mikel-217/smafo/global"
	globalerrors "github.com/Mikel-217/smafo/global/errors"
)

type httpErrorResponse struct {
	RequestId string `json:"http-request-id"`
	Error     error  `json:"error"`
}

func RespondWithError(ctx context.Context, w http.ResponseWriter, err error, statusCode int) error {

	// Get the requestId
	reqId := ctx.Value(global.REQUEST_ID_KEY).(string)

	tmp := httpErrorResponse{RequestId: reqId, Error: err}

	jsonData, err := json.Marshal(tmp)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	w.Write(jsonData)

	return nil
}

func GetPathParam(r *http.Request, paramName string) (string, error) {

	if paramName == "" {
		return "", globalerrors.ERR_STRING_EMPTY
	}

	return r.PathValue(paramName), nil
}

func GetUIntPathParam(r *http.Request, paramName string) (uint, error) {

	stringVal, err := GetPathParam(r, paramName)

	if err != nil {
		return 0, err
	}

	val, err := strconv.Atoi(stringVal)

	if err != nil {
		return 0, err
	}

	return uint(val), nil
}
