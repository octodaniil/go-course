# Глава 10. Обработка ошибок

> «Errors are values» — ошибки это значения.
> — Роб Пайк

В Go нет исключений в привычном смысле. Функция, которая может не справиться, возвращает ошибку
**последним результатом**, а вызывающий код явно её проверяет. Поначалу это кажется многословным:
`if err != nil` встречается в коде на каждом шагу. Но за этой многословностью стоит продуманная идея:
путь ошибки виден в коде так же ясно, как путь успеха, и ни одна ошибка не «пролетает» через десяток
вызовов незамеченной. В этой главе мы разберём, как обращаться с ошибками профессионально: добавлять
контекст, оборачивать, проверять по типу и по значению, объединять — и когда всё-таки уместна паника.

## Что ты узнаешь

- Почему в Go ошибка — это обычное значение, и что это даёт.
- Идиому `if err != nil` и правила «счастливого пути».
- Как создавать ошибки: `errors.New`, `fmt.Errorf`, собственные типы.
- Оборачивание ошибок через `%w` и разворачивание: `errors.Unwrap`, `errors.Is`, `errors.As`;
  собственные методы `Is` и `As`.
- Объединение нескольких ошибок: `errors.Join`, несколько `%w`, свой `Unwrap() []error`.
- Sentinel-ошибки и собственные типы ошибок: что когда выбирать.
- Как правильно добавлять контекст, чтобы сообщение об ошибке читалось как трасса.
- `panic` и `recover`: когда паника допустима (`Must`-функции, инварианты) и как защищать горутины
  и серверы.
- Ловушку typed nil error.
- Как не терять ошибки `Close` в `defer`.
- Почему ошибку обрабатывают ровно один раз и почему `log.Fatal` — только в `main`.
- Ошибки отмены `context.Canceled` и `context.DeadlineExceeded`.

## 10.1. Ошибка — это значение

Тип `error` — обычный встроенный интерфейс:

```go
type error interface {
	Error() string
}
```

Любой тип с методом `Error() string` — ошибка. Никакой магии, отдельного механизма раскрутки стека,
специального синтаксиса. Функции возвращают ошибку как обычный результат:

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	for _, s := range []string{"42", "4x2", "99999999999999999999"} {
		n, err := strconv.Atoi(s)
		if err != nil {
			fmt.Println("ошибка:", err)
			continue
		}
		fmt.Println("число:", n)
	}
}
```

Вывод:

```
число: 42
ошибка: strconv.Atoi: parsing "4x2": invalid syntax
ошибка: strconv.Atoi: parsing "99999999999999999999": value out of range
```

**Почему не исключения?** У исключений есть скрытая стоимость: глядя на строку `x := parse(s)`,
нельзя понять, может ли она прервать выполнение функции и куда управление прыгнет дальше. Код с
исключениями легко пишется, но сложно читается и проверяется на корректность: любая строка — потенциальный
выход. В Go каждая точка, где может произойти ошибка, видна явно, а обработка — это обычный код с
`if`, циклами и функциями. Раз ошибки — значения, с ними можно делать всё, что с любыми значениями:
сохранять, сравнивать, складывать в срез, передавать в каналах, оборачивать.

Соглашения:

- Ошибка — **последний** результат функции: `func Open(name string) (*File, error)`.
- Если `err != nil`, остальные результаты обычно не используются (их значение — нулевое или
  неопределённое, если документация не говорит иного). Исключение — `io.Reader.Read`, который может
  вернуть и данные, и ошибку (глава 9).
- Если функция может упасть только одним очевидным способом, иногда возвращают `bool` вместо `error`:
  `v, ok := m[key]`, `strings.Cut`.

## 10.2. Идиома `if err != nil` и счастливый путь

```go
func readConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config %s: %w", path, err)
	}

	if cfg.Port == 0 {
		cfg.Port = 8080
	}
	return cfg, nil
}
```

Обрати внимание на форму кода:

- **Ошибка обрабатывается сразу** после вызова и почти всегда — ранним `return`.
- **Счастливый путь идёт по левому краю**, без вложенности. Читая функцию сверху вниз по левой
  колонке, видишь основной сценарий; отступы — это обработка проблем.
- **Короткая форма** `if err := f(); err != nil { ... }` ограничивает область видимости `err`
  блоком `if`, когда результат больше не нужен.

> ⚠️ **Частая ошибка: else после return.**
>
> ```go
> // Плохо: лишняя вложенность, счастливый путь уехал вправо.
> if err == nil {
> 	data := process(x)
> 	if err := save(data); err == nil {
> 		return nil
> 	} else {
> 		return err
> 	}
> } else {
> 	return err
> }
>
> // Хорошо: ранний выход.
> if err != nil {
> 	return err
> }
> data := process(x)
> return save(data)
> ```

> ⚠️ **Частая ошибка: проигнорированная ошибка.**
>
> ```go
> f, _ := os.Open(path)      // если файла нет, f == nil — ошибка потеряна
> defer f.Close()            // Close на nil *os.File вернёт os.ErrInvalid; первое чтение из f тоже вернёт ошибку
> json.NewEncoder(w).Encode(v) // ошибка записи молча потеряна
> ```
>
> Игнорировать ошибку можно только сознательно и с комментарием, почему это безопасно. Линтеры
> (например, `errcheck`, входящий в `golangci-lint`) находят такие места автоматически.

> ✅ **Идиома: обработай ошибку ровно один раз.** Либо обработай (залогируй, верни значение по
> умолчанию, повтори), либо верни наверх — но не оба сразу. Код, который и логирует, и возвращает
> ошибку, приводит к тому, что одна проблема попадает в лог пять раз на разных уровнях.

## 10.3. Создание ошибок: `errors.New` и `fmt.Errorf`

Самый простой способ — `errors.New`:

```go
var ErrEmptyName = errors.New("empty name")
```

Если нужно подставить данные — `fmt.Errorf`:

```go
if age < 0 {
	return fmt.Errorf("invalid age %d: must be non-negative", age)
}
```

Стиль сообщений об ошибках в Go (его проверяют линтеры и ревьюеры):

- **со строчной буквы** и **без точки в конце** — потому что ошибки склеиваются в цепочки:
  `open config: read /etc/app.json: permission denied`;
- без слов «error», «failed to» в начале (распространённое соглашение, а не официальное правило) —
  и так понятно, что это ошибка: пиши `open config`, а не `failed to open config`;
- кратко и с конкретикой: какие данные, какая операция.

> 🔍 **Под капотом.** `errors.New` возвращает указатель на маленькую структуру:
>
> ```go
> type errorString struct{ s string }
>
> func (e *errorString) Error() string { return e.s }
>
> func New(text string) error { return &errorString{text} }
> ```
>
> Именно **указатель** — поэтому две ошибки с одинаковым текстом **не равны**:
> `errors.New("x") == errors.New("x")` — `false`. Сравниваются указатели, а не строки. Это
> сделано специально: иначе ошибка из одного пакета случайно совпала бы с одноимённой ошибкой
> из другого.

## 10.4. Sentinel-ошибки

**Sentinel-ошибка** («ошибка-часовой») — заранее объявленная экспортируемая переменная, с которой
вызывающий код сравнивает результат. Примеры из стандартной библиотеки: `io.EOF`,
`sql.ErrNoRows`, `os.ErrNotExist` (он же `fs.ErrNotExist`), `context.Canceled`,
`errors.ErrUnsupported` (Go 1.21 — «операция не поддерживается»).

```go
package main

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("not found")

