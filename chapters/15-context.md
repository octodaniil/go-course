# Глава 15. Пакет context

В главе 14 мы останавливали горутины, закрывая канал `done`. Это работает, но в реальной программе
сигнал отмены должен проходить через десятки функций и пакетов: HTTP-обработчик → бизнес-логика →
запрос к базе → запрос к другому сервису. Каждый уровень может добавить свой таймаут, и все должны
узнать, что клиент отключился и работа больше не нужна. Стандартный способ передать такой сигнал —
пакет `context`. Он есть почти в каждой сигнатуре серверного Go-кода, и понимать его нужно
досконально.

## Что ты узнаешь

- Зачем нужен `context.Context` и какую проблему он решает.
- Корневые контексты `Background` и `TODO`.
- `WithCancel`, `WithTimeout`, `WithDeadline` — отмена вручную и по времени.
- Как отмена распространяется по дереву контекстов.
- `WithValue`: request-scoped данные, типизированные ключи и когда `WithValue` использовать **нельзя**.
- Новое в Go 1.20–1.21: `WithCancelCause`, `Cause`, `AfterFunc`, `WithoutCancel`,
  `WithDeadlineCause`/`WithTimeoutCause`.
- Соглашения: `ctx` — первый параметр, не хранить в структурах, не передавать `nil`, ключи — свои
  неэкспортируемые типы, всегда вызывать `cancel` (`go vet` lostcancel).
- Частые ошибки с контекстом и как их избежать.
- Как проверять отмену в циклах и `select`.
- Контекст в HTTP-сервере и клиенте (кратко).

---

## 15.1. Зачем нужен context

Представим HTTP-сервер. Пришёл запрос, обработчик пошёл в базу данных, параллельно — в два
внешних сервиса. Через 100 мс клиент закрыл вкладку браузера. Что должно произойти?

В идеале — всё: запрос к базе отменяется, запросы к сервисам обрываются, горутины завершаются, ресурсы
освобождаются. Без механизма отмены сервер продолжит честно выполнять бесполезную работу — а под
нагрузкой такие «зомби-запросы» могут положить систему.

`context.Context` — это объект, который передаётся вниз по цепочке вызовов и несёт:

1. **Сигнал отмены** — канал `Done()`, который закрывается, когда работу пора прекратить.
2. **Дедлайн** — момент времени, после которого работа автоматически отменяется.
3. **Причину отмены** — `Err()` (и `Cause` с Go 1.20).
4. **Значения уровня запроса** — например, идентификатор запроса для логов.

Интерфейс небольшой:

```go
type Context interface {
	// Deadline возвращает момент автоматической отмены, если он задан.
	Deadline() (deadline time.Time, ok bool)

	// Done возвращает канал, который закрывается при отмене контекста.
	// Для контекстов, которые нельзя отменить, может вернуть nil.
	Done() <-chan struct{}

	// Err возвращает nil, пока Done не закрыт; после — context.Canceled
	// или context.DeadlineExceeded.
	Err() error

	// Value возвращает значение по ключу или nil.
	Value(key any) any
}
```

Ключевое наблюдение: `Done()` — это ровно тот самый канал `done` из главы 14, а закрытие канала — это
широковещательный сигнал всем слушателям. `context` — стандартизированная, композиционная обёртка над
этой идеей.

---

## 15.2. Корневые контексты: `Background` и `TODO`

Каждое дерево контекстов растёт из корня. Корней два:

- `context.Background()` — пустой контекст: никогда не отменяется, без дедлайна и значений (его
  `Done()` возвращает `nil`-канал, и `<-ctx.Done()` на нём заблокирует навсегда). Его используют в
  `main`, в инициализации, в тестах и как корень для входящих запросов. В тестах с Go 1.24 вместо
  него лучше `t.Context()` — контекст, который отменяется перед завершением теста (глава 16).
- `context.TODO()` — технически то же самое, но с другим смыслом: «здесь должен быть настоящий
  контекст, но я пока не знаю откуда его взять». Метка для рефакторинга: статические анализаторы и
  ревьюеры видят, что контекст ещё не протянут.

```go
func main() {
	ctx := context.Background()
	if err := run(ctx); err != nil {
		log.Fatal(err)
	}
}
```

Из корня строятся производные контексты: каждая функция `With...` принимает родительский контекст и
возвращает **новый дочерний**. Контексты неизменяемы — «добавить» к контексту таймаут нельзя, можно
только создать дочерний контекст с таймаутом.

---

## 15.3. `WithCancel`: отмена вручную

```go
ctx, cancel := context.WithCancel(parent)
defer cancel()
```

`WithCancel` возвращает дочерний контекст и функцию `cancel`. Вызов `cancel()`:

- закрывает канал `ctx.Done()`;
- устанавливает `ctx.Err()` в `context.Canceled`;
- отменяет **все контексты, производные от `ctx`**;
- отсоединяет `ctx` от родителя (освобождает ресурсы).

`cancel` идемпотентна: повторные вызовы ничего не делают, вызывать её из нескольких горутин безопасно.

