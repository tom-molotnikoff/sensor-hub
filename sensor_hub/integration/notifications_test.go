//go:build integration

package integration

import (
	"encoding/json"
	"net/http"
	"testing"

	gen "example/sensorHub/gen"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNotifications_ListEmpty(t *testing.T) {
	resp, status := client.GetNotifications(10, 0)
	require.Equal(t, http.StatusOK, status)
	assert.NotNil(t, resp)
}

func TestNotifications_UnreadCount(t *testing.T) {
	resp, status := client.GetUnreadCount()
	require.Equal(t, http.StatusOK, status)

	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(resp, &body))
	// Count should be a number (possibly 0)
	_, ok := body["count"]
	assert.True(t, ok, "response should contain 'count' field")
}

func TestNotifications_BulkMarkAsRead(t *testing.T) {
	status := client.BulkMarkAsRead()
	assert.Equal(t, http.StatusOK, status)
}

func TestNotifications_BulkDismiss(t *testing.T) {
	status := client.BulkDismiss()
	assert.Equal(t, http.StatusOK, status)
}

func TestNotifications_SetPreferenceKeepsAnOmittedChannel(t *testing.T) {
	const category = gen.ChannelPreferenceCategoryConfigChange
	set := func(email, inApp *bool) {
		t.Helper()
		require.Equal(t, http.StatusOK, client.SetChannelPreference(gen.ChannelPreference{
			Category: category, EmailEnabled: email, InappEnabled: inApp,
		}))
	}
	requireSaved := func(email, inApp bool) {
		t.Helper()
		resp, status := client.GetChannelPreferences()
		require.Equal(t, http.StatusOK, status)
		var prefs []gen.ChannelPreference
		require.NoError(t, json.Unmarshal(resp, &prefs))
		for _, pref := range prefs {
			if pref.Category == category {
				require.Equal(t, email, *pref.EmailEnabled, "email")
				require.Equal(t, inApp, *pref.InappEnabled, "in-app")
				return
			}
		}
		t.Fatalf("no %s preference returned", category)
	}
	requireSaved(false, true)
	t.Cleanup(func() { set(ptrBool(false), ptrBool(true)) })

	set(ptrBool(true), nil)
	requireSaved(true, true)

	set(nil, ptrBool(false))
	requireSaved(true, false)

	set(ptrBool(false), nil)
	requireSaved(false, false)
}