var users = map[int]string{1: "Анна", 2: "Борис"}

func FindUser(id int) (string, error) {
	name, ok := users[id]
	if !ok {
		return "", ErrNotFound
	}
	return name, nil
}

func main() {
	for _, id := range []int{1, 7} {
		name, err := FindUser(id)
		if err == ErrNotFound { // сравнение по идентичности
			fmt.Printf("пользователь %d не найден\n", id)
			continue
		}
		fmt.Println("найден:", name)
	}
}
```

Вывод:

```
найден: Анна
пользователь 7 не найден
```

Sentinel-ошибки удобны, когда вызывающему коду нужно отличать **конкретную ситуацию** от прочих
ошибок и данных об ошибке не требуется. Например, `io.EOF` — это даже не ошибка, а сигнал «данные
кончились».

Минусы sentinel-ошибок:

- Они становятся **частью публичного API**. Удалить или переименовать — значит сломать пользователей.
- Они создают зависимость: чтобы сравнить с `sql.ErrNoRows`, нужно импортировать `database/sql`.
- Сравнение через `==` ломается, как только кто-то добавит к ошибке контекст (об этом — дальше).

## 10.5. Добавление контекста и оборачивание (`%w`)

Представь, что в логах сервиса появилась строка `permission denied`. Какой файл? Из какой операции?
Голая ошибка нижнего уровня бесполезна без контекста. Поэтому каждый уровень программы добавляет
к ошибке, что **он** пытался сделать:

```
load config: read /etc/app/config.json: open /etc/app/config.json: permission denied
```

Такое сообщение читается как трасса: снаружи — верхний уровень, внутри — первопричина.

Контекст добавляют через `fmt.Errorf`. Ключевой вопрос — какой глагол использовать для исходной
ошибки:

```go
fmt.Errorf("read config: %v", err) // текст err вставлен; связь с исходной ошибкой ПОТЕРЯНА
fmt.Errorf("read config: %w", err) // текст тот же, но ошибка ОБЁРНУТА — её можно достать
```

С `%w` (wrap, Go 1.13+) `fmt.Errorf` возвращает значение типа `*fmt.wrapError`, у которого есть метод
`Unwrap() error`, возвращающий исходную ошибку. Получается **цепочка ошибок**:

```
  *fmt.wrapError "load config: read ...: permission denied"
        │ Unwrap()
        ▼
  *fmt.wrapError "read /etc/app/config.json: open ...: permission denied"
        │ Unwrap()
        ▼
  *fs.PathError {Op: "open", Path: "/etc/app/config.json", Err: ...}
        │ Unwrap()
        ▼
  syscall.Errno  (EACCES — "permission denied")
```

`errors.Unwrap(err)` возвращает следующую ошибку в цепочке (или nil). Напрямую его вызывают редко —
обычно используют `errors.Is` и `errors.As`, которые обходят цепочку сами.

> ✅ **Когда `%w`, а когда `%v`?** Оборачивая через `%w`, ты делаешь внутреннюю ошибку **частью
> своего API**: вызывающие начнут проверять `errors.Is(err, sql.ErrNoRows)`, и если ты потом
> перейдёшь с SQL на другое хранилище, их код сломается. Поэтому:
>
> - `%w` — когда вызывающему полезно знать первопричину (`fs.ErrNotExist`, `context.Canceled`,
>   твои собственные sentinel-ошибки);
> - `%v` — когда ошибка — деталь реализации, которую ты не хочешь раскрывать (например, на границе
>   публичной библиотеки). Текст сохранится для логов, а связь с внутренностями — нет.

## 10.6. `errors.Is`: сравнение по значению в цепочке

Как только ошибку обернули, сравнение `==` перестаёт работать:

```go
err := fmt.Errorf("find user %d: %w", id, ErrNotFound)
fmt.Println(err == ErrNotFound)          // false — это другая ошибка-обёртка
fmt.Println(errors.Is(err, ErrNotFound)) // true
```

`errors.Is(err, target)` проходит по всей цепочке (`err`, `Unwrap(err)`, `Unwrap(Unwrap(err))`, ...)
и возвращает `true`, если какой-то элемент **равен** `target`. Кроме `==`, тип ошибки может
определить метод `Is(target error) bool` для собственной логики сравнения.

> ✅ **Идиома.** Всегда сравнивай ошибки через `errors.Is(err, ErrX)`, а не `err == ErrX` — даже если
> сейчас никто не оборачивает. Завтра кто-то добавит контекст, и `==` тихо перестанет срабатывать.
> Единственное устоявшееся исключение — `err == io.EOF` при чтении: по контракту `Read` возвращает
> `io.EOF` без обёртки.

## 10.7. Собственные типы ошибок и `errors.As`

Когда вызывающему коду нужны **данные** об ошибке (какое поле не прошло валидацию, какой HTTP-код
вернул сервер, сколько секунд подождать), sentinel-ошибки не подходят. Нужен свой тип:

```go
package main

import (
	"errors"
	"fmt"
)

// ValidationError несёт данные: какое поле и почему.
type ValidationError struct {
	Field  string
	Reason string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("invalid %s: %s", e.Field, e.Reason)
}

type User struct {
	Name  string
	Email string
}

func validate(u User) error {
	if u.Name == "" {
		return &ValidationError{Field: "name", Reason: "must not be empty"}
	}
	return nil
}

func register(u User) error {
	if err := validate(u); err != nil {
		return fmt.Errorf("register: %w", err)
	}
	return nil
}