```go
package main

import (
	"context"
	"fmt"
	"time"
)

func worker(ctx context.Context, id int) {
	for i := 0; ; i++ {
		select {
		case <-ctx.Done():
			fmt.Printf("воркер %d: стоп (%v)\n", id, ctx.Err())
			return
		case <-time.After(30 * time.Millisecond):
			fmt.Printf("воркер %d: шаг %d\n", id, i)
		}
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	go worker(ctx, 1)
	go worker(ctx, 2)

	time.Sleep(70 * time.Millisecond)
	cancel() // оба воркера получат сигнал
	time.Sleep(10 * time.Millisecond)
}
```

Возможный вывод (порядок строк двух воркеров может меняться):

```
воркер 2: шаг 0
воркер 1: шаг 0
воркер 1: шаг 1
воркер 2: шаг 1
воркер 2: стоп (context canceled)
воркер 1: стоп (context canceled)
```

### ✅ Идиома: `defer cancel()` всегда

Даже если операция завершилась успешно и отменять вроде бы нечего, `cancel` нужно вызвать: пока
дочерний контекст не отменён, родитель хранит на него ссылку (а `WithTimeout` держит ещё и таймер).
Забытый `cancel` — утечка. `go vet` проверяет это (анализатор `lostcancel`). Если `cancel`
отброшен через `_`:

```
the cancel function returned by context.WithTimeout should be called, not discarded, to avoid a context leak
```

А если на каком-то пути выхода из функции `cancel` не вызывается:

```
the cancel function is not used on all paths (possible context leak)
this return statement may be reached without using the cancel var defined on line 11
```

Поэтому шаблон всегда один: `ctx, cancel := context.WithX(...)` и сразу `defer cancel()`.

---

## 15.4. `WithTimeout` и `WithDeadline`

Отмена по времени — самый частый случай:

```go
// Отменить через 2 секунды после создания
ctx, cancel := context.WithTimeout(parent, 2*time.Second)
defer cancel()

// Отменить в конкретный момент
ctx, cancel = context.WithDeadline(parent, time.Now().Add(2*time.Second))
defer cancel()
```

`WithTimeout(parent, d)` — просто сокращение для `WithDeadline(parent, time.Now().Add(d))`. Когда
дедлайн наступает, контекст отменяется сам, а `Err()` возвращает `context.DeadlineExceeded`.
Вызвать `cancel` раньше дедлайна можно и нужно (через `defer`) — это освобождает таймер.

Важное свойство: **дочерний контекст не может «жить дольше» родителя**. Если у родителя дедлайн через
1 секунду, а вы создаёте дочерний с таймаутом 5 секунд, фактический дедлайн дочернего — 1 секунда:

```go
parent, cancel1 := context.WithTimeout(context.Background(), time.Second)
defer cancel1()
child, cancel2 := context.WithTimeout(parent, 5*time.Second)
defer cancel2()

d, _ := child.Deadline()
fmt.Println(time.Until(d).Round(time.Second)) // 1s — дедлайн родителя раньше
```

Так таймауты естественно «сужаются» по мере погружения: обработчик запроса имеет 10 секунд, из них
запросу к базе выделено 2 — и если до запроса к базе уже потрачено 9,5, у него останется 0,5.

