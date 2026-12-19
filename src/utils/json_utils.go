package utils

import (
	"context"
	"encoding/json"
	"net/http"
)

func DeserializeHttpRequest[T any](ctx context.Context, r http.Request) (T, error) {

	var item T

	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		return item, err
	}

	return item, nil
}

func DeserializeBytes[T any](ctx context.Context, content []byte) (T, error) {

	var item T

	if err := json.Unmarshal(content, &item); err != nil {
		return item, err
	}

	return item, nil
}

func SerializeHttpRequest(ctx context.Context, w http.ResponseWriter, statusCode int, data any) error {

	jsonData, err := json.Marshal(data)

	if err != nil {
		RespondWithError(ctx, w, err, http.StatusInternalServerError)
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	w.Write(jsonData)

	return nil
}