func main() {
	err := register(User{Email: "x@example.com"})
	fmt.Println(err)

	var ve *ValidationError
	if errors.As(err, &ve) {
		fmt.Printf("подсветить поле %q в форме\n", ve.Field)
	}
}
```

Вывод:

```
register: invalid name: must not be empty
подсветить поле "name" в форме
```

`errors.As(err, &target)` ищет в цепочке первую ошибку, которую можно присвоить `target`, и, если
нашёл, **присваивает** её и возвращает `true`. Второй аргумент — **указатель** на переменную нужного
типа (здесь — указатель на `*ValidationError`, то есть `**ValidationError`). Если передать не
указатель, `errors.As` запаникует; `go vet` ловит эту ошибку при проверке.

`target` может быть и интерфейсом — тогда ищется ошибка, **реализующая** этот интерфейс. Так
проверяют поведение, а не конкретный тип:

```go
// Любая ошибка с методом Timeout() bool — net.Error, url.Error, своя...
var te interface{ Timeout() bool }
if errors.As(err, &te) && te.Timeout() {
	// повторить запрос
}
```

> ⚠️ **Частая ошибка: получатель метода Error и тип в As должны совпадать.** Если `Error()`
> объявлен на `*ValidationError`, то ошибкой является именно указатель, и искать нужно
> `var ve *ValidationError`. Если искать `var ve ValidationError`, `errors.As` **запаникует**:
> тип `ValidationError` (без указателя) вообще не реализует `error`, искать его бессмысленно.
> `go vet` предупредит об этом ещё до запуска.
> Правило: создавай ошибку как `&MyErr{...}`, объявляй `Error()` на `*MyErr`, ищи `*MyErr`.

### Как это устроено

Упрощённо `errors.Is` выглядит так (настоящая реализация в `errors/wrap.go` дополнительно обходит
деревья из `Unwrap() []error`):

```go
func Is(err, target error) bool {
	for err != nil {
		if err == target { // для сравнимых типов
			return true
		}
		if x, ok := err.(interface{ Is(error) bool }); ok && x.Is(target) {
			return true
		}
		u, ok := err.(interface{ Unwrap() error })
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}
```

Обрати внимание, сколько здесь интерфейсов из главы 9: метод `Unwrap` не входит в интерфейс `error`,
его наличие проверяется type assertion к анонимному интерфейсу. Любой твой тип ошибки может
участвовать в цепочках — достаточно добавить метод `Unwrap() error`:

```go
// QueryError — ошибка запроса к БД с первопричиной.
type QueryError struct {
	Query string
	Err   error
}

func (e *QueryError) Error() string { return "query " + e.Query + ": " + e.Err.Error() }
func (e *QueryError) Unwrap() error { return e.Err }
```

> 🔍 **Тонкость реализации.** Настоящий `errors.Is` перед `err == target` проверяет, что тип
> `target` **сравним** (через внутренний `reflectlite`). Поэтому ошибка-структура со срезом внутри
> не вызовет паники «comparing uncomparable type» — просто сравнение `==` будет пропущено, и
> останется шанс только у метода `Is`.

### Свои методы `Is` и `As`

`errors.Is` и `errors.As` можно «научить» нестандартному сравнению. Если у ошибки в цепочке есть
метод `Is(target error) bool`, `errors.Is` вызовет его для каждого элемента цепочки; если есть
`As(target any) bool` — его вызовет `errors.As`. Это пригождается в трёх ситуациях:

1. **Сравнение по части полей** — «любая ошибка 404, неважно, для какого URL».
2. **Классы ошибок** — одна ошибка соответствует нескольким sentinel-значениям
   (`ErrNotFound`, `ErrRetryable`), не будучи ни одним из них.
3. **Совместимость** — старый тип ошибки умеет «притворяться» новым при `errors.As`.

```go
package main

import (
	"errors"
	"fmt"
	"net/http"
)

// HTTPError — ошибка ответа сервера с кодом статуса.
type HTTPError struct {
	Code int
	URL  string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("%s: %d %s", e.URL, e.Code, http.StatusText(e.Code))
}

// Is позволяет сравнивать с «шаблоном»: errors.Is(err, &HTTPError{Code: 404})
// истинно для ЛЮБОЙ ошибки 404, независимо от URL.
func (e *HTTPError) Is(target error) bool {
	t, ok := target.(*HTTPError)
	if !ok {
		return false
	}
	return t.Code == e.Code
}

// Классы ошибок как sentinel-значения.
var (
	ErrNotFound  = errors.New("not found")
	ErrRetryable = errors.New("retryable")
)

// Второй вариант Is: ошибка сама сообщает, каким «классам» она соответствует.
type statusError struct{ code int }

func (e statusError) Error() string { return fmt.Sprintf("status %d", e.code) }

func (e statusError) Is(target error) bool {
	switch target {
	case ErrNotFound:
		return e.code == http.StatusNotFound
	case ErrRetryable:
		return e.code == http.StatusTooManyRequests || e.code >= 500
	}
	return false
}

// Старая ошибка «изображает» *HTTPError при errors.As.
type legacyError struct{ msg string }

func (e *legacyError) Error() string { return e.msg }

func (e *legacyError) As(target any) bool {
	if p, ok := target.(**HTTPError); ok {
		*p = &HTTPError{Code: http.StatusBadGateway, URL: "legacy"}
		return true
	}
	return false
}

func main() {
	err := fmt.Errorf("fetch profile: %w", &HTTPError{Code: 404, URL: "/users/7"})
	fmt.Println(err)
	fmt.Println(errors.Is(err, &HTTPError{Code: 404})) // true: сработал метод Is
	fmt.Println(errors.Is(err, &HTTPError{Code: 500})) // false

	for _, code := range []int{404, 503, 400} {
		e := fmt.Errorf("call api: %w", statusError{code})
		fmt.Println(code, errors.Is(e, ErrNotFound), errors.Is(e, ErrRetryable))
	}

	var he *HTTPError
	if errors.As(fmt.Errorf("wrap: %w", &legacyError{"old"}), &he) {
		fmt.Println("As через метод As:", he.Code, he.URL)
	}
}
```

Вывод:

```
fetch profile: /users/7: 404 Not Found
true
false
404 true false
503 false true
400 false false
As через метод As: 502 legacy
```

Правила для собственных `Is`/`As` (их ты применишь в упражнении 10.9):

- `Is` должен быть **поверхностным**: сравнивать только сам `e` с `target`, не вызывая `Unwrap` и не
  обходя цепочку, — это сделает `errors.Is`.
- `Is` не должен паниковать на неожиданном `target` — просто возвращай `false`.
- `As` получает `target` типа `any` — это указатель на переменную; присвоить можно, только
  проверив её тип (`target.(**HTTPError)`).
- Пример из стандартной библиотеки: `syscall.Errno` реализует `Is`, поэтому
  `errors.Is(err, fs.ErrNotExist)` истинно и для `ENOENT` на Linux, и для `ERROR_FILE_NOT_FOUND`
  на Windows. А `context.DeadlineExceeded` реализует `Timeout() bool`, поэтому проверка
  «таймаут ли это» через `errors.As` к интерфейсу находит и её.

> ✅ **Новое в Go 1.26: `errors.AsType`.** Дженерик-версия `errors.As` избавляет от отдельного
> объявления переменной и от паники при неверном типе указателя (ошибка ловится компилятором):
>
> ```go
> if he, ok := errors.AsType[*HTTPError](err); ok {
> 	fmt.Println(he.Code)
> }
> ```
>
> Курс объявляет `go 1.23`, поэтому в примерах и упражнениях используется классический `errors.As`.

## 10.8. Несколько ошибок: `errors.Join`

Иногда ошибок несколько сразу: валидация формы нашла три проблемы, при закрытии ресурсов упали два
из пяти. С Go 1.20 их можно объединить:

```go
package main

import (
	"errors"
	"fmt"
	"io/fs"
)

func main() {
	err := errors.Join(
		errors.New("name: empty"),
		fmt.Errorf("avatar: %w", fs.ErrNotExist),
		nil, // nil-ошибки отбрасываются
	)
	fmt.Println(err)
	fmt.Println("---")
	fmt.Println(errors.Is(err, fs.ErrNotExist)) // поиск идёт по всем веткам

	fmt.Println(errors.Join(nil, nil) == nil) // все nil — результат nil
}
```

Вывод:

```
name: empty
avatar: file does not exist
---
true
true
```

`errors.Join` возвращает ошибку с методом `Unwrap() []error` (не `error`!), а `errors.Is`/`errors.As`
обходят такое **дерево** в глубину. Текст — сообщения через перевод строки.

Несколько `%w` в одном `fmt.Errorf` (тоже Go 1.20+) дают такое же дерево:

```go
err := fmt.Errorf("sync failed: %w; rollback failed: %w", errSync, errRollback)
errors.Is(err, errSync)     // true
errors.Is(err, errRollback) // true
```

> ⚠️ **Частая ошибка.** `errors.Unwrap` для объединённой ошибки возвращает `nil`: он вызывает только
> `Unwrap() error`. Чтобы получить все вложенные ошибки, проверь интерфейс
> `interface{ Unwrap() []error }` (упражнение 10.4).

Разница между `errors.Join` и несколькими `%w` — только в тексте: `Join` склеивает сообщения через
`\n`, а `fmt.Errorf` форматирует по шаблону. Под капотом это разные типы (`*errors.joinError` и
`*fmt.wrapErrors`), но оба реализуют `Unwrap() []error`. Если `%w` в шаблоне ровно один, получается
`*fmt.wrapError` с обычным `Unwrap() error`.

Свой тип тоже может хранить несколько причин — достаточно метода `Unwrap() []error`:

```go
// ValidationErrors — все ошибки валидации формы разом.
type ValidationErrors []*FieldError

func (v ValidationErrors) Error() string { /* склеить сообщения */ }

// Unwrap открывает элементы для errors.Is/As (Go 1.20+).
func (v ValidationErrors) Unwrap() []error {
	errs := make([]error, len(v))
	for i, e := range v {
		errs[i] = e
	}
	return errs
}
```

Реализовать **оба** варианта `Unwrap` сразу тип не может: у типа не бывает двух методов с одним
именем. Обход дерева в `errors.Is`/`As` —
в глубину, слева направо: при `errors.As` найдётся первая подходящая ошибка в этом порядке.

Типичный практический случай — сохранить ошибку от `Close` вместе с основной:

```go
func writeFile(path string, data []byte) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		// Ошибка Close при записи важна: данные могли не дойти до диска.
		err = errors.Join(err, f.Close())
	}()
	_, err = f.Write(data)
	return err
}
```

## 10.9. Что выбрать: сводка

| Ситуация | Инструмент | Как проверять |
|---|---|---|
| Вызывающему достаточно текста | `errors.New`, `fmt.Errorf` с `%v` | никак (только лог) |
| Нужно отличать конкретный случай, данных не нужно | sentinel: `var ErrX = errors.New(...)` | `errors.Is(err, ErrX)` |
| Нужны данные об ошибке | свой тип `*XError` | `errors.As(err, &xe)` |
| Нужно проверить поведение (временная? таймаут?) | метод у типа ошибки | `errors.As` к интерфейсу |
| Добавить контекст, сохранив причину | `fmt.Errorf("...: %w", err)` | `Is`/`As` видят причину |
| Несколько ошибок разом | `errors.Join`, несколько `%w` | `Is`/`As` обходят дерево |

> ✅ **Best practice: «непрозрачные» ошибки.** Чаще всего вызывающему вообще не нужно знать, какая
> именно произошла ошибка, — достаточно факта и текста для лога. Начинай с простого
> `fmt.Errorf("...: %w", err)` и добавляй sentinel-ошибки и типы только тогда, когда у вызывающего
> появляется реальная необходимость принимать решение на их основе.

### Классы ошибок в больших сервисах

В крупных сервисах популярна схема «операция + класс + причина»: нижние слои знают, **что**
произошло, а верхний слой (HTTP-обработчик) по **классу** решает, какой статус вернуть, и не
показывает клиенту внутренние детали:

```go
type Kind int

