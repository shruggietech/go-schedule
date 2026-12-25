// Command goschedd is the scheduler daemon. It hosts the engine, persistence,
// and executor and serves local IPC plus explicitly configured remote APIs.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/shruggietech/go-schedule/v2/internal/api/client"
	"github.com/shruggietech/go-schedule/v2/internal/api/server"
	"github.com/shruggietech/go-schedule/v2/internal/buildinfo"
	"github.com/shruggietech/go-schedule/v2/internal/clock"
	"github.com/shruggietech/go-schedule/v2/internal/config"
	"github.com/shruggietech/go-schedule/v2/internal/domain"
	"github.com/shruggietech/go-schedule/v2/internal/engine"
	"github.com/shruggietech/go-schedule/v2/internal/enrollment"
	"github.com/shruggietech/go-schedule/v2/internal/events"
	"github.com/shruggietech/go-schedule/v2/internal/executor"
	"github.com/shruggietech/go-schedule/v2/internal/incident"
	"github.com/shruggietech/go-schedule/v2/internal/ipc"
	"github.com/shruggietech/go-schedule/v2/internal/lock"
	"github.com/shruggietech/go-schedule/v2/internal/logbus"
	"github.com/shruggietech/go-schedule/v2/internal/mcphttp"
	"github.com/shruggietech/go-schedule/v2/internal/notification"
	"github.com/shruggietech/go-schedule/v2/internal/remote"
	"github.com/shruggietech/go-schedule/v2/internal/remotemcp"
	"github.com/shruggietech/go-schedule/v2/internal/service"
	"github.com/shruggietech/go-schedule/v2/internal/store"
)

func main() {
	configPath := flag.String("config", "", "path to config file (default: platform data directory/config.json when present)")
	flag.Parse()
	if flag.NArg() != 0 {
		fmt.Fprintf(os.Stderr, "goschedd: unexpected argument %q; use --config PATH or --help\n", flag.Arg(0))
		os.Exit(2)
	}

	if err := mainErr(*configPath); err != nil {
		os.Stderr.WriteString("goschedd: " + err.Error() + "\n")
		os.Exit(1)
	}
}

