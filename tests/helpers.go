package tests

import (
	"encoding/json"
	"io"
	"strings"
	"testing"
)

func NewBodyReader(body map[string]any, t *testing.T) io.Reader {
	t.Helper()
	bodyStr, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal json: %v", err)
	}
	return strings.NewReader(string(bodyStr))
}

func ReadBody(st *map[string]any, body io.ReadCloser, t *testing.T) error {
	t.Helper()
	return json.NewDecoder(body).Decode(st)
}
