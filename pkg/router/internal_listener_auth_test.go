// SPDX-FileCopyrightText: The Fission Authors
//
// SPDX-License-Identifier: Apache-2.0

package router

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	hmacauth "github.com/fission/fission/pkg/auth/hmac"
)

func TestInternalListenerVerifies(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, verify, guard string
		want                bool
	}{
		{"unset verifies", "", "true", true},
		{"true verifies", "true", "true", true},
		{"garbage verifies", "nope", "true", true},
		{"false without the guard keeps verifying", "false", "", true},
		{"false with the guard off keeps verifying", "false", "false", true},
		{"false with the guard on skips", "false", "true", false},
		{"FALSE with the guard on skips", " FALSE ", "True", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, c.want, internalListenerVerifies(logr.Discard(), c.verify, c.guard))
		})
	}
}

func TestInternalListenerHandler(t *testing.T) {
	t.Parallel()
	master := []byte("0123456789abcdef0123456789abcdef")
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	const path = "/fission-function/tenant-a/hello"

	serve := func(h http.Handler, r *http.Request) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		return rec
	}

	t.Run("verifying: unsigned is refused, signed passes", func(t *testing.T) {
		t.Parallel()
		h := internalListenerHandler(logr.Discard(), ok, master, nil, true)
		assert.Equal(t, http.StatusUnauthorized, serve(h, httptest.NewRequest(http.MethodGet, path, nil)).Code)

		signer := hmacauth.ServiceSigner(master, hmacauth.ServiceRouterInternal, nil, time.Now)
		srv := httptest.NewServer(h)
		t.Cleanup(srv.Close)
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL+path, nil)
		require.NoError(t, err)
		res, err := (&http.Client{Transport: signer}).Do(req)
		require.NoError(t, err)
		t.Cleanup(func() { _ = res.Body.Close() })
		assert.Equal(t, http.StatusOK, res.StatusCode)
	})

	t.Run("not verifying: unsigned passes, headers and CORS guard stay", func(t *testing.T) {
		t.Parallel()
		h := internalListenerHandler(logr.Discard(), ok, master, nil, false)
		rec := serve(h, httptest.NewRequest(http.MethodGet, path, nil))
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))

		pre := httptest.NewRequest(http.MethodOptions, path, nil)
		pre.Header.Set("Origin", "https://evil.example")
		pre.Header.Set("Access-Control-Request-Method", http.MethodPost)
		assert.Equal(t, http.StatusForbidden, serve(h, pre).Code)
	})
}