### Пример: операция с таймаутом

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// slowQuery имитирует запрос к базе, который уважает контекст.
func slowQuery(ctx context.Context, d time.Duration) (string, error) {
	select {
	case <-time.After(d):
		return "данные", nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func main() {
	for _, d := range []time.Duration{50 * time.Millisecond, 200 * time.Millisecond} {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		res, err := slowQuery(ctx, d)
		cancel()

		switch {
		case errors.Is(err, context.DeadlineExceeded):
			fmt.Printf("запрос на %v: таймаут\n", d)
		case err != nil:
			fmt.Printf("запрос на %v: ошибка %v\n", d, err)
		default:
			fmt.Printf("запрос на %v: %s\n", d, res)
		}
	}
}
```

```
запрос на 50ms: данные
запрос на 200ms: таймаут
```

Здесь `cancel()` вызывается без `defer`, потому что мы в цикле: `defer` выполнился бы только при выходе
из `main`, и все контексты с таймерами жили бы до конца программы.

### ✅ Идиома: проверяйте ошибки через `errors.Is`

`context.Canceled` и `context.DeadlineExceeded` — значения-ошибки (sentinel errors). Ошибку контекста
обычно оборачивают по пути наверх (`fmt.Errorf("запрос к базе: %w", err)`), поэтому сравнивайте через
`errors.Is(err, context.DeadlineExceeded)`, а не через `==`.

> 💡 `context.DeadlineExceeded` реализует интерфейс `net.Error` с `Timeout() == true`, поэтому код,
> проверяющий сетевые таймауты, корректно распознаёт и его.

---

## 15.5. Дерево контекстов и распространение отмены

Контексты образуют **дерево**: у каждого производного контекста есть родитель. Отмена
распространяется **только вниз** — от родителя ко всем потомкам, но никогда вверх и не «вбок».

```
Background
└── ctxReq   (WithTimeout 10s)          ← отмена здесь отменяет всё поддерево
    ├── ctxDB    (WithTimeout 2s)
    │   └── ctxTx (WithCancel)
    └── ctxAPI   (WithCancel)           ← отмена здесь не затрагивает ctxDB
```

```go
package main

import (
	"context"
	"fmt"
)

func main() {
	root, cancelRoot := context.WithCancel(context.Background())
	a, cancelA := context.WithCancel(root)
	b, cancelB := context.WithCancel(root)
	a1, cancelA1 := context.WithCancel(a)
	defer cancelB()
	defer cancelA1()

	cancelA() // отменяем ветку a

	fmt.Println("root:", root.Err()) // <nil>  — родитель не затронут
	fmt.Println("a:   ", a.Err())    // context canceled
	fmt.Println("a1:  ", a1.Err())   // context canceled — потомок отменён
	fmt.Println("b:   ", b.Err())    // <nil>  — соседняя ветка не затронута

	cancelRoot()
	fmt.Println("b после root:", b.Err()) // context canceled
}
```

```
root: <nil>
a:    context canceled
a1:   context canceled
b:    <nil>
b после root: context canceled
```

### 🔍 Под капотом: как устроено дерево

`WithCancel` создаёт структуру `cancelCtx`: в ней мьютекс, лениво создаваемый канал `done`, ошибка
`err` и множество дочерних отменяемых контекстов `children`. При создании дочерний контекст
регистрируется у ближайшего отменяемого предка. `cancel()` под мьютексом записывает ошибку,
закрывает `done`, рекурсивно отменяет всех детей и удаляет себя из `children` родителя.

Если родитель — «чужая» реализация `Context`, которую пакет `context` не знает, приходится запускать
отдельную горутину, ждущую `parent.Done()` (с Go 1.21 её можно избежать, если чужой контекст
реализует метод `AfterFunc(func()) func() bool`; если же `parent.Done()` возвращает `nil`, отменять
нечего и горутина не нужна). Поэтому собственные реализации интерфейса `Context` писать почти
никогда не стоит.

`WithTimeout`/`WithDeadline` — это `timerCtx`: `cancelCtx` плюс `time.Timer`, который вызывает
`cancel(DeadlineExceeded)` по срабатыванию. Если дедлайн родителя раньше, таймер не создаётся вовсе —
достаточно отмены от родителя.

`WithValue` — `valueCtx`: ключ, значение и ссылка на родителя. `Value(k)` идёт вверх по цепочке, пока
не найдёт ключ, — это **линейный поиск** O(глубина).

---

## 15.6. Соглашения об использовании

У `context` есть набор правил, которым следует вся экосистема. Их стоит знать наизусть.

### ✅ `ctx` — первый параметр и называется `ctx`

```go
func FetchUser(ctx context.Context, id int64) (*User, error)
func (s *Store) Save(ctx context.Context, u *User) error
```

Не `c`, не `context`, не последний параметр — первый и `ctx`. Так код читается единообразно во всех
проектах.

### ✅ Не храните контекст в структурах

```go
// ПЛОХО
type Service struct {
	ctx context.Context
	db  *sql.DB
}

// ХОРОШО: контекст — параметр каждой операции
type Service struct {
	db *sql.DB
}

func (s *Service) Do(ctx context.Context) error { /* ... */ }
```

Контекст описывает *одну операцию* (один запрос), а структура живёт дольше и обслуживает многие
операции. Контекст, сохранённый в структуре, неизбежно окажется «чужим» для следующего вызова.
Исключения редки: например, структура, которая сама представляет одну операцию (как `http.Request`).

### ✅ Не передавайте `nil` вместо контекста

Если не знаете, какой контекст передать, — `context.TODO()`. Функции пакета `context` на `nil`-родителе
сразу паникуют (`panic: cannot create context from nil parent`), а остальной код, получив `nil`,
упадёт с nil-разыменованием при первом `ctx.Done()` — где-то глубоко и далеко от места ошибки.

### ✅ Контекст безопасен для конкурентного использования

Один и тот же `ctx` можно передать в любое число горутин. Все методы `Context` потокобезопасны.

### ✅ Функция, получившая контекст, должна его уважать

Если ваша функция принимает `ctx`, вызывающий вправе ожидать, что после отмены она быстро вернётся с
ошибкой. Передавайте `ctx` во все вызовы, которые его принимают (база, HTTP, другие ваши функции), и
проверяйте его в долгих циклах.

---

## 15.7. Проверка отмены: `ctx.Done()` и `ctx.Err()`

Отмена в Go **кооперативная**: контекст не может насильно остановить горутину. Он лишь сообщает
«пора заканчивать», а код сам должен это заметить. Есть два способа.

### В `select` — когда горутина чего-то ждёт

Любое потенциально долгое ожидание (канал, таймер) должно иметь «запасной выход» по `ctx.Done()`:

```go
select {
case job := <-jobs:
	process(job)
case <-ctx.Done():
	return ctx.Err()
}
```

Особенно важно это для **отправки** результата: если получатель ушёл, отправка без `select`
заблокируется навсегда — утечка горутины:

```go
// ПЛОХО: если потребитель перестал читать, горутина зависнет
out <- result

// ХОРОШО
select {
case out <- result:
case <-ctx.Done():
	return
}
```

### Через `ctx.Err()` — в вычислительном цикле

Если горутина ничего не ждёт, а просто долго считает, `select` не нужен — достаточно неблокирующей
проверки `ctx.Err()` между итерациями:

```go
func processAll(ctx context.Context, items []Item) error {
	for i, it := range items {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("остановлено на элементе %d: %w", i, err)
		}
		process(it)
	}
	return nil
}
```

`ctx.Err()` дешёв (в современных версиях у `cancelCtx` это атомарное чтение), но проверять его на *каждой* итерации очень короткого цикла
бессмысленно. Если итерация занимает наносекунды, проверяйте раз в N итераций; если миллисекунды —
на каждой.

### ⚠️ Частая ошибка: `select` с `default` вместо проверки

```go
// Работает, но многословно
select {
case <-ctx.Done():
	return ctx.Err()
default:
}

// То же самое проще
if err := ctx.Err(); err != nil {
	return err
}
```

### ⚠️ Частая ошибка: игнорировать контекст в блокирующем вызове

```go
func handler(ctx context.Context) error {
	time.Sleep(10 * time.Second) // отменить нельзя!
	// ...
}
```

`time.Sleep` не знает про контекст. Используйте прерываемый сон (упражнение 15.1):

```go
func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
```

### Если функция контекст не поддерживает

Иногда приходится вызывать код, который контекст не принимает (старая библиотека, тяжёлое
вычисление). Тогда его запускают в горутине и ждут результата *или* отмены:

```go
func withCtx[T any](ctx context.Context, f func() T) (T, error) {
	ch := make(chan T, 1) // буфер 1 — горутина не зависнет, если мы уйдём
	go func() { ch <- f() }()
	select {
	case v := <-ch:
		return v, nil
	case <-ctx.Done():
		var zero T
		return zero, ctx.Err()
	}
}
```

Это не останавливает `f` — она доработает в фоне и её результат будет выброшен, — но вызывающий
получит управление вовремя. Это предмет упражнения 15.4.

---

## 15.8. `WithValue`: значения уровня запроса

`context.WithValue(parent, key, val)` создаёт контекст, несущий пару «ключ — значение».
`ctx.Value(key)` ищет ключ вверх по цепочке родителей.

### Типизированные ключи

Ключ сравнивается оператором `==` как значение интерфейса — то есть совпадают **и тип, и значение**.
Если два пакета используют ключ-строку `"user"`, они перетрут значения друг друга. Поэтому ключ
**всегда** должен иметь собственный неэкспортируемый тип:

```go
package auth

import "context"

type ctxKey int // неэкспортируемый тип — снаружи пакета такой ключ не создать

const userKey ctxKey = 0

type User struct {
	ID   int64
	Name string
}

// WithUser возвращает контекст с пользователем.
func WithUser(ctx context.Context, u *User) context.Context {
	return context.WithValue(ctx, userKey, u)
}

// UserFrom достаёт пользователя из контекста.
func UserFrom(ctx context.Context) (*User, bool) {
	u, ok := ctx.Value(userKey).(*User)
	return u, ok
}
```

Требования самого `WithValue`: ключ не может быть `nil` и должен быть сравнимым (иначе — паника), и
документация прямо говорит, что он **не должен** быть строкой или другим встроенным типом.

Пакет экспортирует **функции-аксессоры**, а не ключ. Это даёт типобезопасность (`UserFrom` возвращает
`*User`, а не `any`), скрывает детали и не даёт другим пакетам подделать значение. Иногда в качестве
ключа используют пустую структуру `type userKey struct{}` — тоже хороший вариант, ключ занимает 0 байт.

Стандартный `go vet` такие ключи **не** проверяет; предупреждение о ключах встроенных типов даёт
линтер staticcheck (проверка SA1029, входит в golangci-lint):

```
should not use built-in type string as key for value; define your own type to avoid collisions
```

### Когда `WithValue` использовать НЕЛЬЗЯ

`WithValue` — для данных, которые **относятся к запросу и пересекают границы API**, при этом не влияют
на логику функции:

- ✅ идентификатор запроса / trace-id для логов и трассировки;
- ✅ аутентифицированный пользователь, проставленный middleware;
- ✅ метаданные для наблюдаемости (span, логгер с полями запроса).

Нельзя передавать через контекст:

- ❌ **обязательные параметры функции**. Если без значения функция не работает — это параметр, и
  он должен быть в сигнатуре. Скрытые зависимости через контекст не видны ни компилятору, ни читателю;
- ❌ **зависимости**: подключение к базе, логгер приложения, конфигурацию. Им место в полях структуры
  (dependency injection);
- ❌ опциональные параметры «чтобы не менять сигнатуру».

Плохой пример:

```go
// ПЛОХО: что нужно функции, не видно из сигнатуры; ошибка — только во время выполнения
func CreateOrder(ctx context.Context) error {
	db := ctx.Value("db").(*sql.DB)          // паника, если забыли положить
	limit := ctx.Value("limit").(int)
	// ...
}

// ХОРОШО
func (s *OrderService) CreateOrder(ctx context.Context, items []Item, limit int) error {
	// s.db — зависимость сервиса; ctx — только отмена, дедлайн и данные запроса
}
```

Ещё одна причина не злоупотреблять: поиск значения — линейный проход по цепочке контекстов, а сами
значения не типизированы.

---

## 15.9. Причина отмены: `WithCancelCause` и `Cause` (Go 1.20+)

`ctx.Err()` возвращает всего два варианта: `Canceled` или `DeadlineExceeded`. Но *почему* отменили?
Клиент ушёл? Соседняя подзадача упала? Исчерпана квота? Для этого в Go 1.20 появились **причины**:

```go
ctx, cancel := context.WithCancelCause(parent)
// cancel имеет тип context.CancelCauseFunc: func(cause error)

cancel(ErrQuotaExceeded)

fmt.Println(ctx.Err())            // context canceled — как и раньше
fmt.Println(context.Cause(ctx))   // ErrQuotaExceeded — причина
```

Свойства `context.Cause(ctx)`:

- если контекст отменён через `CancelCauseFunc` с причиной — возвращает её;
- если с `nil`-причиной или обычным способом — возвращает то же, что `ctx.Err()`;
- если контекст не отменён — `nil`;
- причина наследуется потомками: `Cause(child)` вернёт причину отмены предка.

Аналогично есть `context.WithDeadlineCause(parent, d, cause)` и `context.WithTimeoutCause(parent,
timeout, cause)` (Go 1.21): по истечении времени `Err()` вернёт `DeadlineExceeded`, а `Cause` — вашу
ошибку, например `errors.New("бэкенд платежей не ответил за 2с")`.

Пример: при первой ошибке отменить остальные подзадачи и сообщить им причину:

```go
ctx, cancel := context.WithCancelCause(parent)
defer cancel(nil)

for _, task := range tasks {
	go func() {
		if err := task(ctx); err != nil {
			cancel(fmt.Errorf("подзадача упала: %w", err)) // первая причина «побеждает»
		}
	}()
}
```

Именно так устроен `errgroup.WithContext` в новых версиях. В упражнении 15.6 проигравшие источники
получают причину `ErrLost`.

> 💡 Вызывающий код обычно проверяет `ctx.Err()` (стабильный API), а `context.Cause` использует для
> логов и диагностики — «почему нас отменили».

---

## 15.10. `AfterFunc`: действие при отмене (Go 1.21+)

`context.AfterFunc(ctx, f)` регистрирует функцию `f`, которая будет вызвана **в отдельной горутине**,
когда `ctx` отменят. Возвращает `stop func() bool` — отменить регистрацию (вернёт `true`, если успели
до вызова `f`).

```go
stop := context.AfterFunc(ctx, func() {
	conn.Close() // разблокировать чтение, которое не знает про контекст
})
defer stop()

n, err := conn.Read(buf) // если ctx отменят, Close прервёт Read
```

Детали поведения:

- если `ctx` уже отменён, `f` запускается сразу (тоже в своей горутине);
- несколько `AfterFunc` на одном контексте независимы — одна не заменяет другую;
- `stop()` возвращает `false`, если `f` уже запущена (или уже остановлена), и **не ждёт**
  завершения `f`; если нужно знать, что `f` закончилась, синхронизируйтесь с ней явно.

Типичные применения:

- **Прервать блокирующую операцию, не поддерживающую контекст**: закрыть соединение, выставить
  дедлайн сокета (`conn.SetReadDeadline(time.Now())`).
- **Разбудить ждущих на `sync.Cond`**: `Wait` нельзя прервать, но `AfterFunc` может сделать
  `Broadcast`, и ждущие, проснувшись, проверят `ctx.Err()`. Это упражнение 15.7.
- **Объединить отмену двух контекстов** («отменить ctxA, когда отменят ctxB»).

До Go 1.21 то же делали горутиной `go func() { <-ctx.Done(); f() }()`, но такая горутина жила, пока
контекст не отменят, — даже если операция давно закончилась. `AfterFunc` не держит горутину заранее,
а `stop` освобождает регистрацию.

---

## 15.11. `WithoutCancel`: отвязаться от отмены (Go 1.21+)

Иногда работу нужно **доделать даже после отмены запроса**: записать аудит-лог, отправить метрику,
закоммитить уже начатую операцию. `context.WithoutCancel(parent)` возвращает контекст, который
**сохраняет значения** родителя (request-id для логов), но **не отменяется** вместе с ним и не имеет
дедлайна:

```go
func handler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	// ... основная работа с ctx ...

	// Аудит должен записаться, даже если клиент уже отключился.
	auditCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	go func() {
		defer cancel()
		writeAudit(auditCtx, "заказ создан")
	}()
}
```

Обратите внимание: «неотменяемый» контекст всё равно стоит ограничить собственным таймаутом, иначе
фоновая работа может повиснуть навсегда.

---

## 15.12. Контекст в HTTP-сервере и клиенте (кратко)

Подробно HTTP разберём в главе 18, а здесь — как туда встраивается контекст.

### Сервер

Каждый входящий запрос `*http.Request` несёт контекст: `r.Context()`. Сервер **отменяет его**, когда
клиент закрыл соединение, когда запрос HTTP/2 был сброшен или когда обработчик вернулся.

```go
func handler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Таймаут на работу обработчика сужает контекст запроса.
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	user, err := db.FindUser(ctx, r.PathValue("id")) // отменится, если клиент ушёл
	if errors.Is(err, context.Canceled) {
		return // клиент ушёл — отвечать некому
	}
	if errors.Is(err, context.DeadlineExceeded) {
		http.Error(w, "таймаут", http.StatusGatewayTimeout)
		return
	}
	// ...
}
```

Middleware кладёт данные запроса в контекст и передаёт дальше новый запрос:

```go
func withRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			id = newID()
		}
		ctx := requestid.With(r.Context(), id)
		next.ServeHTTP(w, r.WithContext(ctx)) // r.WithContext — копия запроса с новым контекстом
	})
}
```

### Клиент

Исходящий запрос привязывается к контексту при создании:

```go
ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
defer cancel()

