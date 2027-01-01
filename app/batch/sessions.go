// Package batch はバッチの入口を持つ（画面の controllers にあたる）。処理の中身は services に書く。
package batch

import (
	"context"
	"log"

	sessionservice "go-sample-app-v1/services/session"
)

// CleanupSessions は期限の切れたセッションを削除して、件数をログに残す。
func CleanupSessions(ctx context.Context, sessions *sessionservice.Service) error {
	deleted, err := sessions.DeleteExpired(ctx)
	if err != nil {
		return err
	}
	log.Printf("cleanup-sessions: deleted %d rows", deleted)
	return nil
}
