// Итоговый проект 21.6 — Graceful shutdown HTTP-сервера (решение)
package graceful

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"
)

// NewServer создаёт *http.Server с явными таймаутами.
//
// Нулевой таймаут в http.Server означает «без ограничения», поэтому сервер
// без них беззащитен перед медленными клиентами (Slowloris).
func NewServer(addr string, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,   // главная защита от Slowloris
		ReadTimeout:       15 * time.Second,  // весь запрос, включая тело
		WriteTimeout:      30 * time.Second,  // запись ответа
		IdleTimeout:       120 * time.Second, // простой keep-alive соединения
	}
}

// Run обслуживает ln, пока не отменён ctx, затем выполняет graceful shutdown.
func Run(ctx context.Context, srv *http.Server, ln net.Listener, shutdownTimeout time.Duration) error {
	// Буфер 1: горутина с Serve всегда сможет отправить результат и
	// завершиться, даже если мы выйдем по другой ветке.
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(ln) }()

	select {
	case err := <-serveErr:
		// Serve завершился сам. ErrServerClosed здесь означает, что кто-то
		// снаружи уже вызвал Shutdown/Close, — это штатная остановка.
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
	}

	// ctx уже отменён — брать его родителем для Shutdown нельзя: Shutdown
	// вернулся бы мгновенно. WithoutCancel (Go 1.21) сохраняет значения
	// контекста, но не его отмену.
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		// Не уложились: рвём оставшиеся соединения, чтобы не висеть вечно.
		closeErr := srv.Close()
		<-serveErr // Serve уже вернул ErrServerClosed — дожидаемся горутины
		return errors.Join(fmt.Errorf("graceful shutdown: %w", err), closeErr)
	}

	// Serve вернул ErrServerClosed сразу после начала Shutdown; читаем
	// результат, чтобы гарантировать: горутина завершилась, утечки нет.
	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
