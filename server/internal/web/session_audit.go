package web

import (
	"context"
	"errors"
	"strings"

	"github.com/livedock/livedock/server/internal/database"
	"github.com/livedock/livedock/server/internal/gateway"
	"github.com/livedock/livedock/server/internal/model"
)

// sessionAuthorized is the safety net for media sessions that survived a
// revocation because the Flow Control API was unavailable. It deliberately
// checks the current authorization, not the age of the original revocation, so
// a session created after a permission was restored is never closed.
func (s *Server) sessionAuthorized(ctx context.Context, protocol string, session gateway.Session) (bool, error) {
	if allowed, err := s.store.MediaProtocolAllowed(ctx, protocol); err != nil || !allowed {
		return false, err
	}
	user := strings.TrimSpace(session.User)
	switch {
	case user == "":
		return true, nil
	case strings.HasPrefix(user, playbackUserPrefix):
		return s.playbackSessionAuthorized(ctx, user, session.Path)
	case strings.HasPrefix(user, devicePlaybackPrefix):
		return s.deviceSessionAuthorized(ctx, user, session.Path)
	default:
		return s.loginSessionAuthorized(ctx, user, session.Path)
	}
}

func (s *Server) playbackSessionAuthorized(ctx context.Context, username, path string) (bool, error) {
	active, err := s.store.MediaGrantActive(ctx, username)
	if err != nil || !active {
		return false, err
	}
	s.playback.mu.Lock()
	grant := s.playback.grants[username]
	var sessionHash, userID, cameraID, cameraPath string
	if grant != nil {
		sessionHash = grant.SessionHash
		userID = grant.UserID
		cameraID = grant.CameraID
		cameraPath = grant.CameraPath
	} else {
		for _, session := range s.playback.whep {
			if session.GrantID != username || !session.ExpiresAt.After(s.now()) {
				continue
			}
			sessionHash = session.SessionHash
			cameraPath = session.CameraPath
			break
		}
	}
	s.playback.mu.Unlock()
	if sessionHash == "" || cameraPath != path {
		return false, nil
	}
	session, err := s.store.GetSession(ctx, sessionHash)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return false, nil
		}
		return false, err
	}
	if !session.ExpiresAt.After(s.now()) {
		return false, nil
	}
	user, err := s.store.GetUserByID(ctx, session.UserID)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return false, nil
		}
		return false, err
	}
	if user.Disabled || (userID != "" && user.ID != userID) {
		return false, nil
	}
	camera, _, err := s.store.GetCameraByStreamPath(ctx, path)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return false, nil
		}
		return false, err
	}
	if !camera.Enabled || (cameraID != "" && camera.ID != cameraID) {
		return false, nil
	}
	return s.userCanReadCamera(ctx, user, camera.ID)
}

func (s *Server) deviceSessionAuthorized(ctx context.Context, username, path string) (bool, error) {
	device, err := s.store.GetDeviceByPlaybackUser(ctx, username)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return false, nil
		}
		return false, err
	}
	if device.RevokedAt != nil || !device.PlaybackExpiresAt.After(s.now()) {
		return false, nil
	}
	user, err := s.store.GetUserByID(ctx, device.UserID)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return false, nil
		}
		return false, err
	}
	if user.Disabled {
		return false, nil
	}
	camera, _, err := s.store.GetCameraByStreamPath(ctx, path)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return false, nil
		}
		return false, err
	}
	if !camera.Enabled {
		return false, nil
	}
	return s.userCanReadCamera(ctx, user, camera.ID)
}

func (s *Server) loginSessionAuthorized(ctx context.Context, username, path string) (bool, error) {
	user, err := s.store.GetUserByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return false, nil
		}
		return false, err
	}
	if user.Disabled {
		return false, nil
	}
	camera, _, err := s.store.GetCameraByStreamPath(ctx, path)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return false, nil
		}
		return false, err
	}
	if !camera.Enabled {
		return false, nil
	}
	return s.userCanReadCamera(ctx, user, camera.ID)
}

func (s *Server) userCanReadCamera(ctx context.Context, user model.User, cameraID string) (bool, error) {
	if user.Role == "admin" {
		return true, nil
	}
	allowed, err := s.store.UserCanRead(ctx, user.ID, cameraID)
	if err != nil {
		return false, err
	}
	return allowed, nil
}
