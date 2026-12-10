// Copyright 2026 High Five Labs
// SPDX-License-Identifier: Apache-2.0

package extensions

import (
	"bytes"
	"net/http"
	"strings"

	"github.com/highfivelabs/krm-rest-runtime/rest"
)

// Vendor is how the manager reaches Datadog.
var Vendor = &rest.Vendor{
	Name:           "datadog",
	DefaultBaseURL: "https://api.datadoghq.com",
	// AllowedHosts: under the "public" endpoint policy (--endpoints),
	// only these. Every Datadog site's API host: api.datadoghq.com, api.us3.datadoghq.com,
	// api.datadoghq.eu, api.ddog-gov.com, ... (the Secret's "site").
	AllowedHosts:   []string{"*.datadoghq.com", "*.datadoghq.eu", "*.ddog-gov.com"},
	CredentialKeys: []string{"apiKey", "appKey"},
	Authorize: func(r *http.Request, c map[string]string) {
		r.Header.Set("DD-API-KEY", c["apiKey"])
		r.Header.Set("DD-APPLICATION-KEY", c["appKey"])
	},
	// The Secret's optional "site" key (datadoghq.eu, us5.datadoghq.com, ...)
	// picks the region when the Connection names no base URL.
	BaseURL: func(c map[string]string) string {
		if s := c["site"]; s != "" {
			return "https://api." + s
		}
		return ""
	},
	// A deleted log pipeline answers a read with 400 "Non existing
	// pipeline", not 404.
	NotFoundReq: func(method, path string, status int, body []byte) bool {
		return method == http.MethodGet && status == http.StatusBadRequest &&
			strings.HasPrefix(path, "/api/v1/logs/config/pipelines/") &&
			bytes.Contains(body, []byte("Non existing pipeline"))
	},
}