req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.example.com/users", nil)
if err != nil {
	return err
}
resp, err := http.DefaultClient.Do(req) // прервётся по отмене или дедлайну ctx
if err != nil {
	return err // обёртка над context.DeadlineExceeded при таймауте
}
defer resp.Body.Close()
```

Контекст действует и на чтение тела ответа: если он отменён во время `io.ReadAll(resp.Body)`, чтение
вернёт ошибку.

### Graceful shutdown с `signal.NotifyContext`

Помните graceful shutdown из главы 14? С контекстом он становится короче:

```go
func main() {
	// ctx отменится по Ctrl+C или SIGTERM
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal(err)
	}
}
```

Функция `run` и всё, что она запускает, получают один контекст, который отменится по сигналу.
Вызов `stop()` отменяет подписку на сигналы и возвращает им поведение по умолчанию: удобно вызвать
его сразу после первого сигнала, чтобы *второй* Ctrl+C завершал зависшую программу немедленно.

---

## 15.13. Частые ошибки с context

Сведём вместе ловушки, которые чаще всего встречаются на ревью.

### ⚠️ Горутина переживает запрос с контекстом запроса

```go
// ПЛОХО: r.Context() отменится, как только обработчик вернётся
func handler(w http.ResponseWriter, r *http.Request) {
	go sendEmail(r.Context(), r.FormValue("to")) // письмо почти наверняка не уйдёт
	w.WriteHeader(http.StatusAccepted)
}

