// Copyright 2026 High Five Labs
// SPDX-License-Identifier: Apache-2.0

package extensions

import (
	"net/http"
	"testing"
)

// Only a log pipeline's "Non existing pipeline" answer to a read is not found.
func TestDeletedLogPipelineIsNotFound(t *testing.T) {
	const gone = `{"error":{"code":"InvalidArgument","message":"Non existing pipeline"}}`
	for _, c := range []struct {
		method, path string
		status       int
		body         string
		want         bool
	}{
		{http.MethodGet, "/api/v1/logs/config/pipelines/abc", 400, gone, true},
		{http.MethodGet, "/api/v1/logs/config/pipelines/abc", 400, `{"errors":["bad filter"]}`, false},
		{http.MethodGet, "/api/v1/logs/config/pipelines/abc", 403, gone, false},
		{http.MethodPut, "/api/v1/logs/config/pipelines/abc", 400, gone, false},
		{http.MethodGet, "/api/v1/dashboard/abc", 400, gone, false},
	} {
		if got := Vendor.NotFoundReq(c.method, c.path, c.status, []byte(c.body)); got != c.want {
			t.Errorf("%s %s %d %s: not found = %v, want %v", c.method, c.path, c.status, c.body, got, c.want)
		}
	}
}
