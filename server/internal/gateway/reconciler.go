package gateway

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/livedock/livedock/server/internal/database"
	"github.com/livedock/livedock/server/internal/model"
	"github.com/livedock/livedock/server/internal/security"
)

type API interface {
	Ping(ctx context.Context) error
	ListPaths(ctx context.Context) ([]Path, error)
	ListPathStates(ctx context.Context) ([]PathState, error)
	AddPath(ctx context.Context, name string, config PathConfig) error
	PatchPath(ctx context.Context, name string, config PathConfig) error
	DeletePath(ctx context.Context, name string) error
	ListSessions(ctx context.Context, protocol string) ([]Session, error)
	KickSession(ctx context.Context, protocol, id string) error
}

type desiredPath struct {
	Config PathConfig
	Hash   string
}

// SessionValidator decides whether a MediaMTX media session is still backed by
// a current authorization. It must return an error rather than false when the
// authorization store is temporarily unavailable.
type SessionValidator func(ctx context.Context, protocol string, session Session) (bool, error)

type Status struct {
	LastAttempt  time.Time
	LastSuccess  time.Time
	LastError    string
	LastDuration time.Duration
	Desired      int
	Active       int
}

type Reconciler struct {
	store            *database.Store
	client           API
	cipher           *security.Cipher
	origins          *security.OriginValidator
	logger           *slog.Logger
	trigger          chan struct{}
	sessionValidator SessionValidator

	mu      sync.RWMutex
	status  Status
	control ControlStatus
}

func NewReconciler(store *database.Store, client API, cipher *security.Cipher, logger *slog.Logger, origins *security.OriginValidator) *Reconciler {
	return &Reconciler{
		store:   store,
		client:  client,
		cipher:  cipher,
		origins: origins,
		logger:  logger,
		trigger: make(chan struct{}, 1),
	}
}

// SetSessionValidator installs the authorization check used by the periodic
// media-session audit. It must be set before Run starts.
func (r *Reconciler) SetSessionValidator(validator SessionValidator) {
	r.mu.Lock()
	r.sessionValidator = validator
	r.mu.Unlock()
}

func (r *Reconciler) Run(ctx context.Context) {
	mediaDone := make(chan struct{})
	go func() {
		defer close(mediaDone)
		r.runMedia(ctx)
	}()
	defer func() { <-mediaDone }()
	r.reconcileWithTimeout(ctx)
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.reconcileWithTimeout(ctx)
		case <-r.trigger:
			r.reconcileWithTimeout(ctx)
		}
	}
}

func (r *Reconciler) Trigger() {
	select {
	case r.trigger <- struct{}{}:
	default:
	}
}

func (r *Reconciler) Status() Status {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.status
}

func (r *Reconciler) Reconcile(ctx context.Context) error {
	started := time.Now()
	r.mu.Lock()
	r.status.LastAttempt = started
	r.mu.Unlock()

	err := r.reconcile(ctx)
	duration := time.Since(started)
	r.mu.Lock()
	r.status.LastDuration = duration
	if err != nil {
		r.status.LastError = err.Error()
	} else {
		r.status.LastError = ""
		r.status.LastSuccess = time.Now()
	}
	r.mu.Unlock()
	return err
}

func (r *Reconciler) reconcileWithTimeout(ctx context.Context) {
	control := r.ControlStatus()
	if !control.CheckedAt.IsZero() && !control.Available {
		return
	}
	previous := r.Status().LastError
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	if err := r.Reconcile(ctx); err != nil && previous == "" && ctx.Err() == nil {
		r.logger.Warn("gateway path reconciliation failed")
	}
}

