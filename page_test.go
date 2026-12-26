package main

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/loom-racing/loom/sdk"
	"github.com/loom-racing/loom/sdk/sdktest"
)

func TestPage(t *testing.T) {
	m, err := newDevice(sdk.Decoder(`port = "seat"`))
	if err != nil {
		t.Fatal(err)
	}
	h := sdktest.NewHost("dev")
	h.Start(t, m)
	h.WaitFor(t, func() bool { return h.Page() != nil })
	for path, want := range map[string]string{"/": "page-title", "/options": `"port":"seat"`} {
		rec := httptest.NewRecorder()
		h.Page().ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), want) {
			t.Errorf("%s: %d %s", path, rec.Code, rec.Body)
		}
	}
}