const (
	KindOther Kind = iota
	KindNotFound
	KindInvalid
)

type Error struct {
	Op   string // "users.Get"
	Kind Kind
	Err  error
}

func (e *Error) Error() string { /* "users.Get: not found: ..." */ return e.Op }
func (e *Error) Unwrap() error { return e.Err }
```

Эту схему мы полностью реализуем в упражнении 10.8.

## 10.10. Ловушка typed nil error

Мы уже встречали её в главе 9, но для ошибок она настолько важна, что стоит повторить. Интерфейс
`error` равен `nil`, только если внутри нет ни типа, ни значения.

```go
package main

import "fmt"

type MyErr struct{ Msg string }

func (e *MyErr) Error() string { return e.Msg }

func check(ok bool) *MyErr { // возвращает КОНКРЕТНЫЙ тип
	if !ok {
		return &MyErr{"check failed"}
	}
	return nil
}

func run() error {
	err := check(true) // err имеет тип *MyErr и значение nil
	return err         // превращается в error(*MyErr(nil)) — НЕ nil!
}

func main() {
	if err := run(); err != nil {
		fmt.Printf("неожиданная ошибка: %T, %v\n", err, err == nil)
	}
}
```

Вывод:

```
неожиданная ошибка: *main.MyErr, false
```

Рецепты:

- Функции, которые могут завершиться ошибкой, объявляй с результатом `error`, а не `*MyErr`.
- Не храни ошибку в переменной конкретного типа, если её потом вернут как `error`.
- Если всё же приходится преобразовать конкретный указатель в `error`, проверяй явно:

```go
func asError(e *MyErr) error {
	if e == nil {
		return nil
	}
	return e
}
```

Упражнение 10.6 целиком посвящено этой ловушке.

## 10.11. `panic` и `recover`

### Что такое паника

`panic` — механизм для **непредвиденных**, неисправимых ситуаций: ошибок программиста и нарушенных
инвариантов. При панике:

1. Выполнение текущей функции прекращается.
2. Выполняются все отложенные (`defer`) вызовы этой функции, затем — вызывающей, и так далее вверх
   по стеку **текущей горутины**.
3. Если паника дошла до верха стека горутины, программа **целиком** завершается с кодом 2 и печатает
   в stderr значение паники и трассировку стека. По умолчанию (`GOTRACEBACK=single`) печатается
   стек только паникующей горутины; `GOTRACEBACK=all` покажет все пользовательские горутины,
   `system` — ещё и служебные горутины рантайма, `crash` — дополнительно аварийно завершит процесс
   (core dump на Unix).

Паники порождает и рантайм: выход за границы среза, разыменование nil-указателя, запись в nil-map,
деление целого на ноль, неудачное утверждение типа без comma-ok, закрытие закрытого канала.

```go
panic("unreachable: unknown state")         // строка
panic(fmt.Sprintf("bad index %d", i))       // форматированная строка
panic(err)                                  // ошибка
```

### Когда паника уместна

- **Ошибка программиста**, которую нельзя обработать осмысленно: недопустимое внутреннее состояние,
  «невозможная» ветка `switch`.
- **Инициализация при старте**, когда без ресурса программа бессмысленна. Отсюда соглашение о
  функциях `Must...`: `regexp.MustCompile`, `template.Must`. Они паникуют вместо возврата ошибки и
  предназначены для пакетных переменных:

```go
var emailRe = regexp.MustCompile(`^[^@\s]+@[^@\s]+$`) // опечатка в шаблоне — паника при старте
```

- **Нарушение контракта API**, которое вызывающий обязан был предотвратить: `sql.Register` с
  повторным именем драйвера, отрицательный аргумент у `strings.Repeat`.

Когда паника **не** уместна: всё, что может произойти в нормальной работе программы. Файл не найден,
сеть недоступна, пользователь ввёл мусор — это **ошибки**, их возвращают. Библиотека, которая
паникует на плохих входных данных, — плохая библиотека.

### Свои `Must`-функции и проверки инвариантов

`Must`-обёртку легко написать самому — с дженериками (глава 12) одна функция подходит для любого
конструктора вида `func(...) (T, error)`:

```go
// Must возвращает v или паникует, если err != nil.
// Только для инициализации при старте и для тестов!
func Must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

