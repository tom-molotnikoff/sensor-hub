package cmd

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNotificationsSetPreference_SendsOnlyTheGivenChannels(t *testing.T) {
	tests := []struct {
		name, flag, want string
	}{
		{"email only", "--email-enabled", `{"category":"threshold_alert","email_enabled":true}`},
		{"in-app off only", "--inapp-enabled=false", `{"category":"threshold_alert","inapp_enabled":false}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, err := io.ReadAll(r.Body)
				assert.NoError(t, err)
				got = string(body)
				_, _ = w.Write([]byte(`{}`))
			}))
			defer server.Close()

			_, _, err := executeRootCommand(t, "--server", server.URL, "notifications", "set-preference",
				"--category", "threshold_alert", tt.flag)

			require.NoError(t, err)
			assert.JSONEq(t, tt.want, got)
		})
	}
}