func mainErr(configPath string) error {
	cfg, resolvedConfigPath, err := loadDaemonConfig(configPath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(cfg.DataDir, 0o700); err != nil {
		return err
	}
	if err := os.Chmod(cfg.DataDir, 0o700); err != nil {
		return fmt.Errorf("protect data directory: %w", err)
	}
	// Single-instance guard, acquired before the service machinery so a second
	// daemon fails fast (a second scheduler would double-execute every task).
	lk, err := lock.Acquire(filepath.Join(cfg.DataDir, "goschedd.lock"))
	if err != nil {
		return err
	}
	defer func() { _ = lk.Release() }()

	// Run under the service manager when launched as a service; otherwise this
	// runs in the foreground until interrupted.
	return service.Run(func(ctx context.Context) error {
		return runDaemon(ctx, cfg, resolvedConfigPath)
	})
}

func loadDaemonConfig(configPath string) (config.Config, string, error) {
	explicit := configPath != ""
	if !explicit {
		configPath = config.DefaultPath()
	}
	resolved, err := filepath.Abs(configPath)
	if err != nil {
		return config.Config{}, "", fmt.Errorf("resolve config path: %w", err)
	}
	var cfg config.Config
	if explicit {
		cfg, err = config.LoadRequired(resolved)
	} else {
		cfg, err = config.Load(resolved)
	}
	if err != nil {
		return config.Config{}, "", err
	}
	return cfg, resolved, nil
}

func runDaemon(ctx context.Context, cfg config.Config, configPath string) error {
	runtimeInfo, err := daemonRuntimeInfo(cfg, configPath)
	if err != nil {
		return err
	}
	// Live-event broker doubles as the log publisher, so it is created first.
	broker := events.NewBroker()

	// Log pipeline: a teeing slog handler writes every record to a rotating
	// on-disk JSONL file, a bounded in-memory ring (served by GET /v1/logs), and
	// the broker (live stream). It also echoes to stdout for foreground/dev runs.
	ring := logbus.NewRing(cfg.LogRingSize)
	rw, err := logbus.NewRotatingWriter(cfg.LogPath(), int64(cfg.LogMaxSizeBytes), cfg.LogMaxFiles)
	if err != nil {
		return err
	}
	defer rw.Close()
	log := slog.New(logbus.NewHandler(cfg.SlogLevel(), ring, io.MultiWriter(os.Stdout, rw), broker))

	st, err := store.Open(cfg.DBPath())
	if err != nil {
		return err
	}
	defer st.Close()

	endpoint := ipc.Endpoint(cfg)
	ln, access, err := ipc.Listen(cfg)
	if err != nil {
		return err
	}
	defer ln.Close()
	logIPCAccess(log, access)

	// Scheduling engine wired to the broker for run/alert streaming.
	eng := engine.New(st, clock.NewReal(), executor.New(cfg.OutputCapBytes), log, cfg.WorkerPoolSize)
	dispatcher := notification.NewDispatcher(st, notification.NewSender(nil), log, 4)
	notifyErr := make(chan error, 1)
	go func() { notifyErr <- dispatcher.Run(ctx) }()
	eng.SetOnRun(broker.PublishRun)
	eng.SetOnRunStarted(broker.PublishRun)
	eng.SetOnJoinInstanceChanged(broker.PublishJoinInstance)
	eng.SetOnAlert(broker.PublishAlert)
	eng.SetOnNotificationCommitted(dispatcher.Wake)
	eng.SetOnWatcherHealth(func(watcher domain.FilesystemWatcher, health domain.WatcherHealth) {
		broker.PublishWatcher(events.VerbUpdated, watcher.ID, watcher.Name, &health)
	})
	engErr := make(chan error, 1)
	go func() { engErr <- eng.Start(ctx) }()
	// Do not accept API mutations until the engine has frozen its startup-task
	// snapshot. Tasks created or enabled after this boundary wait for the next
	// daemon lifecycle, even when a client was already waiting on the listener.
	select {
	case <-eng.Ready():
	case err := <-engErr:
		return err
	}

	api := server.NewWithRuntimeInfo(st, eng, broker, ring, cfg.LogPath(), runtimeInfo, log)
	api.SetNotificationDispatcher(dispatcher)
	api.SetRemoteMCPEnabled(cfg.Remote.Enabled && cfg.Remote.MCP.Enabled)
	mcpHTTP := mcphttp.NewWithSessions(client.New(endpoint), buildinfo.Version, log)
	api.SetMCPHTTPManager(mcpHTTP)
	localActor, err := st.LocalActor()
	if err != nil {
		return err
	}
	remoteAPI := server.NewWithRuntimeInfo(st, eng, broker, ring, cfg.LogPath(), runtimeInfo, log)
	remoteAPI.SetNotificationDispatcher(dispatcher)
	remoteAPI.SetRemoteMCPEnabled(cfg.Remote.Enabled && cfg.Remote.MCP.Enabled)
	remoteAPI.SetActorResolver(remote.ActorID)
	remoteErr := make(chan error, 1)
	if cfg.Remote.Enabled {
		enrollmentService := enrollment.New(st)
		remoteHandler := remote.NewHandler(remoteAPI.Handler(), enrollmentService, localActor.ID)
		if cfg.Remote.MCP.Enabled {
			remoteMCP, err := remotemcp.New(cfg.Remote.MCP, buildinfo.Version, enrollmentService, func(actorID string) *client.Client {
				return client.NewInProcess(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					remoteAPI.Handler().ServeHTTP(w, r.WithContext(remote.WithActorID(r.Context(), actorID)))
				}))
			}, remoteHandler.AllowMCPActor)
			if err != nil {
				return err
			}
			remoteHandler.SetMCPHandler(remoteMCP, remoteMCP.Paths())
		}
		go func() { remoteErr <- remote.Serve(ctx, cfg.Remote, remoteHandler, log) }()
	}
	handler := api.Handler()
	if directory := os.Getenv("GOSCHEDULE_QA_INCIDENT_DIR"); directory != "" {
		if err := incident.ValidateWorkspace(directory, cfg.DataDir); err != nil {
			log.Warn("Owned incident collection unavailable", "error", err)
		} else {
			tracker := &incident.Tracker{}
			diagnosticCtx, stopDiagnostics := context.WithCancel(ctx)
			diagnosticDone := make(chan error, 1)
			go func() { diagnosticDone <- incident.Serve(diagnosticCtx, directory, tracker, st.PoolStats) }()
			defer func() {
				stopDiagnostics()
				if err := <-diagnosticDone; err != nil {
					log.Warn("Owned incident collection stopped", "error", err)
				}
			}()
			handler = api.HandlerWithDiagnostics(tracker)
		}
	}
	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() {
		logDaemonReady(log, endpoint, cfg.DBPath(), cfg.LogPath())
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErr <- err
			return
		}
		serveErr <- nil
	}()

	select {
	case <-ctx.Done():
		log.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		mcpErr := mcpHTTP.Shutdown(shutdownCtx)
		err := srv.Shutdown(shutdownCtx)
		// Both workers normally return the canceled context after draining.
		if drainErr := <-engErr; drainErr != nil && !errors.Is(drainErr, ctx.Err()) {
			log.Warn("engine stopped during shutdown", "error", drainErr)
		}
		if drainErr := <-notifyErr; drainErr != nil && !errors.Is(drainErr, ctx.Err()) {
			log.Warn("notification dispatcher stopped during shutdown", "error", drainErr)
		}
		return errors.Join(mcpErr, err)
	case err := <-serveErr:
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = mcpHTTP.Shutdown(shutdownCtx)
		return err
	case err := <-engErr:
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = mcpHTTP.Shutdown(shutdownCtx)
		return err
	case err := <-notifyErr:
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = mcpHTTP.Shutdown(shutdownCtx)
		return err
	case err := <-remoteErr:
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = mcpHTTP.Shutdown(shutdownCtx)
		return err
	}
}