// ХОРОШО: значения запроса сохраняем, отмену — нет; свой таймаут обязателен
func handler2(w http.ResponseWriter, r *http.Request) {
	to := r.FormValue("to") // данные запроса читаем ДО запуска горутины
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 30*time.Second)
	go func() {
		defer cancel()
		sendEmail(ctx, to)
	}()
	w.WriteHeader(http.StatusAccepted)
}
```

`*http.Request` после возврата из обработчика использовать нельзя, поэтому всё нужное из запроса
извлекают заранее.

### ⚠️ `defer cancel()` в цикле

`defer` выполнится только при выходе из функции, поэтому `ctx, cancel := context.WithTimeout(...)`
+ `defer cancel()` внутри длинного цикла копит таймеры и дочерние контексты до конца функции.
Вызывайте `cancel()` в конце итерации явно или вынесите тело итерации в отдельную функцию (см. пример
в 15.4).

### ⚠️ Сравнение обёрнутой ошибки через `==`

`err == context.Canceled` перестаёт работать, как только кто-то по пути написал
`fmt.Errorf("...: %w", err)`. Только `errors.Is`.

### ⚠️ Потеря контекста в середине цепочки

```go
func (s *Service) Handle(ctx context.Context, item Item) error {
	return s.repo.Save(context.Background(), item) // ПЛОХО: отмена и дедлайн потеряны
}
```

Если функция получила `ctx`, она передаёт его (или производный от него) дальше. `Background()` в
середине цепочки — почти всегда ошибка; если отвязка от отмены действительно нужна, пишите
`context.WithoutCancel(ctx)` — так сохранятся хотя бы значения (trace-id).

### ⚠️ Отменённый контекст в `select` без проверки после

`select` с готовыми `ctx.Done()` и каналом данных выбирает **случайно** (глава 14). Если после отмены
нельзя обрабатывать данные, проверяйте `ctx.Err()` и после успешного приёма.

---

## 15.14. Собираем всё вместе

Пример, объединяющий материал главы: параллельно опрашиваем несколько «реплик», берём первый ответ,
ограничиваем всё таймаутом и прокидываем идентификатор запроса для логов.

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"
)

type ctxKey int

const requestIDKey ctxKey = 0

var errLost = errors.New("ответила другая реплика")

func withRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey, id)
}

func requestID(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey).(string)
	return id
}

// askReplica имитирует сетевой запрос к реплике с случайной задержкой.
func askReplica(ctx context.Context, name string) (string, error) {
	d := time.Duration(rand.IntN(150)) * time.Millisecond
	select {
	case <-time.After(d):
		return fmt.Sprintf("ответ от %s за %v", name, d), nil
	case <-ctx.Done():
		fmt.Printf("[%s] %s: отменена (%v)\n", requestID(ctx), name, context.Cause(ctx))
		return "", ctx.Err()
	}
}

func first(ctx context.Context, replicas []string) (string, error) {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(errLost) // проигравшие узнают причину

	type result struct {
		v   string
		err error
	}
	results := make(chan result, len(replicas)) // никто не зависнет на отправке
	for _, r := range replicas {
		go func() {
			v, err := askReplica(ctx, r)
			results <- result{v, err}
		}()
	}

	var errs []error
	for range replicas {
		select {
		case r := <-results:
			if r.err == nil {
				return r.v, nil
			}
			errs = append(errs, r.err)
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	return "", errors.Join(errs...)
}

func main() {
	ctx := withRequestID(context.Background(), "req-7")
	ctx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()

	v, err := first(ctx, []string{"a", "b", "c"})
	if err != nil {
		fmt.Println("ошибка:", err)
	} else {
		fmt.Println(v)
	}
	time.Sleep(20 * time.Millisecond) // даём проигравшим напечатать (только для демонстрации)
}
```