var (
	tmpl    = Must(template.New("page").Parse(pageHTML))
	baseURL = Must(url.Parse("https://api.example.com/v1/"))
)
```

Соглашение: функция с префиксом `Must` **обязана** паниковать при ошибке, и вызывают её с
аргументами, известными при написании программы (литералы, встроенные шаблоны). Если аргумент
приходит от пользователя или из файла — нужна обычная версия с `error`.

Второй законный случай — **проверка инварианта**, нарушение которого означает баг в твоём же коде:

```go
func (q *Queue) pop() item {
	if q.len == 0 {
		// Внешние методы проверяют пустоту раньше. Попасть сюда — ошибка программиста.
		panic("queue: pop from empty queue (internal invariant violated)")
	}
	// ...
}
```

Такая паника — громкий сигнал с трассировкой стека, указывающей прямо на ошибку. Тихо вернуть
нулевое значение было бы хуже: программа продолжит работу с испорченными данными.

### `recover`

`recover()` останавливает раскрутку паники и возвращает её значение. Работает **только** внутри
отложенной функции и только в той горутине, где произошла паника. Вне паники возвращает `nil`.

```go
package main

import "fmt"

// safeDivide превращает панику в ошибку. Результат err — именованный,
// чтобы отложенная функция могла его изменить.
func safeDivide(a, b int) (q int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered: %v", r)
		}
	}()
	return a / b, nil
}

func main() {
	fmt.Println(safeDivide(10, 2))
	fmt.Println(safeDivide(1, 0))
	fmt.Println("программа продолжает работу")
}
```

Вывод:

```
5 <nil>
0 recovered: runtime error: integer divide by zero
программа продолжает работу
```

Почему результат должен быть **именованным**? К моменту выполнения отложенной функции оператор
`return` уже не выполнится (функция прервана паникой), и единственный способ задать возвращаемое
значение — присвоить именованному результату.

> 🔍 **Под капотом.** Каждый `defer` регистрирует запись в списке отложенных вызовов горутины (в
> современных версиях Go в простых случаях — без аллокаций, «open-coded defers»). `panic` создаёт
> запись `_panic` и начинает вызывать отложенные функции. Если одна из них вызывает `recover()`,
> рантайм помечает панику как восстановленную, и после завершения этой отложенной функции
> выполнение продолжается так, будто **функция, содержащая defer, вернулась** обычным образом — с
> текущими значениями именованных результатов.
>
> С Go 1.21 `panic(nil)` превращается в панику со значением `*runtime.PanicNilError`, так что
> `recover()` больше не может вернуть `nil` для реальной паники.

### Паника в горутинах и серверах

Ключевое правило: **паника в любой горутине без recover роняет весь процесс**. `recover` в `main`
не поймает панику из горутины, запущенной в `main`, — у каждой горутины свой стек.

```go
func main() {
	defer func() { recover() }() // НЕ поможет
	go func() {
		panic("boom") // процесс завершится
	}()
	time.Sleep(time.Second)
}
```

Поэтому в долгоживущих программах, которые запускают горутины для обработки внешних запросов,
защита ставится **внутри каждой горутины**:

```go
// Go запускает f в горутине и не даёт её панике уронить процесс.
func Go(log *slog.Logger, f func()) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Error("panic in goroutine", "panic", r, "stack", string(debug.Stack()))
			}
		}()
		f()
	}()
}
```

Пакет `net/http` делает это сам: паника в обработчике запроса восстанавливается, логируется, а
соединение закрывается (в HTTP/2 — сбрасывается поток запроса) — сервер продолжает обслуживать других клиентов. Многие фреймворки добавляют
middleware `Recover`, который вместо обрыва соединения отвечает `500 Internal Server Error`
(в упражнении 9.7 ты уже написал такой).

> ✅ **Best practice.** Восстанавливайся после паники только на **границах**: обработчик запроса,
> воркер очереди, плагин. Не используй `panic`/`recover` как замену возврату ошибок внутри своего
> кода — это затрудняет чтение и ломает ожидания других программистов. Исключение — глубоко
> рекурсивный код: кодировщик `encoding/json` и исполнитель шаблонов `text/template` внутри
> паникуют своим приватным типом и на границе публичного API превращают его в обычную ошибку.

> ⚠️ **Частая ошибка: recover не в отложенной функции напрямую.**
>
> ```go
> defer helper() // где func helper() { recover() } — РАБОТАЕТ: helper вызвана отложенно
>
> defer func() {
> 	helper() // НЕ работает: recover вызван не отложенной функцией, а функцией, которую она вызвала
> }()
> ```
>
> `recover` останавливает панику, только если вызван **непосредственно** отложенной функцией.

## 10.12. Как добавлять контекст правильно

Несколько практических правил, которые отличают читаемые ошибки от шума.

**1. Каждый уровень добавляет только своё.** Функция не должна повторять в сообщении то, что уже
сказала вызванная функция. `os.Open` уже включает путь в ошибку (`open /etc/x: no such file or
directory`), поэтому дописывать путь второй раз не нужно:

```go
f, err := os.Open(path)
if err != nil {
	return fmt.Errorf("load config: %w", err) // а не fmt.Errorf("open %s: %w", path, err)
}
```

**2. Описывай операцию, а не факт ошибки.** `read header: unexpected EOF` лучше, чем
`error reading header: unexpected EOF`.

**3. Добавляй идентификаторы.** `get user 42: not found`, а не `get user: not found`.

**4. Не теряй ошибку.** `return errors.New("db error")` вместо `return fmt.Errorf("db: %w", err)` —
это стирание улик.

**5. Не логируй и не возвращай одновременно** (см. 10.2).

Вот как выглядит ошибка, прошедшая через несколько уровней, сделанных по этим правилам:

```
handle GET /users/42: get user 42: query users: dial tcp 10.0.0.5:5432: connect: connection refused
```

Без единой трассировки стека понятно, что случилось и где.

> ✅ **Идиома: стек вызовов не нужен.** В Go не принято прикладывать к ошибкам стек вызовов (как
> делают исключения в Java). Хорошо составленная цепочка контекста короче, читается человеком и
> несёт **смысл** операций, а не номера строк. Если стек действительно нужен (паника, отладка),
> есть `runtime/debug.Stack()`.

## 10.13. Ошибки при закрытии ресурсов: `defer` и `Close`

`defer f.Close()` — одна из первых идиом, которую узнаёт гофер. Но у `Close` есть результат
`error`, и `defer f.Close()` его **молча выбрасывает**. Насколько это опасно, зависит от того, что
делали с ресурсом:

- **Чтение** (файл открыт `os.Open`, тело HTTP-ответа): ошибка `Close` почти никогда не значит
  ничего важного — данные уже получены. `defer f.Close()` допустим.
- **Запись** (`os.Create`, сетевой поток, `gzip.Writer`, `bufio.Writer` поверх файла): ОС и
  библиотеки буферизуют данные, и **настоящая** ошибка записи («диск заполнен», «квота превышена»,
  обрыв NFS) может проявиться только при `Close` (или `Flush`). Потерять её — значит сообщить
  пользователю «сохранено», когда данные не сохранены.

```go
package main

