// Упражнение 10.5 — panic и recover (эталонное решение)
package safecall

import (
	"fmt"
	"sync"
)

// PanicError — ошибка, в которую превращена паника.
type PanicError struct {
	Value any // то, что было передано в panic
}

func (e *PanicError) Error() string { return fmt.Sprintf("panic: %v", e.Value) }

// Unwrap позволяет errors.Is/As заглянуть внутрь, если паниковали ошибкой
// (например, panic(io.ErrUnexpectedEOF) или runtime.Error при выходе за
// границы среза).
func (e *PanicError) Unwrap() error {
	if err, ok := e.Value.(error); ok {
		return err
	}
	return nil
}

// SafeCall вызывает f и превращает панику в *PanicError.
//
// Ключевой момент — именованный результат err: deferred-функция выполняется
// ПОСЛЕ того, как f запаниковала, и только через именованный результат она
// может повлиять на то, что вернёт SafeCall.
func SafeCall(f func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = &PanicError{Value: r}
		}
	}()
	return f()
}

// SafeGo запускает все функции параллельно и возвращает их ошибки в том же
// порядке. Паника в одной горутине не роняет программу и не мешает другим.
//
// recover работает только в той горутине, где случилась паника, поэтому
// защита должна стоять ВНУТРИ каждой горутины — здесь это обеспечивает
// SafeCall. Паника в горутине без recover завершает весь процесс.
func SafeGo(fs ...func() error) []error {
	errs := make([]error, len(fs))
	var wg sync.WaitGroup
	for i, f := range fs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// Каждая горутина пишет в свой элемент среза — гонки нет.
			errs[i] = SafeCall(f)
		}()
	}
	wg.Wait()
	return errs
}

// MustPositive — пример функции Must-стиля: паникует при недопустимом
// аргументе. Такие функции уместны для инициализации на старте программы
// (regexp.MustCompile, template.Must), где ошибка — это баг программиста.
func MustPositive(n int) int {
	if n <= 0 {
		panic(fmt.Sprintf("MustPositive: %d is not positive", n))
	}
	return n
}