Возможный вывод:

```
ответ от b за 31ms
[req-7] c: отменена (ответила другая реплика)
[req-7] a: отменена (ответила другая реплика)
```

А если все реплики медленнее 100 мс:

```
ошибка: context deadline exceeded
[req-7] a: отменена (context deadline exceeded)
...
```

Обратите внимание, как работают вместе: значение (`requestID`) пережило два уровня производных
контекстов; таймаут родителя ограничил всю операцию; причина `errLost` дошла до проигравших; буфер
канала исключил утечку.

---

## Итоги

- `context.Context` несёт сигнал отмены (`Done`), дедлайн, причину (`Err`, `Cause`) и значения
  запроса. Это стандартный способ остановить цепочку операций.
- Корни: `Background()` (main, тесты, входящие запросы) и `TODO()` (метка «контекст ещё не протянут»).
- `WithCancel`, `WithTimeout`, `WithDeadline` создают дочерний контекст; **`defer cancel()` всегда**
  (`go vet` проверяет). Дочерний не переживёт родителя.
- Отмена идёт по дереву **только вниз**: от родителя ко всем потомкам.
- `ctx` — первый параметр, называется `ctx`, не хранится в структурах, никогда не `nil`.
- Отмена кооперативная: ждите в `select` с `case <-ctx.Done()`, в вычислениях проверяйте
  `ctx.Err()`. Ошибки сравнивайте через `errors.Is`.