import (
	"errors"
	"fmt"
	"io"
)

// flakyWriter имитирует файл, у которого запись «проходит», а Close
// возвращает ошибку (например, диск заполнен при сбросе буферов).
type flakyWriter struct {
	writeErr, closeErr error
}

func (w *flakyWriter) Write(p []byte) (int, error) {
	if w.writeErr != nil {
		return 0, w.writeErr
	}
	return len(p), nil
}

func (w *flakyWriter) Close() error { return w.closeErr }

// saveLossy — ПЛОХО: ошибка Close молча теряется.
func saveLossy(w io.WriteCloser, data []byte) error {
	defer w.Close()
	_, err := w.Write(data)
	return err
}

// save — ХОРОШО: ошибка Close попадает в результат, но не затирает
// более раннюю (и более важную) ошибку Write.
func save(w io.WriteCloser, data []byte) (err error) {
	defer func() {
		if cerr := w.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("close: %w", cerr)
		}
	}()
	if _, err := w.Write(data); err != nil {
		return fmt.Errorf("write: %w", err)
	}
	return nil
}

func main() {
	errDiskFull := errors.New("no space left on device")
	errIO := errors.New("i/o error")

	fmt.Println("lossy:", saveLossy(&flakyWriter{closeErr: errDiskFull}, []byte("x")))
	fmt.Println("save: ", save(&flakyWriter{closeErr: errDiskFull}, []byte("x")))
	fmt.Println("save: ", save(&flakyWriter{writeErr: errIO, closeErr: errDiskFull}, []byte("x")))
	fmt.Println("save: ", save(&flakyWriter{}, []byte("x")))
}
```

Вывод:

```
lossy: <nil>
save:  close: no space left on device
save:  write: i/o error
save:  <nil>
```

Разбор ключевых моментов:

- Результат `err` — **именованный**: только так отложенная функция может изменить то, что вернёт
  `save` (тот же механизм, что у `recover` в 10.11).
- `return fmt.Errorf("write: %w", err)` сначала присваивает значение именованному `err`, а потом
  выполняется `defer` — поэтому отложенная функция видит ошибку записи.
- Условие `err == nil` отдаёт приоритет **первой** ошибке. Альтернатива — сохранить обе через
  `err = errors.Join(err, cerr)` (как в `writeFile` из 10.8); выбор зависит от того, нужна ли
  вызывающему вторая ошибка.

Ещё несколько правил работы с `Close`:

- **Закрывай только после успешного открытия**: `defer f.Close()` ставят сразу после проверки
  `err` от `os.Open`, а не до неё (иначе `f == nil`).
- **Повторный `Close`** у `*os.File` безопасен, но возвращает ошибку `file already closed`
  (`os.ErrClosed`). Поэтому распространён приём «`defer f.Close()` на случай раннего выхода +
  явный `return f.Close()` в конце успешного пути»: ошибка повторного закрытия в `defer`
  игнорируется, а важная ошибка первого закрытия возвращается.
- **Close ≠ данные на диске.** `Close` гарантирует, что данные переданы ОС, но не что они пережили
  сбой питания. Для критичных данных (базы, журналы) перед `Close` вызывают `f.Sync()`, а файл
  пишут во временный и переименовывают (`os.Rename`) — атомарная замена.
- Для `bufio.Writer` сначала `Flush()` (и проверить ошибку!), потом `Close` нижнего файла.

## 10.14. Обработай ошибку один раз: логирование, `log.Fatal` и `os.Exit`

### Не логируй и не возвращай одновременно

Это правило из 10.2 нарушают чаще всего, поэтому разберём на примере:

```go
// ПЛОХО: каждый уровень и логирует, и возвращает.
func loadUser(id int) (User, error) {
	u, err := db.Get(id)
	if err != nil {
		log.Printf("db get failed: %v", err) // запись в лог №1
		return User{}, err
	}
	return u, nil
}

func handleProfile(w http.ResponseWriter, r *http.Request) {
	u, err := loadUser(42)
	if err != nil {
		log.Printf("load user failed: %v", err) // запись в лог №2 — та же проблема
		http.Error(w, "internal error", 500)
		return
	}
	// ...
}
```

В логе — две записи об одном событии без связи между ними, и чем глубже стек, тем больше дублей.
Правильно: **нижние уровни добавляют контекст и возвращают, верхний уровень (граница: обработчик
запроса, `main`, воркер) решает, что делать, — и логирует один раз**:

```go
// ХОРОШО.
func loadUser(id int) (User, error) {
	u, err := db.Get(id)
	if err != nil {
		return User{}, fmt.Errorf("load user %d: %w", id, err)
	}
	return u, nil
}