func (r *Reconciler) reconcile(ctx context.Context) error {
	desired, originErr := r.desiredPaths(ctx)
	if desired == nil {
		return originErr
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	actual, err := r.client.ListPaths(ctx)
	if err != nil {
		return err
	}
	actualByName := make(map[string]Path, len(actual))
	for _, p := range actual {
		actualByName[p.Name] = p
	}
	applied, err := r.store.ListGatewayPathHashes(ctx)
	if err != nil {
		return err
	}
	added, patched, deleted := 0, 0, 0
	for name, desiredPath := range desired {
		_, exists := actualByName[name]
		if !exists {
			if err := r.client.AddPath(ctx, name, desiredPath.Config); err != nil {
				return err
			}
			if err := r.store.SetGatewayPathHash(ctx, name, desiredPath.Hash); err != nil {
				return err
			}
			added++
			continue
		}
		// MediaMTX redacts source credentials in the Control API response.
		// Compare against the hash recorded after the last successful apply.
		if applied[name] != desiredPath.Hash {
			if err := r.client.PatchPath(ctx, name, desiredPath.Config); err != nil {
				return err
			}
			if err := r.store.SetGatewayPathHash(ctx, name, desiredPath.Hash); err != nil {
				return err
			}
			patched++
		}
	}
	for _, current := range actual {
		if !strings.HasPrefix(current.Name, "livedock-") {
			continue
		}
		if _, ok := desired[current.Name]; ok {
			continue
		}
		if err := r.client.DeletePath(ctx, current.Name); err != nil {
			return err
		}
		_ = r.store.DeleteGatewayPath(ctx, current.Name)
		deleted++
	}
	for path := range applied {
		if _, ok := desired[path]; !ok {
			_ = r.store.DeleteGatewayPath(ctx, path)
		}
	}
	r.mu.Lock()
	r.status.Desired = len(desired)
	r.status.Active = len(actual)
	r.mu.Unlock()
	if added+patched+deleted > 0 {
		r.logger.Info("gateway reconciled", "added", added, "patched", patched, "deleted", deleted)
	}
	return originErr
}

func (r *Reconciler) desiredPaths(ctx context.Context) (map[string]desiredPath, error) {
	cameras, err := r.store.ListCamerasWithStreams(ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[string]desiredPath)
	var originErrors []error
	for _, item := range cameras {
		if !item.Camera.Enabled {
			continue
		}
		mainURL := ""
		if item.Main != nil && item.Main.Enabled {
			mainURL, err = r.decryptStream(item.Camera, item.Main)
			if err != nil {
				return nil, fmt.Errorf("decrypt main stream for camera %s: %w", item.Camera.ID, err)
			}
		}
		subURL := ""
		if item.Sub != nil && item.Sub.Enabled {
			subURL, err = r.decryptStream(item.Camera, item.Sub)
			if err != nil {
				return nil, fmt.Errorf("decrypt sub stream for camera %s: %w", item.Camera.ID, err)
			}
		}
		mainPath, subPath := model.StreamPaths(item.Camera.Path, mainURL != "", subURL != "")
		if mainPath != "" {
			if err := r.addDesiredPath(ctx, out, mainPath, mainURL); err != nil {
				originErrors = append(originErrors, err)
			}
		}
		if subPath != "" {
			if err := r.addDesiredPath(ctx, out, subPath, subURL); err != nil {
				originErrors = append(originErrors, err)
			}
		}
		if mainPath == "" && subPath == "" {
			r.logger.Warn("enabled camera has no enabled stream", "camera_id", item.Camera.ID)
		}
	}
	return out, errors.Join(originErrors...)
}

func (r *Reconciler) addDesiredPath(ctx context.Context, out map[string]desiredPath, path, sourceURL string) error {
	parsed, err := url.Parse(sourceURL)
	if err != nil || parsed.Scheme != "rtsp" || parsed.Host == "" {
		return fmt.Errorf("path %s has an invalid source", path)
	}
	pinned, err := r.origins.Pin(ctx, parsed)
	if err != nil {
		return fmt.Errorf("path %s origin unavailable: %w", path, err)
	}
	sourceURL = pinned.String()
	out[path] = desiredPath{
		Config: PathConfig{
			Source:                     sourceURL,
			SourceOnDemand:             true,
			SourceOnDemandStartTimeout: "10s",
			SourceOnDemandCloseAfter:   "30s",
			MaxReaders:                 0,
			RTSPTransport:              "tcp",
			RTSPAnyPort:                false,
			Record:                     false,
			AlwaysAvailable:            false,
		},
		Hash: security.HashToken("source:" + sourceURL),
	}
	return nil
}

func (r *Reconciler) decryptStream(camera model.Camera, stream *model.EncryptedStream) (string, error) {
	prefix := ""
	if stream.Role == model.StreamSub {
		prefix = "sub_"
	}
	urlBytes, err := r.cipher.OpenSource(stream.URL, camera.ID, prefix+"url")
	if err != nil {
		return "", err
	}
	username, err := r.openOptional(stream.Username, camera.ID, prefix+"username")
	if err != nil {
		return "", err
	}
	password, err := r.openOptional(stream.Password, camera.ID, prefix+"password")
	if err != nil {
		return "", err
	}
	parsed, err := url.Parse(string(urlBytes))
	if err != nil {
		return "", err
	}
	return security.BuildSourceURL(parsed, username, password), nil
}

func (r *Reconciler) openOptional(value []byte, cameraID, field string) (string, error) {
	if len(value) == 0 {
		return "", nil
	}
	plain, err := r.cipher.OpenSource(value, cameraID, field)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}