- `WithValue` — только для данных уровня запроса (request-id, пользователь, трассировка), ключи —
  собственного неэкспортируемого типа, доступ — через функции-аксессоры. Не для параметров и
  зависимостей.
- Go 1.20–1.21: `WithCancelCause`/`Cause` — причина отмены; `AfterFunc` — действие при отмене;
  `WithoutCancel` — значения без отмены; `WithTimeoutCause`/`WithDeadlineCause`.
- Частые ошибки: горутина, живущая дольше запроса, с `r.Context()`; `defer cancel()` в цикле;
  `==` вместо `errors.Is`; `context.Background()` посреди цепочки вызовов.
- В HTTP: `r.Context()` на сервере, `http.NewRequestWithContext` на клиенте,
  `signal.NotifyContext` для graceful shutdown.

## Вопросы для самопроверки

1. Какие четыре вещи несёт `context.Context`?
   <details><summary>Ответ</summary>

   Сигнал отмены (канал `Done()`), дедлайн (`Deadline()`), ошибку/причину отмены (`Err()`, а также
   `context.Cause`) и значения уровня запроса (`Value(key)`).
   </details>

2. Чем `context.TODO()` отличается от `context.Background()`?
   <details><summary>Ответ</summary>

   Технически ничем — оба пустые, неотменяемые. Разница в намерении: `TODO` означает «здесь должен
   быть настоящий контекст, но он пока не протянут» и служит меткой для рефакторинга.
   </details>

3. Почему нужно вызывать `cancel`, даже если операция завершилась успешно?
   <details><summary>Ответ</summary>

   Пока дочерний контекст не отменён, родитель держит ссылку на него в списке детей, а у
   `WithTimeout`/`WithDeadline` ещё и работает таймер. Без `cancel` эти ресурсы живут до отмены
   родителя (возможно, вечно) — утечка. `go vet` (lostcancel) сообщает о забытом `cancel`.
   </details>

4. Родитель имеет дедлайн через 1 с, вы создали дочерний `WithTimeout(parent, 5*time.Second)`. Когда
   отменится дочерний?
   <details><summary>Ответ</summary>

   Через 1 секунду, вместе с родителем: отмена распространяется вниз, и дочерний контекст не может
   жить дольше родителя. `child.Deadline()` вернёт дедлайн родителя.
   </details>

5. Если отменить дочерний контекст, что будет с родителем и «братьями»?
   <details><summary>Ответ</summary>

   Ничего. Отмена распространяется только вниз — на потомков отменённого контекста. Родитель и
   соседние ветки не затрагиваются.
   </details>

6. Почему контекст не принято хранить в полях структуры?
   <details><summary>Ответ</summary>

   Контекст описывает одну операцию/запрос, а структура обычно живёт дольше и обслуживает много
   операций. Сохранённый контекст окажется чужим для следующих вызовов (уже отменён или с чужими
   значениями), а зависимость становится неявной. Контекст передают параметром в каждый метод.
   </details>

