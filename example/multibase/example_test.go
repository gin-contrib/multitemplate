package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEmbeddedLayouts(t *testing.T) {
	router := newRouter()
	tests := []struct {
		route, title, content string
	}{
		{"/admin", "Admin Title: Welcome!", "Hi, this is admin.html"},
		{"/article", "Article Title: Html5 Article Engine", "Hi, this is article template"},
	}
	for _, tt := range tests {
		t.Run(tt.route, func(t *testing.T) {
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequestWithContext(t.Context(), http.MethodGet, tt.route, nil))
			require.Equal(t, http.StatusOK, response.Code)
			require.Contains(t, response.Body.String(), tt.title)
			require.Contains(t, response.Body.String(), tt.content)
		})
	}
}
