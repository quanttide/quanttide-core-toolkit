// Package server 提供 provider 的路由注册、健康检查与优雅启停骨架。
//
// 各服务不再各写 buildRouter + http.ListenAndServe；main 里只剩
// 读配置 → 建依赖 → app.Mount(...) → app.Run(...)。
package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// Registrar 是「往 mux 上挂路由」的统一形状，沿用各 provider 现有的
// handler.Register(mux) 习惯。
type Registrar interface {
	Register(*http.ServeMux)
}

// Option 配置 App。
type Option func(*App)

// WithServerTimeouts 设置 http.Server 的读头、读、写与空闲超时。
func WithServerTimeouts(readHeader, read, write, idle time.Duration) Option {
	return func(a *App) {
		if readHeader > 0 {
			a.readHeaderTimeout = readHeader
		}
		if read > 0 {
			a.readTimeout = read
		}
		if write > 0 {
			a.writeTimeout = write
		}
		if idle > 0 {
			a.idleTimeout = idle
		}
	}
}

// WithShutdownTimeout 设置优雅停机的最长等待。
func WithShutdownTimeout(d time.Duration) Option {
	return func(a *App) {
		if d > 0 {
			a.shutdownTimeout = d
		}
	}
}

// App 是 HTTP 应用的装配体。
type App struct {
	Mux *http.ServeMux

	readHeaderTimeout time.Duration
	readTimeout       time.Duration
	writeTimeout      time.Duration
	idleTimeout       time.Duration
	shutdownTimeout   time.Duration

	middlewares []func(http.Handler) http.Handler
}

// New 创建 App；默认超时取保守值。
func New(opts ...Option) *App {
	a := &App{
		Mux:               http.NewServeMux(),
		readHeaderTimeout: 10 * time.Second,
		readTimeout:       30 * time.Second,
		writeTimeout:      30 * time.Second,
		idleTimeout:       60 * time.Second,
		shutdownTimeout:   10 * time.Second,
	}
	for _, opt := range opts {
		opt(a)
	}
	return a
}

// Handle 挂一条路由，pattern 用 net/http 1.22 模式（如 "GET /apps/{app}"）。
func (a *App) Handle(pattern string, h http.HandlerFunc) {
	a.Mux.HandleFunc(pattern, h)
}

// Mount 依次挂上若干 Registrar。
func (a *App) Mount(regs ...Registrar) {
	for _, reg := range regs {
		if reg != nil {
			reg.Register(a.Mux)
		}
	}
}

// Use 追加中间件；按声明顺序自外向内包裹，Run 时生效。
func (a *App) Use(mw ...func(http.Handler) http.Handler) {
	for _, m := range mw {
		if m != nil {
			a.middlewares = append(a.middlewares, m)
		}
	}
}

// Handler 返回套上全部中间件后的最终处理器。
func (a *App) Handler() http.Handler {
	h := http.Handler(a.Mux)
	for i := len(a.middlewares) - 1; i >= 0; i-- {
		h = a.middlewares[i](h)
	}
	return h
}

// Healthz 挂 GET /healthz。detail 为 nil 时回纯文本 "ok\n"；
// 非 nil 时回 JSON，内容由 detail 决定（如带上存储驱动）。
func (a *App) Healthz(detail func() map[string]any) {
	a.Handle("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		if detail == nil {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("ok\n"))
			return
		}
		body := detail()
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(body)
	})
}

// Run 在 addr 上起服务，直到 ctx 取消后优雅停机。
func (a *App) Run(ctx context.Context, addr string) error {
	srv := &http.Server{
		Addr:              addr,
		Handler:           a.Handler(),
		ReadHeaderTimeout: a.readHeaderTimeout,
		ReadTimeout:       a.readTimeout,
		WriteTimeout:      a.writeTimeout,
		IdleTimeout:       a.idleTimeout,
	}

	errCh := make(chan error, 1)
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		shutCtx, cancel := context.WithTimeout(context.Background(), a.shutdownTimeout)
		defer cancel()
		if err := srv.Shutdown(shutCtx); err != nil {
			return fmt.Errorf("server: shutdown: %w", err)
		}
		return nil
	}
}