func handleProfile(w http.ResponseWriter, r *http.Request) {
	u, err := loadUser(42)
	if err != nil {
		slog.Error("profile", "err", err) // одна запись с полной цепочкой контекста
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	// ...
}
```

«Обработать» — это любое **решение** об ошибке: залогировать и продолжить, вернуть значение по
умолчанию, повторить попытку, перевести в HTTP-статус. Если ты ошибку обработал, дальше её не
передавай; если передаёшь — не обрабатывай.

### `log.Fatal` и `os.Exit`: только в `main`

`log.Fatal(...)` = `log.Print(...)` + `os.Exit(1)`. А `os.Exit` завершает процесс **немедленно**:
отложенные функции **не выполняются**, буферы не сбрасываются, временные файлы не удаляются.

```go
package main

import (
	"fmt"
	"log"
)

func main() {
	defer fmt.Println("defer: закрываем ресурсы") // НЕ выполнится
	log.SetFlags(0)
	log.Fatal("config not found")
}
```

Вывод (в stderr, код завершения 1):

```
config not found
```

Отсюда правила:

- **Библиотечный код никогда не вызывает `log.Fatal`, `os.Exit` и `panic` для обычных ошибок** —
  он возвращает `error`. Решать, завершать ли процесс, может только владелец процесса — `main`.
- Даже в `main` удобнее вынести логику в функцию `run() error`: в ней работают все `defer`, её
  можно тестировать, а `os.Exit` остаётся ровно в одном месте:

```go
func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	cfg, err := loadConfig(args)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	db, err := openDB(cfg.DSN)
	if err != nil {
		return err
	}
	defer db.Close() // выполнится при любом выходе из run
	return serve(cfg, db)
}
```

- `log.Panic` — это `log.Print` + `panic`: отложенные функции выполнятся, и панику можно
  перехватить. В обычном коде он нужен редко.

## 10.15. Ошибки отмены: `context.Canceled` и `context.DeadlineExceeded`

Подробно контекст разбирается в главе 15, но его ошибки встречаются повсюду, поэтому стоит знать их
уже сейчас. Когда контекст отменён, `ctx.Err()` возвращает одну из двух sentinel-ошибок:

- `context.Canceled` (`"context canceled"`) — кто-то вызвал `cancel()`: клиент закрыл соединение,
  сервер останавливается, соседняя горутина в `errgroup` упала;
- `context.DeadlineExceeded` (`"context deadline exceeded"`) — истёк таймаут или дедлайн. Эта ошибка
  ещё и реализует `Timeout() bool` (возвращает `true`), поэтому её находят общие проверки «это
  таймаут?».

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// slowOp имитирует долгую операцию, уважающую контекст.
func slowOp(ctx context.Context) error {
	select {
	case <-time.After(time.Second):
		return nil
	case <-ctx.Done():
		return fmt.Errorf("slow op: %w", ctx.Err())
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	err := slowOp(ctx)
	fmt.Println(err)
	fmt.Println(errors.Is(err, context.DeadlineExceeded))
	var te interface{ Timeout() bool }
	fmt.Println(errors.As(err, &te) && te.Timeout())

	ctx2, cancel2 := context.WithCancelCause(context.Background())
	cancel2(errors.New("server shutdown"))
	err = slowOp(ctx2)
	fmt.Println(err)
	fmt.Println(errors.Is(err, context.Canceled), context.Cause(ctx2))
}
```

Вывод:

```
slow op: context deadline exceeded
true
true
slow op: context canceled
true server shutdown
```

Практические правила:

- Проверяй через `errors.Is(err, context.Canceled)`, а не `==`: по пути ошибку почти всегда
  обернут (`net/http`-клиент, драйверы БД).
- **Отмена — часто не ошибка.** Если клиент ушёл, не дождавшись ответа, писать в лог `ERROR` и
  поднимать алерт бессмысленно. Типичный обработчик отличает этот случай и логирует его на уровне
  `Debug`/`Info` (или не логирует вовсе).
- Причину отмены с Go 1.20 можно передать явно: `context.WithCancelCause` и `context.Cause(ctx)`;
  `ctx.Err()` при этом по-прежнему возвращает `context.Canceled` — для совместимости. С Go 1.21 есть
  ещё `context.WithTimeoutCause` и `context.WithDeadlineCause`.
- Если твоя функция получила `ctx` и прервалась из-за отмены, **оборачивай** `ctx.Err()` через `%w`,
  чтобы вызывающий мог распознать отмену.

## Итоги

- Ошибка в Go — обычное значение интерфейсного типа `error`; функции возвращают её последним
  результатом, вызывающий явно проверяет `if err != nil`.
- Счастливый путь — по левому краю, ошибки обрабатываются сразу ранним `return`. Ошибку
  обрабатывают ровно один раз: либо обработать, либо вернуть с контекстом.
- `fmt.Errorf("контекст: %w", err)` добавляет контекст и сохраняет цепочку; `%v` — только текст.
- `errors.Is` сравнивает со значением в любом месте цепочки, `errors.As` ищет ошибку нужного типа
  (или реализующую интерфейс) и извлекает её.
- Sentinel-ошибки — для различимых случаев без данных; собственные типы — когда нужны данные;
  чаще всего достаточно непрозрачной ошибки с контекстом.
- `errors.Join` и несколько `%w` объединяют ошибки в дерево; `Is`/`As` обходят его целиком.
- Функция, возвращающая `error`, в успешном случае возвращает литерал `nil` — иначе typed nil.
- `panic` — для ошибок программиста и невозможных состояний; `recover` работает только в
  отложенной функции и только в своей горутине. Защищай горутины-обработчики на границах.
- Свои методы `Is(error) bool` и `As(any) bool` позволяют сравнивать ошибки по части полей,
  относить их к классам и «притворяться» другим типом; они должны быть поверхностными.
- Ошибку `Close` у записываемых ресурсов не выбрасывают: именованный результат + `defer` с
  проверкой (`if cerr != nil && err == nil`) или `errors.Join`.
- `log.Fatal`/`os.Exit` не выполняют `defer` — только в `main` (лучше — `run() error`).
  Отмену контекста распознают через `errors.Is(err, context.Canceled)` и часто не считают ошибкой.

## Вопросы для самопроверки

1. Чем `fmt.Errorf("x: %w", err)` отличается от `fmt.Errorf("x: %v", err)`?

<details><summary>Ответ</summary>

Текст одинаковый. С `%w` результат хранит исходную ошибку и имеет метод `Unwrap() error`, поэтому
`errors.Is`/`errors.As` могут найти её в цепочке. С `%v` получается новая ошибка только с текстом —
связь с исходной потеряна.

</details>

2. Почему `errors.New("x") == errors.New("x")` даёт `false`?

<details><summary>Ответ</summary>

`errors.New` возвращает указатель на новую структуру `errorString`, а интерфейсы сравниваются по
динамическому типу и значению — то есть по указателям. Два разных указателя не равны, даже если
текст совпадает. Это защищает от случайного совпадения ошибок из разных пакетов.

</details>

3. Почему для проверки sentinel-ошибки лучше `errors.Is(err, ErrX)`, а не `err == ErrX`?

<details><summary>Ответ</summary>

Если где-то по пути к ошибке добавили контекст через `%w`, `err` — уже обёртка, и `==` вернёт
`false`. `errors.Is` проходит всю цепочку (и деревья из `errors.Join`).

</details>

4. Что передают вторым аргументом в `errors.As` и что будет, если передать не то?

<details><summary>Ответ</summary>

Указатель на переменную типа, который ищем (обычно `&ve`, где `var ve *MyErr`), либо указатель на
переменную интерфейсного типа. Если передать не указатель (или nil), `errors.As` паникует;
`go vet` предупреждает о таких вызовах.

</details>

5. Когда использовать sentinel-ошибку, а когда собственный тип ошибки?

<details><summary>Ответ</summary>

Sentinel — когда вызывающему нужно лишь отличить конкретный случай (`ErrNotFound`, `io.EOF`), данных
не требуется. Собственный тип — когда нужны подробности (поле, код, время повтора). Если же
вызывающему не нужно принимать решения, достаточно непрозрачной ошибки с контекстом.

</details>

6. Что вернёт `errors.Join(nil, nil)`? А `errors.Unwrap(errors.Join(e1, e2))`?

<details><summary>Ответ</summary>

