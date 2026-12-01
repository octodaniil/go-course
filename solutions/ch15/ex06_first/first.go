// Упражнение 15.6 — Первый успешный ответ (решение)
package first

import (
	"context"
	"errors"
	"fmt"
)

// ErrLost — причина отмены источников, проигравших гонку.
var ErrLost = errors.New("first: другой источник ответил раньше")

// ErrNoSources возвращается, если не передано ни одного источника.
var ErrNoSources = errors.New("first: нет источников")

// First опрашивает источники параллельно и возвращает первый успешный ответ.
func First(parent context.Context, sources ...func(context.Context) (string, error)) (string, error) {
	if len(sources) == 0 {
		return "", ErrNoSources
	}

	// Дочерний контекст с причиной. defer гарантирует отмену при ЛЮБОМ выходе:
	// и после победы, и после общей неудачи, и при отмене родителя (в последнем
	// случае причина у детей будет причиной родителя — первая отмена «выигрывает»).
	ctx, cancel := context.WithCancelCause(parent)
	defer cancel(ErrLost)

	type result struct {
		idx int
		v   string
		err error
	}
	// Буфер на всех: проигравшие смогут отправить результат и завершиться,
	// даже когда его уже никто не читает.
	results := make(chan result, len(sources))
	for i, src := range sources {
		go func() {
			v, err := src(ctx)
			results <- result{i, v, err}
		}()
	}

	errs := make([]error, len(sources))
	for range sources {
		select {
		case r := <-results:
			if r.err == nil {
				return r.v, nil // defer отменит остальных с причиной ErrLost
			}
			errs[r.idx] = r.err // раскладываем по индексу источника
		case <-parent.Done():
			// Смотрим именно на parent: ctx отменяется и нашим собственным
			// cancel, а нас интересует только внешняя отмена.
			return "", fmt.Errorf("first: %w", parent.Err())
		}
	}
	return "", errors.Join(errs...)
}