func daemonRuntimeInfo(cfg config.Config, configPath string) (server.RuntimeInfoResponse, error) {
	dataDir := cfg.DataDir
	databasePath := cfg.DBPath()
	logPath := cfg.LogPath()
	lockPath := filepath.Join(cfg.DataDir, "goschedd.lock")
	paths := []*string{&dataDir, &databasePath, &logPath, &lockPath}
	if configPath != "" {
		paths = append(paths, &configPath)
	}
	for _, path := range paths {
		absolute, err := filepath.Abs(*path)
		if err != nil {
			return server.RuntimeInfoResponse{}, fmt.Errorf("resolve runtime path %q: %w", *path, err)
		}
		*path = filepath.Clean(absolute)
	}
	return server.RuntimeInfoResponse{
		IPCPath:      ipc.Endpoint(cfg),
		ProcessID:    os.Getpid(),
		DataDir:      dataDir,
		DatabasePath: databasePath,
		ConfigPath:   configPath,
		LogPath:      logPath,
		LockPath:     lockPath,
	}, nil
}

func logDaemonReady(log *slog.Logger, endpoint, dbPath, logPath string) {
	log.Info("daemon startup complete", "endpoint", endpoint, "db", dbPath, "log_path", logPath)
}

func logIPCAccess(log *slog.Logger, access ipc.AccessInfo) {
	if access.Mode == ipc.AccessModeCompatibility {
		log.Warn("IPC compatibility mode enabled: an empty admin_group allows broad local access to this daemon; set admin_group in the daemon config to the OS group permitted to manage it, then restart the daemon to apply the change", "access_mode", string(access.Mode), "admin_group", access.AdminGroup)
		return
	}
	log.Info("IPC access configured", "access_mode", string(access.Mode), "admin_group", access.AdminGroup)
}
