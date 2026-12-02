package web

import (
	"context"
	"testing"
	"time"

	"github.com/livedock/livedock/server/internal/gateway"
	"github.com/livedock/livedock/server/internal/model"
	"github.com/livedock/livedock/server/internal/security"
)

func TestSessionAuthorizerUsesCurrentLoginAndPlaybackState(t *testing.T) {
	env := newTestEnv(t)
	camera := env.createCamera(t, "Synthetic", "rtsp://192.168.1.10:554/live", "origin", "origin-password")
	cameraID := camera["id"].(string)
	cameraPath := camera["path"].(string)
	ctx := context.Background()

	admin, err := env.store.GetUserByUsername(ctx, "admin")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	sessionHash := security.HashToken("fixture-session")
	if err := env.store.CreateSession(ctx, model.Session{
		TokenHash: sessionHash, UserID: admin.ID, CSRFToken: "fixture-csrf",
		CreatedAt: now, ExpiresAt: now.Add(time.Hour), LastSeenAt: now,
		RemoteIP: "127.0.0.1", UserAgent: "fixture",
	}); err != nil {
		t.Fatal(err)
	}
	if ok, err := env.store.RegisterMediaGrant(ctx, "pb_fixture", sessionHash, admin.ID, cameraID, cameraPath); err != nil || !ok {
		t.Fatalf("register fixture grant: %v %v", ok, err)
	}
	env.web.playback.mu.Lock()
	env.web.playback.grants["pb_fixture"] = &playbackGrant{
		ID: "pb_fixture", UserID: admin.ID, SessionHash: sessionHash,
		CameraID: cameraID, CameraPath: cameraPath, ExpiresAt: now.Add(time.Minute),
	}
	env.web.playback.mu.Unlock()

	allowed, err := env.web.sessionAuthorized(ctx, "hlssessions", gateway.Session{
		User: "pb_fixture", Path: cameraPath,
	})
	if err != nil || !allowed {
		t.Fatalf("authorized playback session rejected: allowed=%v error=%v", allowed, err)
	}
	if err := env.store.DeleteSession(ctx, sessionHash); err != nil {
		t.Fatal(err)
	}
	allowed, err = env.web.sessionAuthorized(ctx, "hlssessions", gateway.Session{
		User: "pb_fixture", Path: cameraPath,
	})
	if err != nil || allowed {
		t.Fatalf("playback session without web session accepted: allowed=%v error=%v", allowed, err)
	}

	allowed, err = env.web.sessionAuthorized(ctx, "rtspsessions", gateway.Session{
		User: "admin", Path: cameraPath,
	})
	if err != nil || !allowed {
		t.Fatalf("authorized login session rejected: allowed=%v error=%v", allowed, err)
	}
	allowed, err = env.web.sessionAuthorized(ctx, "rtspsessions", gateway.Session{
		User: "missing", Path: cameraPath,
	})
	if err != nil || allowed {
		t.Fatalf("unknown login session accepted: allowed=%v error=%v", allowed, err)
	}
}

func TestSessionAuthorizerFollowsDeviceRevocation(t *testing.T) {
	env := newTestEnv(t)
	camera := env.createCamera(t, "Synthetic", "rtsp://192.168.1.10:554/live", "origin", "origin-password")
	cameraPath := camera["path"].(string)
	ctx := context.Background()

	admin, err := env.store.GetUserByUsername(ctx, "admin")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	device := model.Device{
		ID: "fixture-device", UserID: admin.ID, Name: "Fixture",
		AppVersion: "test", APITokenHash: "api-hash", APIExpiresAt: now.Add(time.Hour),
		RefreshTokenHash: "refresh-hash", RefreshExpiresAt: now.Add(time.Hour),
		PlaybackUser: "dev#fixture-device", PlaybackPasswordHash: "playback-hash",
		PlaybackExpiresAt: now.Add(time.Hour), CreatedAt: now, LastSeenAt: now,
	}
	if err := env.store.CreateDevice(ctx, device); err != nil {
		t.Fatal(err)
	}
	allowed, err := env.web.sessionAuthorized(ctx, "rtspsessions", gateway.Session{
		User: "dev#fixture-device", Path: cameraPath,
	})
	if err != nil || !allowed {
		t.Fatalf("authorized device session rejected: allowed=%v error=%v", allowed, err)
	}
	if err := env.store.RevokeDevice(ctx, device.ID); err != nil {
		t.Fatal(err)
	}
	allowed, err = env.web.sessionAuthorized(ctx, "rtspsessions", gateway.Session{
		User: "dev#fixture-device", Path: cameraPath,
	})
	if err != nil || allowed {
		t.Fatalf("revoked device session accepted: allowed=%v error=%v", allowed, err)
	}
}