7. Как прервать долгий вычислительный цикл по отмене контекста? А ожидание на канале?
   <details><summary>Ответ</summary>

   В цикле — проверять `if err := ctx.Err(); err != nil { return err }` между итерациями (или раз в N
   итераций). Ожидание на канале — через `select` с дополнительной веткой `case <-ctx.Done():`.
   </details>

8. Почему ключ для `WithValue` должен иметь собственный неэкспортируемый тип?
   <details><summary>Ответ</summary>

   Ключи сравниваются как значения интерфейса: совпадать должны и тип, и значение. Ключ встроенного
   типа (например, строка `"user"`) может совпасть с ключом другого пакета, и значения перетрут друг
   друга. Неэкспортируемый тип гарантирует уникальность: никто вне пакета не создаст такой ключ.
   </details>

9. Назовите два примера данных, которые уместно класть в контекст, и два — которые нельзя.
   <details><summary>Ответ</summary>

   Уместно: идентификатор запроса/trace-id, аутентифицированный пользователь, span трассировки.
   Нельзя: обязательные параметры функции (лимит, ID заказа), зависимости (подключение к БД, логгер
   приложения, конфигурация) — им место в сигнатуре и в полях структуры.
   </details>

10. Чем `context.Cause(ctx)` отличается от `ctx.Err()`?
    <details><summary>Ответ</summary>

    `Err()` возвращает только `context.Canceled` или `context.DeadlineExceeded`. `Cause` возвращает
    причину, переданную в `CancelCauseFunc` (или заданную `WithTimeoutCause`/`WithDeadlineCause`); если
    причины нет — то же, что `Err()`; если контекст не отменён — `nil`.
    </details>

11. Для чего нужна `context.AfterFunc`? Приведите пример.
    <details><summary>Ответ</summary>

    Чтобы выполнить действие в момент отмены контекста, обычно — прервать операцию, не поддерживающую
    контекст: закрыть соединение, чтобы прервать блокирующий `Read`, или сделать `cond.Broadcast()`,
    чтобы разбудить горутины, ждущие на `sync.Cond`. Возвращаемый `stop` отменяет регистрацию.
    </details>

12. Когда нужен `context.WithoutCancel`?
    <details><summary>Ответ</summary>

    Когда работа должна завершиться даже после отмены родительского контекста (например, запись
    аудита или метрик после ухода клиента), но значения запроса (request-id) нужно сохранить.
    Такой контекст стоит ограничить собственным таймаутом.
    </details>

13. Что произойдёт, если передать `nil` в `context.WithCancel`? А что подсказывает `go vet` о ключах
    `WithValue` типа `string`?
    <details><summary>Ответ</summary>

    `WithCancel(nil)` (как и другие `With...`) паникует: `cannot create context from nil parent`.
    `go vet` ключи `WithValue` не проверяет вовсе — о ключах встроенных типов предупреждает
    staticcheck (SA1029). Сам `WithValue` паникует только на `nil` или несравнимом ключе.
    </details>

14. Обработчик HTTP запускает `go sendEmail(r.Context(), ...)` и сразу возвращает ответ. Что не так?
    <details><summary>Ответ</summary>

    Контекст запроса отменяется, когда обработчик возвращается, поэтому фоновая работа будет
    прервана почти сразу. Нужен `context.WithoutCancel(r.Context())` (сохраняет значения, но не
    отмену) плюс собственный `WithTimeout`, а данные из запроса нужно извлечь до запуска горутины.
    </details>

15. `stop := context.AfterFunc(ctx, f)`; `stop()` вернул `false`. Что это значит и закончилась ли `f`?
    <details><summary>Ответ</summary>

    `false` значит, что `f` уже была запущена (контекст отменён) или регистрация уже была снята.
    `stop` не ждёт завершения `f`, поэтому `f` может ещё выполняться; если это важно, нужна явная
    синхронизация (канал, `WaitGroup`).
    </details>

## Упражнения

- **15.1 Прерываемый сон** ⭐ — `exercises/ch15/ex01_sleep` — `go test ./exercises/ch15/ex01_sleep`
- **15.2 Значения запроса с типизированным ключом** ⭐ — `exercises/ch15/ex02_request_id` — `go test ./exercises/ch15/ex02_request_id`
- **15.3 Отменяемая долгая операция** ⭐⭐ — `exercises/ch15/ex03_process` — `go test ./exercises/ch15/ex03_process`
- **15.4 Таймаут для любой операции** ⭐⭐ — `exercises/ch15/ex04_timeout` — `go test ./exercises/ch15/ex04_timeout`
- **15.5 Retry с экспоненциальной задержкой** ⭐⭐ — `exercises/ch15/ex05_retry` — `go test ./exercises/ch15/ex05_retry`
- **15.6 Первый успешный ответ** ⭐⭐⭐ — `exercises/ch15/ex06_first` — `go test ./exercises/ch15/ex06_first`
- **15.7 Отменяемое ожидание на sync.Cond** ⭐⭐⭐ — `exercises/ch15/ex07_queue` — `go test ./exercises/ch15/ex07_queue`

Проверить всю главу: `go run ./cmd/progress ch15`.