`errors.Join(nil, nil)` — `nil`. `errors.Unwrap` вернёт `nil`, потому что объединённая ошибка
реализует `Unwrap() []error`, а не `Unwrap() error`. Вложенные ошибки достают через утверждение к
`interface{ Unwrap() []error }`; `errors.Is`/`errors.As` обходят дерево сами.

</details>

7. Почему функция ниже при успехе возвращает не-nil ошибку? Как исправить?

```go
func save() error {
	var err *SaveError
	if failed() {
		err = &SaveError{}
	}
	return err
}
```

<details><summary>Ответ</summary>

`err` — переменная конкретного типа `*SaveError`. При возврате она превращается в интерфейс `error`
с типом `*SaveError` и значением nil, а такой интерфейс не равен nil. Исправление: возвращать литерал
`nil` в успешной ветке (`if failed() { return &SaveError{} }; return nil`) или объявить
`var err error`.

</details>

8. Почему `recover` в `main` не ловит панику из горутины, запущенной в `main`?

<details><summary>Ответ</summary>

Паника раскручивает стек только своей горутины, и `recover` работает только в отложенной функции той
же горутины. У новой горутины свой стек, и если в нём нет `defer` с `recover`, паника завершит весь
процесс.

</details>

9. Зачем при восстановлении после паники нужен именованный результат функции?

<details><summary>Ответ</summary>

Обычный `return` после паники не выполняется. Отложенная функция может повлиять на то, что вернёт
функция, только присвоив значение именованному результату (например, `err = fmt.Errorf(...)`).

</details>

10. В каких случаях паника — правильный выбор?

<details><summary>Ответ</summary>

Ошибки программиста и нарушенные инварианты («невозможная» ветка), инициализация при старте, без
которой программа бессмысленна (`Must`-функции для пакетных переменных), грубое нарушение контракта
API. Всё, что может случиться при нормальной работе (нет файла, плохой ввод, сеть), — это ошибки,
а не паники.

</details>

11. Как проверить, что ошибка где-то в цепочке «временная», не зная её конкретного типа?

<details><summary>Ответ</summary>

Через `errors.As` к интерфейсу: `var t interface{ Temporary() bool }; if errors.As(err, &t) &&
t.Temporary() { ... }`. Найдётся любая ошибка в цепочке, реализующая метод.

</details>

12. Что не так с сообщением `fmt.Errorf("Failed to open file %s: %w.", path, err)`?

<details><summary>Ответ</summary>

Заглавная буква и точка в конце (ошибки склеиваются в цепочки), лишнее «Failed to», и, скорее всего,
дублирование пути — `os.Open` уже включает путь в свою ошибку. Лучше: `fmt.Errorf("load avatar:
%w", err)`.

</details>

13. Как сделать, чтобы `errors.Is(err, &HTTPError{Code: 404})` было истинным для любой ошибки 404,
независимо от остальных полей?

<details><summary>Ответ</summary>

Определить у `*HTTPError` метод `Is(target error) bool`, который утверждает `target` к `*HTTPError`
и сравнивает только `Code`. `errors.Is` вызывает метод `Is` у каждого элемента цепочки. Метод должен
быть поверхностным (не обходить цепочку сам) и возвращать `false` для чужих типов.

</details>

14. Что не так с `defer f.Close()` для файла, открытого через `os.Create`, и как это исправить?

<details><summary>Ответ</summary>

Ошибка `Close` выбрасывается, а для записываемого файла именно она может сообщить, что данные не
сохранены (диск заполнен, сбой сброса буферов). Исправление — именованный результат и отложенная
функция: `defer func() { if cerr := f.Close(); cerr != nil && err == nil { err = cerr } }()` (или
`err = errors.Join(err, f.Close())`). Для файлов, открытых только на чтение, `defer f.Close()`
обычно допустим.

</details>

15. Почему вызов `log.Fatal` в библиотечной функции — плохая идея?

<details><summary>Ответ</summary>

`log.Fatal` вызывает `os.Exit(1)`: процесс завершается немедленно, отложенные функции не
выполняются (ресурсы не закрываются, буферы не сбрасываются), а вызывающий код лишён возможности
обработать ошибку. Решение о завершении процесса принадлежит `main`; библиотека должна вернуть
`error`.

</details>

16. Функция и логирует ошибку, и возвращает её наверх. Чем это плохо?

<details><summary>Ответ</summary>

Каждый уровень стека добавит свою запись об одной и той же проблеме: лог засоряется дублями без
связи между ними. Ошибку нужно обработать ровно один раз: нижние уровни добавляют контекст через
`%w` и возвращают, а граница (обработчик запроса, `main`, воркер) логирует один раз и принимает
решение.

</details>

17. Как отличить отмену запроса клиентом от настоящей ошибки и почему это важно?

<details><summary>Ответ</summary>

`errors.Is(err, context.Canceled)` (для таймаута — `context.DeadlineExceeded`). Отмена клиентом —
нормальная ситуация, а не сбой сервиса: её не стоит логировать как `ERROR` и поднимать по ней
алерты. Сравнивать через `==` нельзя — ошибку обычно оборачивают по пути.

</details>

18. Чем `fmt.Errorf("a: %w, b: %w", e1, e2)` отличается от `errors.Join(e1, e2)`?

<details><summary>Ответ</summary>

Обе ошибки реализуют `Unwrap() []error`, и `errors.Is`/`errors.As` найдут в них и `e1`, и `e2`.
Разница — в тексте: `fmt.Errorf` форматирует по шаблону, `errors.Join` склеивает сообщения через
перевод строки (и отбрасывает nil-аргументы).

</details>

## Упражнения

- **10.1 Sentinel-ошибки** ⭐ — `exercises/ch10/ex01_sentinel` — `go test ./exercises/ch10/ex01_sentinel`
- **10.2 Оборачивание ошибок** ⭐ — `exercises/ch10/ex02_wrap` — `go test ./exercises/ch10/ex02_wrap`
- **10.3 Собственный тип ошибки (валидация)** ⭐⭐ — `exercises/ch10/ex03_validation` — `go test ./exercises/ch10/ex03_validation`
- **10.4 Несколько ошибок сразу (errors.Join)** ⭐⭐ — `exercises/ch10/ex04_multierror` — `go test ./exercises/ch10/ex04_multierror`
- **10.5 panic и recover (SafeCall, SafeGo)** ⭐⭐ — `exercises/ch10/ex05_safecall` — `go test ./exercises/ch10/ex05_safecall`
- **10.6 Ловушка typed nil** ⭐⭐ — `exercises/ch10/ex06_typednil` — `go test ./exercises/ch10/ex06_typednil`
- **10.7 Повтор временных ошибок (retry)** ⭐⭐⭐ — `exercises/ch10/ex07_retry` — `go test ./exercises/ch10/ex07_retry`
- **10.8 Классы ошибок и HTTP-статусы** ⭐⭐⭐ — `exercises/ch10/ex08_errkinds` — `go test ./exercises/ch10/ex08_errkinds`
- **10.9 Свой метод Is и ошибки Close** ⭐⭐ — `exercises/ch10/ex09_customis` — `go test ./exercises/ch10/ex09_customis`

Эталонные решения — в `solutions/ch10/`.
