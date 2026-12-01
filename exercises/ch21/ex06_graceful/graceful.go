// Упражнение 21.6 — Graceful shutdown HTTP-сервера
//
// Оформи приём «плавной остановки» из раздела «Проект 6» главы 21 в две
// переиспользуемые функции.
//
// Этап 1. NewServer(addr, h) возвращает *http.Server с заданными Addr и
// Handler и ВСЕМИ четырьмя таймаутами: ReadHeaderTimeout, ReadTimeout,
// WriteTimeout, IdleTimeout. Каждый — больше нуля и не больше 5 минут;
// ReadHeaderTimeout не больше ReadTimeout.
//
// Этап 2. Run(ctx, srv, ln, shutdownTimeout):
//   - запускает srv.Serve(ln) в отдельной горутине;
//   - НЕ возвращается, пока ctx не отменён;
//   - после отмены вызывает srv.Shutdown с таймаутом shutdownTimeout:
//     активные запросы дорабатывают и получают ответы, новые подключения
//     отвергаются; Run возвращает nil только после завершения активных
//     запросов;
//   - http.ErrServerClosed от Serve — признак штатной остановки, не ошибка.
//
// Этап 3. Ошибки:
//   - если Serve завершился сам (например, листенер закрыт) раньше отмены
//     ctx — вернуть его ошибку сразу;
//   - если Shutdown не уложился в shutdownTimeout — принудительно закрыть
//     соединения (srv.Close) и вернуть ошибку, оборачивающую
//     context.DeadlineExceeded (errors.Is должен её находить);
//   - к моменту возврата Run горутина с Serve должна завершиться.
//
// Подсказка: результат Serve передавай через канал с буфером 1 — так
// горутина не зависнет, даже если результат никто не прочитает.
// Подсказка: контекст для Shutdown нельзя делать из уже отменённого ctx —
// используй context.Background() или context.WithoutCancel(ctx).
package graceful

import (
	"context"
	"net"
	"net/http"
	"time"
)

// NewServer создаёт *http.Server с явными таймаутами.
func NewServer(addr string, h http.Handler) *http.Server {
	// TODO: реализуй
	return nil
}

// Run обслуживает ln, пока не отменён ctx, затем выполняет graceful shutdown.
func Run(ctx context.Context, srv *http.Server, ln net.Listener, shutdownTimeout time.Duration) error {
	// TODO: реализуй
	return nil
}
