package service

import (
	"context"
	"database/sql"
	"log/slog"
	"testing"

	database "example/sensorHub/db"
	"example/sensorHub/notifications"

	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

type recordingNotifier struct{ userIDs []int }

func (r *recordingNotifier) BroadcastToUser(userID int, _ interface{}) {
	r.userIDs = append(r.userIDs, userID)
}

func newDeliveryService(t *testing.T) (*NotificationService, *recordingNotifier, *sql.DB) {
	t.Helper()
	db, err := sql.Open("sqlite", "file::memory:?_pragma=foreign_keys(1)")
	require.NoError(t, err)
	// Each connection to an in-memory SQLite database gets its own empty database.
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	logger := slog.New(slog.DiscardHandler)
	require.NoError(t, database.RunMigrations(db, logger))

	ws := &recordingNotifier{}
	repo := database.NewNotificationRepository(&database.Handles{Reader: db, Writer: db}, logger)
	return NewNotificationService(repo, ws, logger), ws, db
}

func insertAdmin(t *testing.T, db *sql.DB, username string) int {
	t.Helper()
	res, err := db.Exec("INSERT INTO users (username, email, password_hash) VALUES (?, ?, 'hash')", username, username+"@example.com")
	require.NoError(t, err)
	id, err := res.LastInsertId()
	require.NoError(t, err)
	_, err = db.Exec("INSERT INTO user_roles (user_id, role_id) SELECT ?, id FROM roles WHERE name = 'admin'", id)
	require.NoError(t, err)
	return int(id)
}

func requireUnread(t *testing.T, svc *NotificationService, userID, want int) {
	t.Helper()
	got, err := svc.GetUnreadCount(context.Background(), userID)
	require.NoError(t, err)
	require.Equal(t, want, got)
}

func TestCreateNotification_SkipsUsersWithInAppOff(t *testing.T) {
	for _, category := range []notifications.NotificationCategory{
		notifications.CategoryThresholdAlert,
		notifications.CategoryUserManagement,
		notifications.CategoryConfigChange,
		notifications.CategoryAutomationFailure,
		notifications.CategorySecretFailure,
	} {
		t.Run(string(category), func(t *testing.T) {
			ctx := context.Background()
			svc, ws, db := newDeliveryService(t)
			on, off := insertAdmin(t, db, "on"), insertAdmin(t, db, "off")
			notif := notifications.Notification{Category: category, Severity: notifications.SeverityInfo, Title: "t", Message: "m"}

			_, err := svc.CreateNotification(ctx, notif, "view_notifications")
			require.NoError(t, err)
			require.ElementsMatch(t, []int{on, off}, ws.userIDs)

			require.NoError(t, svc.SetChannelPreference(ctx, off, notifications.ChannelPreference{Category: category, InAppEnabled: false}))
			ws.userIDs = nil
			_, err = svc.CreateNotification(ctx, notif, "view_notifications")
			require.NoError(t, err)

			require.Equal(t, []int{on}, ws.userIDs)
			requireUnread(t, svc, on, 2)
			requireUnread(t, svc, off, 1)
		})
	}
}

func TestCreateNotification_UsesCategoryDefaultWithoutSavedPreference(t *testing.T) {
	ctx := context.Background()
	svc, ws, db := newDeliveryService(t)
	optedIn, unsaved := insertAdmin(t, db, "opted-in"), insertAdmin(t, db, "unsaved")
	_, err := db.Exec("UPDATE notification_channel_defaults SET inapp_enabled = 0 WHERE category = 'config_change'")
	require.NoError(t, err)
	require.NoError(t, svc.SetChannelPreference(ctx, optedIn, notifications.ChannelPreference{Category: notifications.CategoryConfigChange, InAppEnabled: true}))

	_, err = svc.CreateNotification(ctx, notifications.Notification{
		Category: notifications.CategoryConfigChange, Severity: notifications.SeverityInfo, Title: "t", Message: "m",
	}, "view_notifications_config")
	require.NoError(t, err)

	require.Equal(t, []int{optedIn}, ws.userIDs)
	requireUnread(t, svc, unsaved, 0)
}
