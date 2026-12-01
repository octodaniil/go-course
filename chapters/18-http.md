# Глава 18. HTTP и веб-сервисы на `net/http`

Go создавался в Google для написания сетевых сервисов, и это чувствуется: пакет `net/http` из
стандартной библиотеки — это полноценный production-ready HTTP-сервер и клиент с поддержкой HTTP/1.1,
HTTP/2 и TLS. Многие реальные сервисы на Go написаны вообще без веб-фреймворков, и начиная с Go 1.22,
где маршрутизатор научился понимать методы и параметры пути, причин тянуть фреймворк стало ещё меньше.

В этой главе мы разберём, как устроен HTTP-сервер в Go, напишем JSON API, middleware, научимся
правильно запускать и останавливать сервер, ходить в чужие API клиентом и — что не менее важно —
тестировать всё это без единого настоящего сетевого запроса.

## Что ты узнаешь

- Как устроены `http.Handler`, `http.HandlerFunc` и `http.ServeMux` и почему всё в `net/http`
  крутится вокруг одного интерфейса с одним методом.
- Как работают маршруты Go 1.22: `"GET /items/{id}"`, `r.PathValue`, приоритеты шаблонов.
- Как безопасно читать запрос (query, заголовки, JSON-тело с лимитом размера) и формировать ответ
  (статусы, заголовки, JSON-хелперы).
- Как писать middleware: логирование, восстановление после паники, авторизация, цепочки.
- Почему `http.ListenAndServe` нельзя использовать в продакшене как есть: таймауты и graceful
  shutdown.
- Как правильно пользоваться HTTP-клиентом: таймауты, контекст, закрытие тела, переиспользование
  соединений.
- Как тестировать хендлеры и клиентов через `net/http/httptest`.
- Основы REST-дизайна, валидации и структуры небольшого сервиса.
- Как работать с заголовками, cookies и CORS, раздавать статику (`http.FileServer`, `embed`),
  рендерить HTML через `html/template` и принимать загрузку файлов (`multipart/form-data`).
- Как настроить `http.Transport` (пул соединений), повторять запросы с телом и делать ретраи.
- Как включить HTTPS и HTTP/2 (`ListenAndServeTLS`) и что входит в базовый чек-лист безопасности.

---

## 18.1. Первый сервер

```go
package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Привет, %s!\n", r.URL.Query().Get("name"))
	})
	log.Println("слушаю :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
```

```
$ curl 'localhost:8080/hello?name=Gopher'
Привет, Gopher!
```

Десять строк — и у нас работающий HTTP-сервер, который обрабатывает запросы конкурентно, поддерживает
keep-alive и корректно разбирает HTTP. Но за этой простотой скрывается несколько решений, которые
в продакшене придётся поменять: глобальный маршрутизатор (`nil` во втором аргументе), отсутствие
таймаутов и `log.Fatal`, который убивает процесс, не дав завершить текущие запросы. Разберёмся по
порядку.

---

## 18.2. Handler, HandlerFunc, ServeMux

### Один интерфейс, чтобы править всеми

Весь HTTP-сервер Go построен вокруг интерфейса:

```go
type Handler interface {
	ServeHTTP(ResponseWriter, *Request)
}
```

Любой тип с методом `ServeHTTP` — обработчик HTTP-запросов. Сервер получает запрос, разбирает его
в `*http.Request` и вызывает `ServeHTTP` у своего корневого обработчика. Всё остальное —
маршрутизация, middleware, раздача файлов — это просто разные реализации `Handler`, вложенные друг
в друга.

```go
// Обработчик — структура со своим состоянием.
type counter struct {
	mu sync.Mutex
	n  int
}

func (c *counter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	c.mu.Lock()
	c.n++
	n := c.n
	c.mu.Unlock()
	fmt.Fprintf(w, "запрос №%d\n", n)
}

// http.Handle("/count", &counter{})
```

### `HandlerFunc`: функция как обработчик

Заводить тип ради каждого обработчика неудобно, поэтому есть адаптер:

```go
type HandlerFunc func(ResponseWriter, *Request)

func (f HandlerFunc) ServeHTTP(w ResponseWriter, r *Request) {
	f(w, r)
}
```

> 🔍 **Под капотом: метод у функционального типа**
>
> `HandlerFunc` — это **тип-функция с методом**. Конвертация `http.HandlerFunc(myFunc)` ничего не
> вызывает и не выделяет: она лишь говорит компилятору «считай эту функцию значением типа
> `HandlerFunc`», а у этого типа есть метод `ServeHTTP`, который вызывает саму функцию. Так любая
> функция с подходящей сигнатурой превращается в `Handler`. Этот трюк — одна из самых изящных идиом
> Go, и он постоянно встречается в middleware.

`http.HandleFunc(pattern, f)` и `mux.HandleFunc(pattern, f)` делают эту конвертацию за тебя.

### `ResponseWriter`: как формируется ответ

```go
type ResponseWriter interface {
	Header() http.Header        // заголовки ответа (map[string][]string)
	WriteHeader(statusCode int) // отправить строку статуса и заголовки
	Write([]byte) (int, error)  // записать тело
}
```

Порядок важен, потому что HTTP — потоковый протокол: сначала уходит статус, потом заголовки, потом
тело.

1. Установи заголовки: `w.Header().Set("Content-Type", "application/json")`.
2. Вызови `w.WriteHeader(code)`, если статус не 200.
3. Пиши тело через `w.Write` (или `fmt.Fprintf(w, ...)`, `json.NewEncoder(w).Encode(...)`).

Если первым вызван `Write`, сервер неявно делает `WriteHeader(http.StatusOK)`. После этого менять
статус и заголовки **поздно**: они уже ушли клиенту (или сидят в буфере, готовые уйти). Повторный
`WriteHeader` игнорируется, а сервер пишет в лог предупреждение вида
`http: superfluous response.WriteHeader call from main.handler (main.go:42)`. Изменения
`w.Header()` после отправки заголовков тоже молча игнорируются (исключение — трейлеры).

> ⚠️ **Частая ошибка: заголовки после тела, статус после `Write`**
>
> ```go
> // Плохо
> w.Write([]byte(`{"ok":true}`))
> w.Header().Set("Content-Type", "application/json") // проигнорировано
> w.WriteHeader(http.StatusCreated)                  // в лог: "superfluous response.WriteHeader call"
>
> // Хорошо
> w.Header().Set("Content-Type", "application/json")
> w.WriteHeader(http.StatusCreated)
> w.Write([]byte(`{"ok":true}`))
> ```

Если `Content-Type` не задан, сервер попытается угадать его по первым 512 байтам тела
(`http.DetectContentType`) — для JSON он угадает `text/plain; charset=utf-8`. Поэтому для API
`Content-Type` всегда выставляют явно.

### `ServeMux`: маршрутизатор

`http.ServeMux` — это тоже `Handler`: он смотрит на путь (и метод) запроса и передаёт запрос
зарегистрированному обработчику.

```go
mux := http.NewServeMux()
mux.HandleFunc("GET /hello", helloHandler)
mux.Handle("/count", &counter{})
http.ListenAndServe(":8080", mux) // mux — корневой обработчик сервера
```

Когда во втором аргументе `ListenAndServe` передают `nil`, используется глобальный
`http.DefaultServeMux`, а `http.HandleFunc` регистрирует обработчики именно в нём.

> ⚠️ **Частая ошибка: глобальный `DefaultServeMux`**
>
> Любой импортированный пакет может зарегистрировать обработчик в `DefaultServeMux`. Самый известный
> пример — `import _ "net/http/pprof"`, который добавляет `/debug/pprof/` с профилированием. Если
> твой публичный сервер слушает с `nil`-обработчиком, эти эндпоинты окажутся доступны из интернета.
> Создавай собственный `http.NewServeMux()` и передавай его явно.

> 🔍 **Под капотом: каждый запрос — в своей горутине**
>
> `http.Server` в цикле принимает TCP-соединения (`Accept`) и для каждого запускает горутину.
> Горутина читает запросы из соединения (их может быть много благодаря keep-alive) и вызывает
> `ServeHTTP`. Для HTTP/2 внутри одного соединения запросы обрабатываются в отдельных горутинах
> параллельно. Следствие: **обработчики вызываются конкурентно**, и любое общее состояние (map,
> счётчики, кэши) надо защищать мьютексом или использовать атомики. Горутины дёшевы, так что модель
> «горутина на запрос» прекрасно масштабируется на десятки тысяч одновременных соединений.

---

## 18.3. Маршрутизация в Go 1.22+

До Go 1.22 `ServeMux` умел только сопоставлять префиксы путей, и для `GET /items/{id}` приходилось
либо подключать сторонний роутер, либо разбирать `r.URL.Path` вручную. Теперь шаблоны умеют
гораздо больше.

### Синтаксис шаблона

```
[МЕТОД ][ХОСТ]/путь
```

```go
mux := http.NewServeMux()

mux.HandleFunc("GET /items", listItems)           // только GET (и HEAD) на /items
mux.HandleFunc("POST /items", createItem)         // POST на тот же путь — другой обработчик
mux.HandleFunc("GET /items/{id}", getItem)        // {id} — один сегмент пути
mux.HandleFunc("DELETE /items/{id}", deleteItem)
mux.HandleFunc("GET /files/{path...}", serveFile) // {path...} — весь остаток пути
mux.HandleFunc("GET /{$}", index)                 // ровно "/", а не «всё, что начинается с /»
mux.HandleFunc("api.example.com/", apiRoot)       // только для этого Host
```

Значение параметра получают через `r.PathValue`:

```go
func getItem(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id") // "42" для /items/42; уже раскодировано из %XX
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "id должен быть числом", http.StatusBadRequest)
		return
	}
	fmt.Fprintf(w, "товар %d\n", id)
}
```

Полный пример — запускаемый сервер с несколькими маршрутами:

```go
package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "главная")
	})
	mux.HandleFunc("GET /users/{id}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "пользователь %s\n", r.PathValue("id"))
	})
	mux.HandleFunc("GET /users/{id}/posts/{post}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "пост %s пользователя %s\n", r.PathValue("post"), r.PathValue("id"))
	})
	mux.HandleFunc("GET /static/{file...}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "файл %q\n", r.PathValue("file"))
	})
	log.Fatal(http.ListenAndServe("localhost:8080", mux))
}
```

```
$ curl localhost:8080/
главная
$ curl localhost:8080/users/7/posts/12
пост 12 пользователя 7
$ curl localhost:8080/static/css/site.css
файл "css/site.css"
$ curl -i -X POST localhost:8080/users/7
HTTP/1.1 405 Method Not Allowed
Allow: GET, HEAD
...
$ curl -i localhost:8080/nope
HTTP/1.1 404 Not Found
```

Обрати внимание на автоматическое поведение:

- Шаблон с `GET` обслуживает и `HEAD` (тело ответа на `HEAD` сервер отбросит сам, а
  `Content-Length` посчитает по тому, что записал обработчик).
- Если путь совпал, но метод нет, `ServeMux` сам отвечает **405 Method Not Allowed** и ставит
  заголовок `Allow` со списком разрешённых методов (через запятую, по алфавиту; если для пути
  зарегистрированы `GET` и `DELETE` — `Allow: DELETE, GET, HEAD`). Писать `if r.Method != ...`
  в каждом обработчике больше не нужно.
- Если не совпало ничего — 404.
- Шаблон без метода (`"/items"`) совпадает с **любым** методом.
- С Go 1.23 `r.Pattern` содержит шаблон, который сработал (`"GET /users/{id}"`), — удобно
  в middleware для метрик и логов: в отличие от `r.URL.Path`, у него ограниченное число значений.

Поведение старого (до 1.22) маршрутизатора включается настройкой `GODEBUG=httpmuxgo121=1`, а
также автоматически для модулей с `go 1.21` и ниже в `go.mod`: тогда метод и `{...}` в шаблонах
не распознаются.

### Слеш в конце и приоритеты

Правила сопоставления:

- Шаблон **без** слеша в конце (`/items`) совпадает только с точным путём.
- Шаблон **со** слешем в конце (`/static/`) совпадает со всем поддеревом: `/static/a/b.css`.
  Поэтому `"/"` — это «всё подряд», а для главной страницы используют `"/{$}"`.
- Если запрос подходит под несколько шаблонов, побеждает **более специфичный**: тот, который
  совпадает со строгим подмножеством запросов другого. `/items/new` специфичнее `/items/{id}`,
  `GET /items` специфичнее `/items`.
- Если два шаблона пересекаются, но ни один не специфичнее другого (например, `/items/{id}` и
  `/{kind}/1`), регистрация **паникует** при старте — конфликт обнаружится сразу, а не в продакшене.
  Паника подробно объясняет причину: оба шаблона подходят под `/items/1`, но `/{kind}/1`
  подходит под `/kind/1`, а `/items/{id}` — нет, и наоборот. Повторная регистрация того же
  шаблона тоже паникует.
- Шаблон с хостом (`api.example.com/`) имеет приоритет над шаблоном без хоста — это отдельное
  правило, конфликта между ними не бывает.

Ещё несколько автоматических поведений, о которых полезно знать:

- **Редирект на слеш.** Если зарегистрирован только `"/static/"`, а пришёл запрос `/static`,
  `ServeMux` ответит редиректом на `/static/`. Исторически это был 301 Moved Permanently; в свежих
  версиях Go (проверено на 1.27) — 307 Temporary Redirect, который сохраняет метод и тело.
- **Очистка пути.** Пути с `..`, `.` и двойными слешами (`/a/../items/1`) не сопоставляются с
  шаблонами как есть: `ServeMux` отвечает редиректом на очищенный путь (`/items/1`).
- `r.PathValue` возвращает **раскодированный** сегмент: для `/files/a/b%2Fc.txt` и шаблона
  `/files/{path...}` получится `a/b/c.txt`. Если значение потом идёт в путь к файлу — проверяй
  его (`filepath.IsLocal`, `os.Root`, см. главу 17).

```go
mux.HandleFunc("GET /items/{id}", getItem)
mux.HandleFunc("GET /items/new", newItemForm) // ок: /items/new специфичнее, выиграет он
```

> ✅ **Идиома: собирай маршруты в одном месте**
>
> Опиши все маршруты сервиса в одной функции (`func (s *Server) routes()`). Так видно весь API
> разом — по сути, это его оглавление.

---

## 18.4. Чтение запроса

`*http.Request` содержит всё, что прислал клиент:

```go
func inspect(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, r.Method)                    // "GET"
	fmt.Fprintln(w, r.URL.Path)                  // "/search"
	fmt.Fprintln(w, r.URL.RawQuery)              // "q=go&page=2"
	fmt.Fprintln(w, r.URL.Query().Get("q"))      // "go" — раскодировано; "" если нет
	fmt.Fprintln(w, r.URL.Query()["tag"])        // все значения повторяющегося параметра
	fmt.Fprintln(w, r.Header.Get("User-Agent"))  // заголовки: Get нечувствителен к регистру
	fmt.Fprintln(w, r.Host, r.RemoteAddr)        // хост из запроса и адрес клиента "ip:port"
	ctx := r.Context()                           // отменяется, когда клиент ушёл
	_ = ctx
}
```

### Query-параметры и их проверка

Параметры всегда приходят строками — их надо разобрать и проверить:

```go
func parsePage(r *http.Request) (page, size int, err error) {
	q := r.URL.Query()
	page, size = 1, 20 // значения по умолчанию
	if v := q.Get("page"); v != "" {
		if page, err = strconv.Atoi(v); err != nil || page < 1 {
			return 0, 0, fmt.Errorf("page должен быть положительным числом")
		}
	}
	if v := q.Get("size"); v != "" {
		if size, err = strconv.Atoi(v); err != nil || size < 1 || size > 100 {
			return 0, 0, fmt.Errorf("size должен быть от 1 до 100")
		}
	}
	return page, size, nil
}
```

### Тело запроса и лимит размера

`r.Body` — это `io.ReadCloser`. Сервер **сам закрывает** тело запроса после возврата из обработчика,
так что `defer r.Body.Close()` на сервере не нужен (на клиенте — нужен обязательно, см. 18.8).

Тело — это поток от клиента, и его размер ничем не ограничен. Сервер, который делает
`io.ReadAll(r.Body)`, можно уронить одним запросом на 10 ГБ. Защита — `http.MaxBytesReader`:

```go
const maxBody = 1 << 20 // 1 МБ

r.Body = http.MaxBytesReader(w, r.Body, maxBody)
data, err := io.ReadAll(r.Body)
var mbe *http.MaxBytesError
if errors.As(err, &mbe) {
	http.Error(w, "слишком большое тело", http.StatusRequestEntityTooLarge) // 413
	return
}
```

`MaxBytesReader` отличается от `io.LimitReader` тем, что при превышении лимита возвращает **ошибку**
(а не тихий `EOF`, после которого ты обработал бы обрезанные данные) и сигнализирует серверу закрыть
соединение после ответа.

### JSON в теле: строгий декодер

Типичный хелпер для чтения JSON в API:

```go
// decodeJSON читает ровно один JSON-объект из тела запроса.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields() // {"titel": "..."} — ошибка, а не молча пустой title

	if err := dec.Decode(dst); err != nil {
		var syntaxErr *json.SyntaxError
		var typeErr *json.UnmarshalTypeError
		var mbe *http.MaxBytesError
		switch {
		case errors.As(err, &syntaxErr):
			return fmt.Errorf("битый JSON на позиции %d", syntaxErr.Offset)
		case errors.As(err, &typeErr):
			return fmt.Errorf("поле %q: неверный тип", typeErr.Field)
		case errors.Is(err, io.EOF):
			return errors.New("пустое тело запроса")
		case errors.Is(err, io.ErrUnexpectedEOF):
			return errors.New("JSON оборван на середине")
		case errors.As(err, &mbe):
			return fmt.Errorf("тело больше %d байт", mbe.Limit)
		default:
			return err
		}
	}
	// Убеждаемся, что после объекта ничего нет.
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("тело должно содержать один JSON-объект")
	}
	return nil
}
```

Стоит также проверять заголовок `Content-Type: application/json` (с помощью
`mime.ParseMediaType`, потому что значение может быть `application/json; charset=utf-8`) и
отвечать `415 Unsupported Media Type`, если клиент прислал что-то другое.

### Формы

Для HTML-форм (`application/x-www-form-urlencoded`) есть `r.ParseForm()` и `r.FormValue("name")`,
для загрузки файлов (`multipart/form-data`) — `r.ParseMultipartForm(maxMemory)` и `r.FormFile`.
`r.FormValue` объединяет query и тело (значения из urlencoded-тела идут раньше query, а из
multipart-тела — после) и молча игнорирует ошибки разбора — для API лучше явно `r.URL.Query()`
и `r.PostForm` после `ParseForm`. Загрузка файлов подробно разобрана в разделе 18.14.

---

## 18.5. Ответы: статусы, заголовки, JSON

### Коды статусов

Используй константы из `net/http` — они читаются лучше «магических чисел»:

| Код | Константа | Когда |
|---|---|---|
| 200 | `StatusOK` | успешный GET/PUT/PATCH |
| 201 | `StatusCreated` | ресурс создан (POST); плюс заголовок `Location` |
| 204 | `StatusNoContent` | успех без тела (DELETE) |
| 400 | `StatusBadRequest` | запрос синтаксически неверен (битый JSON, нечисловой id) |
| 401 | `StatusUnauthorized` | нет или неверные учётные данные |
| 403 | `StatusForbidden` | пользователь известен, но прав нет |
| 404 | `StatusNotFound` | ресурса нет |
| 405 | `StatusMethodNotAllowed` | метод не поддерживается (нужен `Allow`) |
| 409 | `StatusConflict` | конфликт состояния (такой email уже есть) |
| 413 | `StatusRequestEntityTooLarge` | тело слишком большое |
| 415 | `StatusUnsupportedMediaType` | не тот `Content-Type` |
| 422 | `StatusUnprocessableEntity` | JSON корректен, но данные не проходят валидацию |
| 429 | `StatusTooManyRequests` | превышен лимит запросов (+ `Retry-After`) |
| 500 | `StatusInternalServerError` | ошибка на нашей стороне |
| 503 | `StatusServiceUnavailable` | сервис временно недоступен |

`http.StatusText(code)` вернёт стандартный текст статуса («Not Found»).

### `http.Error` и JSON-хелперы

`http.Error(w, msg, code)` выставляет `Content-Type: text/plain; charset=utf-8`,
`X-Content-Type-Options: nosniff`, удаляет ранее выставленный `Content-Length`, пишет статус и
текст с переводом строки. Как и любой ответ, он должен быть **первым** — если обработчик уже
что-то записал, `http.Error` статус не поменяет. И он не завершает обработчик: после него нужен
`return`. Для HTML-страниц и
простых сервисов этого достаточно. JSON API обычно отвечают ошибками в JSON — для этого пишут
пару хелперов:

```go
// writeJSON отправляет v как JSON с указанным статусом.
func writeJSON(w http.ResponseWriter, status int, v any) {
	// Кодируем в память ДО отправки заголовков: если Marshal упадёт
	// (например, NaN в float), мы ещё можем ответить 500.
	data, err := json.Marshal(v)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(append(data, '\n'))
}

// writeError отвечает единым для всего API форматом ошибки.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
```

> ⚠️ **Частая ошибка: `json.NewEncoder(w).Encode(v)` после `WriteHeader(200)`**
>
> Если сначала отправить статус 200, а потом при кодировании случится ошибка, клиент получит
> «успешный» ответ с обрезанным телом, и исправить это уже нельзя. Кодирование в буфер (как в
> `writeJSON` выше) стоит одной лишней копии, но ответ получается атомарным. Для огромных потоковых
> ответов, наоборот, пишут прямо в `w` — и смиряются с тем, что статус уже отправлен.

> ⚠️ **Частая ошибка: забытый `return` после ответа с ошибкой**
>
> ```go
> if err != nil {
> 	writeError(w, http.StatusBadRequest, "плохой id")
> 	// нет return — код идёт дальше и пишет в ответ ещё раз
> }
> writeJSON(w, http.StatusOK, item) // "superfluous WriteHeader", тело склеено из двух JSON
> ```
>
> После отправки ответа обработчик должен завершиться.

### Прочие полезные функции

- `http.Redirect(w, r, "/login", http.StatusSeeOther)` — перенаправление.
- `http.ServeFile(w, r, path)`, `http.FileServer(http.Dir("static"))`,
  `http.FileServerFS(fsys)` (Go 1.22+) — раздача файлов с поддержкой `Range`, `If-Modified-Since`
  и правильным `Content-Type`.
- `http.StripPrefix("/static/", h)` — отрезать префикс пути перед передачей в обработчик.
- `http.NotFoundHandler()`, `http.RedirectHandler(...)` — готовые обработчики.

---

## 18.6. Middleware

Middleware — это функция, которая принимает `http.Handler` и возвращает новый `http.Handler`,
добавляющий поведение до и/или после вызова исходного:

```go
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// ... до обработчика: проверить, подготовить, засечь время
		next.ServeHTTP(w, r)
		// ... после: залогировать, посчитать метрики
	})
}
```

Сквозные задачи — логирование, метрики, авторизация, CORS, сжатие, лимиты, трассировка — решаются
middleware, и обработчики остаются чистыми: только бизнес-логика.

### Логирование: как узнать статус ответа

Проблема: `ResponseWriter` не сообщает, какой статус отправил обработчик. Решение — обернуть его
своим типом, который запоминает статус:

```go
// statusRecorder встраивает ResponseWriter и перехватывает WriteHeader/Write.
type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (rec *statusRecorder) WriteHeader(code int) {
	rec.status = code
	rec.ResponseWriter.WriteHeader(code)
}

func (rec *statusRecorder) Write(b []byte) (int, error) {
	if rec.status == 0 {
		rec.status = http.StatusOK // неявный WriteHeader(200)
	}
	n, err := rec.ResponseWriter.Write(b)
	rec.bytes += n
	return n, err
}

// Unwrap даёт http.ResponseController доступ к исходному writer (Flush и т.п.).
func (rec *statusRecorder) Unwrap() http.ResponseWriter { return rec.ResponseWriter }

func Logging(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &statusRecorder{ResponseWriter: w}
			next.ServeHTTP(rec, r)
			if rec.status == 0 {
				rec.status = http.StatusOK // обработчик ничего не написал
			}
			logger.Info("http",
				"method", r.Method,
				"path", r.URL.Path,
				"status", rec.status,
				"bytes", rec.bytes,
				"duration", time.Since(start),
			)
		})
	}
}
```

Встраивание (`http.ResponseWriter` как анонимное поле) делает `statusRecorder` полноценным
`ResponseWriter`: метод `Header()` достаётся «бесплатно» от встроенного значения, а
`WriteHeader`/`Write` мы переопределяем.

> 🔍 **Под капотом: обёртки и «скрытые» интерфейсы**
>
> Настоящий `ResponseWriter` сервера реализует ещё и `http.Flusher` (отправить буфер клиенту
> немедленно — нужно для Server-Sent Events), `http.Hijacker` (забрать сырое TCP-соединение — для
> WebSocket) и другие. Наша обёртка их **скрывает**: проверка `w.(http.Flusher)` на `statusRecorder`
> вернёт `false`. Начиная с Go 1.20, правильный способ — `http.NewResponseController(w).Flush()`:
> он разворачивает обёртки через метод `Unwrap()`, поэтому его стоит добавлять во все свои обёртки.

### Recover: паника не должна ронять обработку

`net/http` сам перехватывает панику в обработчике, чтобы сервер не упал: он закрывает соединение
(в HTTP/2 — сбрасывает поток) и пишет стек в лог. Но клиент при этом получает оборванное
соединение вместо внятного ответа. Middleware recover превращает панику в `500` (если обработчик
до паники уже начал писать ответ, статус поменять не получится — клиент получит то, что успело
уйти):

```go
func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if p := recover(); p != nil {
				if p == http.ErrAbortHandler { // намеренный обрыв ответа — пробрасываем
					panic(p)
				}
				log.Printf("panic %s %s: %v\n%s", r.Method, r.URL.Path, p, debug.Stack())
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
```

> ⚠️ **Частая ошибка: паника в горутине, запущенной из обработчика**
>
> `recover` работает только в той же горутине. Если обработчик запустил `go doSomething()`, и там
> произошла паника, ни твой middleware, ни `net/http` её не поймают — **упадёт весь процесс**.
> Каждая горутина, которую ты запускаешь в сервере, должна иметь свой `defer recover()` (или,
> лучше, вообще не паниковать).

### Авторизация и значения в контексте

Middleware авторизации проверяет учётные данные и передаёт информацию о пользователе дальше через
контекст запроса:

```go
type ctxKey struct{} // неэкспортируемый тип ключа: никто снаружи не перезапишет значение

func Auth(tokens map[string]string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			user, known := tokens[token]
			if !ok || !known {
				w.Header().Set("WWW-Authenticate", "Bearer")
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return // дальше по цепочке не идём
			}
			ctx := context.WithValue(r.Context(), ctxKey{}, user)
			next.ServeHTTP(w, r.WithContext(ctx)) // новый запрос с обогащённым контекстом
		})
	}
}

func UserFrom(ctx context.Context) (string, bool) {
	u, ok := ctx.Value(ctxKey{}).(string)
	return u, ok
}
```

> ⚠️ **Частая ошибка: сравнение секретов через `==`**
>
> Сравнение строк `==` останавливается на первом несовпавшем байте, и время ответа немного зависит
> от того, сколько символов совпало. Это позволяет подбирать токен посимвольно (timing attack).
> Секреты сравнивают за постоянное время: `subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1`
> из `crypto/subtle`. (Поиск в map по токену, как выше, — тоже не идеален; в упражнении 18.4 ты
> сделаешь правильно.)

> ✅ **Идиома: в контекст — только данные уровня запроса**
>
> `context.WithValue` предназначен для данных, привязанных к запросу: ID запроса, аутентифицированный
> пользователь, trace ID. Не передавай через контекст зависимости (базу данных, логгер, конфиг) —
> для них есть поля структуры сервера. Контекст не типизирован, и злоупотребление им превращает код
> в «угадай, что там лежит».

### Цепочки middleware

Middleware вкладываются друг в друга: `Logging(Recover(Auth(handler)))`. Читать такое неудобно,
поэтому пишут маленький помощник:

```go
type Middleware func(http.Handler) http.Handler

// Chain применяет middleware так, что первый в списке — самый внешний.
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

handler := Chain(mux, Logging(logger), Recover, Auth(tokens))
```

**Порядок имеет значение.** Запрос проходит middleware снаружи внутрь, ответ — изнутри наружу:

```
запрос  → Logging → Recover → Auth → handler
ответ   ← Logging ← Recover ← Auth ← handler
```

- `Logging` снаружи всех — значит, он залогирует и 401 от `Auth`, и 500 от `Recover`.
- `Recover` снаружи `Auth` и обработчика — поймает панику в любом из них.
- `Auth` можно навесить не на весь `mux`, а на отдельные маршруты:
  `mux.Handle("GET /admin/", Auth(tokens)(adminHandler))`.

---

## 18.7. `http.Server`: таймауты и graceful shutdown

### Почему `ListenAndServe` опасен

`http.ListenAndServe(addr, h)` создаёт `http.Server` **без единого таймаута**. Это значит, что
клиент может открыть соединение и отправлять заголовки по байту в минуту, — сервер будет ждать
вечно, держа горутину и дескриптор. Тысяча таких клиентов (атака Slowloris) исчерпает ресурсы
сервера. Поэтому в продакшене сервер всегда создают явно:

```go
srv := &http.Server{
	Addr:              ":8080",
	Handler:           handler,
	ReadHeaderTimeout: 5 * time.Second,   // на чтение заголовков запроса
	ReadTimeout:       15 * time.Second,  // на чтение всего запроса, включая тело
	WriteTimeout:      30 * time.Second,  // от конца чтения заголовков до конца записи ответа
	IdleTimeout:       120 * time.Second, // сколько держать keep-alive соединение без запросов
	MaxHeaderBytes:    1 << 20,           // лимит размера заголовков
}
```

> 🔍 **Под капотом: что именно ограничивает каждый таймаут**
>
> ```
> соединение  [ожидание запроса][заголовки][   тело   ][   обработчик + запись ответа   ][ожидание]
>                               |--ReadHeaderTimeout-|
>                               |---------ReadTimeout---------|
>                                          |-----------------WriteTimeout----------------|
>                                                                                         |-Idle-|
> ```
>
> Таймауты реализованы через дедлайны на сетевом соединении (`SetReadDeadline`/`SetWriteDeadline`).
> Важно: `WriteTimeout` не прерывает работу обработчика — он лишь заставит запись в соединение
> завершиться ошибкой (клиент увидит оборванное соединение, а не 503). Если обработчик сам по себе
> долгий (тяжёлый запрос в БД), его надо ограничивать через контекст:
> `http.TimeoutHandler(h, 10*time.Second, "timeout")` (по истечении отвечает
> `503 Service Unavailable` с указанным текстом и отменяет контекст запроса) или
> `context.WithTimeout(r.Context(), ...)` внутри обработчика.
>
> Если `IdleTimeout` равен нулю, используется `ReadTimeout`; если оба нулевые — простаивающее
> соединение живёт бесконечно. `ReadHeaderTimeout`, равный нулю, тоже заменяется на `ReadTimeout`.
>
> Глобальные таймауты одинаковы для всех маршрутов, а одному обработчику (загрузка большого
> файла, долгий стриминг) иногда нужно больше. С Go 1.20 это решает `http.ResponseController`:
>
> ```go
> rc := http.NewResponseController(w)
> rc.SetReadDeadline(time.Now().Add(10 * time.Minute))  // только для этого запроса
> rc.SetWriteDeadline(time.Now().Add(10 * time.Minute))
> ```

### Graceful shutdown

При деплое процесс получает сигнал `SIGTERM` (Kubernetes, systemd, Docker) или `SIGINT` (Ctrl+C).
Если просто умереть, запросы, которые обрабатывались в этот момент, оборвутся. Правильное поведение:

1. перестать принимать новые соединения;
2. дождаться завершения текущих запросов (но не бесконечно);
3. закрыть ресурсы (БД, очереди) и выйти.

Для этого у `http.Server` есть метод `Shutdown(ctx)`. Вот полный «скелет» production-сервера:

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "ошибка:", err)
		os.Exit(1)
	}
}

func run() error {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /slow", func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(3 * time.Second): // имитация долгой работы
			fmt.Fprintln(w, "готово")
		case <-r.Context().Done(): // клиент ушёл — бросаем работу
			return
		}
	})

	srv := &http.Server{
		Addr:              "localhost:8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// ctx отменится при получении SIGINT (Ctrl+C) или SIGTERM.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Сервер — в отдельной горутине: ListenAndServe блокируется.
	errCh := make(chan error, 1)
	go func() {
		logger.Info("сервер запущен", "addr", srv.Addr)
		// После Shutdown ListenAndServe сразу возвращает ErrServerClosed — это не ошибка.
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh: // не удалось запуститься (порт занят и т.п.)
		return err
	case <-ctx.Done(): // пришёл сигнал
	}
	stop() // повторный Ctrl+C теперь убьёт процесс сразу

	logger.Info("останавливаюсь, жду завершения запросов...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err) // не уложились в 10 с
	}
	logger.Info("сервер остановлен")
	return nil
}
```

Как это работает: `Shutdown` закрывает слушающий сокет (новые соединения не принимаются),
закрывает простаивающие keep-alive соединения и ждёт, пока активные запросы завершатся. Если
контекст `Shutdown` истёк раньше — возвращает ошибку, и можно вызвать `srv.Close()` для
принудительного закрытия.

Тонкости `Shutdown`:

- `ListenAndServe` возвращает `ErrServerClosed` **сразу** после начала `Shutdown`, а не после
  завершения запросов. Поэтому программа должна дождаться возврата **самого `Shutdown`**, а не
  выйти, как только вернулся `ListenAndServe` (в примере выше `run` ждёт `Shutdown`).
- `Shutdown` не знает о «захваченных» (hijacked) соединениях — WebSocket и т.п. Их закрывают
  сами, например, через колбэк `srv.RegisterOnShutdown(func() { ... })`.
- Контекст запросов при `Shutdown` **не** отменяется: активные запросы дорабатывают штатно.
  Если хочешь сигнализировать им об остановке, задай `srv.BaseContext` с собственным контекстом
  и отмени его сам.
- В Kubernetes между `SIGTERM` и удалением пода из балансировщика есть задержка; поэтому часто
  перед `Shutdown` делают паузу в несколько секунд или переводят `/ready` в «не готов».

> ⚠️ **Частая ошибка: `log.Fatal(srv.ListenAndServe())` и `os.Exit` в обработчиках сигналов**
>
> `log.Fatal` вызывает `os.Exit(1)`, а `os.Exit` не выполняет `defer`: соединения с базой не
> закроются, буферы логов не сбросятся. Кроме того, после `Shutdown` функция `ListenAndServe`
> возвращает `http.ErrServerClosed` — и `log.Fatal` превратит штатную остановку в аварийную.

> ✅ **Идиома: `r.Context()` в долгих операциях**
>
> Контекст запроса отменяется, когда клиент закрыл соединение или сервер завершает работу.
> Передавай `r.Context()` во все вызовы базы и других сервисов (`db.QueryContext(r.Context(), ...)`):
> тогда работа для ушедшего клиента прекратится, а не будет впустую нагружать систему.

---

## 18.8. HTTP-клиент

### `http.Get` — для скриптов, `http.Client` — для сервисов

```go
resp, err := http.Get("https://example.com") // использует http.DefaultClient
```

У `http.DefaultClient` **нет таймаута**. Если удалённый сервер принял соединение и замолчал,
горутина зависнет навсегда. В сервисе, который ходит в другие сервисы, это рано или поздно
закончится тысячами зависших горутин. Поэтому создают свой клиент:

```go
var client = &http.Client{
	Timeout: 10 * time.Second, // на весь запрос: соединение, отправка, ответ, чтение тела
}
```

> ✅ **Идиома: один `http.Client` на всё приложение**
>
> `http.Client` безопасен для конкурентного использования и содержит пул соединений (в своём
> `Transport`). Создавай его **один раз** (при старте, как зависимость) и переиспользуй. Новый
> клиент на каждый запрос (особенно с новым `Transport`) — это новое TCP- и TLS-рукопожатие на
> каждый запрос и утечка простаивающих соединений.

### Правильный запрос

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

type Repo struct {
	Name  string `json:"name"`
	Stars int    `json:"stargazers_count"`
}

func fetchRepo(ctx context.Context, c *http.Client, url string) (Repo, error) {
	// 1. Запрос с контекстом: отмена ctx прервёт его на любой стадии.
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Repo{}, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "gocourse-example/1.0")

	// 2. Отправка. err != nil — сетевая ошибка, таймаут, отмена ctx.
	resp, err := c.Do(req)
	if err != nil {
		return Repo{}, err
	}
	// 3. Тело закрывать ОБЯЗАТЕЛЬНО — сразу после проверки err.
	defer resp.Body.Close()

	// 4. Статус 4xx/5xx — НЕ ошибка для Do. Проверяем сами.
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512)) // кусочек тела для диагностики
		return Repo{}, fmt.Errorf("GET %s: статус %d: %s", url, resp.StatusCode, body)
	}

	// 5. Декодируем поток прямо из тела — без ReadAll.
	var repo Repo
	if err := json.NewDecoder(resp.Body).Decode(&repo); err != nil {
		return Repo{}, fmt.Errorf("разбор ответа: %w", err)
	}
	return repo, nil
}

func main() {
	client := &http.Client{Timeout: 10 * time.Second}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	repo, err := fetchRepo(ctx, client, "https://api.github.com/repos/golang/go")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("%s: %d звёзд\n", repo.Name, repo.Stars)
}
```

Пройдёмся по ключевым моментам:

1. **`NewRequestWithContext`** — запрос привязан к контексту. Обычно это `r.Context()` входящего
   запроса: если наш клиент ушёл, мы перестаём ждать и нижестоящий сервис.
2. **`err` от `Do`** означает, что ответа нет вообще: DNS, отказ соединения, таймаут, отмена.
   Ошибка — `*url.Error`; `errors.Is(err, context.DeadlineExceeded)` и `net.Error.Timeout()`
   работают через неё.
3. **Статус 404 или 500 — это не `err`!** `Do` вернул ответ, значит, HTTP-обмен удался. Статус
   проверяешь ты.
4. **`defer resp.Body.Close()`** — всегда, на любом пути, если `err == nil`.

> ⚠️ **Частая ошибка: незакрытое тело ответа**
>
> ```go
> resp, err := client.Do(req)
> if err != nil {
> 	return err
> }
> if resp.StatusCode != 200 {
> 	return fmt.Errorf("статус %d", resp.StatusCode) // тело не закрыто — утечка соединения
> }
> defer resp.Body.Close() // слишком поздно
> ```
>
> Каждое незакрытое тело держит TCP-соединение и горутины транспорта. Под нагрузкой сервис
> исчерпает дескрипторы файлов (`too many open files`). Правило: `defer resp.Body.Close()` —
> **следующей строкой** после проверки `err`.

> 🔍 **Под капотом: пул соединений и почему тело надо дочитывать**
>
> `http.Transport` держит пул keep-alive соединений к каждому хосту (по умолчанию
> `MaxIdleConnsPerHost = 2` — константа `http.DefaultMaxIdleConnsPerHost`; у
> `http.DefaultTransport` ещё `MaxIdleConns = 100` на все хосты и `IdleConnTimeout = 90s`). После ответа соединение можно вернуть в пул и переиспользовать для
> следующего запроса — без нового TCP- и TLS-рукопожатия (а это десятки–сотни миллисекунд).
> Но вернуть соединение можно, только если тело ответа **прочитано до конца**: иначе непрочитанные
> байты «застряли» в соединении. Поэтому, если ты не дочитал тело (например, прочитал только 512 байт
> ошибки), перед `Close` его стоит дочитать: `io.Copy(io.Discard, resp.Body)` (с разумным лимитом).
> Если сервис активно ходит в один и тот же хост, `MaxIdleConnsPerHost` полезно увеличить в своём
> `Transport`.

### Отправка JSON

```go
body, err := json.Marshal(payload)
if err != nil {
	return err
}
req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
if err != nil {
	return err
}
req.Header.Set("Content-Type", "application/json")
resp, err := client.Do(req)
```

`bytes.NewReader` (а не произвольный `io.Reader`) удобен тем, что `NewRequest` по нему сам выставит
`Content-Length` и заполнит `req.GetBody` — функцию, возвращающую **новую копию** тела. Через неё
транспорт повторяет тело при редиректах 307/308 и при автоматическом повторе идемпотентного
запроса на «протухшем» keep-alive соединении. То же для `*bytes.Buffer` и `*strings.Reader`. Для
произвольного `io.Reader` `ContentLength` будет 0 (отправка чанками), а `GetBody` — `nil`.
Подробнее о повторном чтении тела — в разделе 18.15.

> ✅ **Идиома: повторы с умом**
>
> Сетевые ошибки и ответы 502/503/504 часто временны, и запрос имеет смысл повторить — но только
> если он **идемпотентен** (GET, PUT, DELETE; POST — только с ключом идемпотентности), с
> экспоненциальной задержкой и случайным разбросом (jitter, `rand.N` из главы 17) и с общим
> дедлайном через контекст. Слепые немедленные повторы превращают кратковременный сбой соседа в
> «шторм» запросов. Как это написать — в разделе 18.15 и упражнении 18.7.

---

## 18.9. Тестирование: `net/http/httptest`

Одна из лучших сторон `net/http` — тестировать HTTP-код можно без поднятия реальных серверов и без
сети. Для этого есть пакет `net/http/httptest`.

### `httptest.NewRecorder`: юнит-тест обработчика

`ResponseRecorder` — реализация `ResponseWriter`, которая просто запоминает статус, заголовки и
тело. `httptest.NewRequest` создаёт запрос (без ошибки — в тестах она не нужна, при некорректных
аргументах функция паникует); с Go 1.23 есть и `httptest.NewRequestWithContext`. Полный ответ
в виде `*http.Response` даёт `rec.Result()` — удобно, если проверяешь код, работающий с ответами
клиента.

```go
package hello

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func Hello(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		http.Error(w, "name обязателен", http.StatusBadRequest)
		return
	}
	fmt.Fprintf(w, "Привет, %s!", name)
}

func TestHello(t *testing.T) {
	tests := []struct {
		name     string
		target   string
		wantCode int
		wantBody string
	}{
		{"с именем", "/hello?name=Go", http.StatusOK, "Привет, Go!"},
		{"без имени", "/hello", http.StatusBadRequest, "name обязателен\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.target, nil)
			rec := httptest.NewRecorder()

			Hello(rec, req) // вызываем обработчик напрямую, как обычную функцию

			if rec.Code != tt.wantCode {
				t.Errorf("статус %d, ожидался %d", rec.Code, tt.wantCode)
			}
			if got := rec.Body.String(); got != tt.wantBody {
				t.Errorf("тело %q, ожидалось %q", got, tt.wantBody)
			}
		})
	}
}
```

Чтобы проверить маршрутизацию, middleware и `r.PathValue`, вызывай `ServeHTTP` у всего `mux`
(или у результата `NewServer()`), а не у отдельной функции: `PathValue` заполняется только
маршрутизатором.

```go
h := NewServer() // http.Handler со всеми маршрутами
rec := httptest.NewRecorder()
h.ServeHTTP(rec, httptest.NewRequest("GET", "/todos/1", nil))
```

### `httptest.NewServer`: настоящий сервер на localhost

Для тестирования **клиента** нужен сервер, который отвечает по HTTP. `httptest.NewServer(handler)`
поднимает настоящий HTTP-сервер на случайном свободном порту `127.0.0.1` — в сеть ничего не уходит:

```go
func TestFetch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/x" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"name":"x","stargazers_count":42}`)
	}))
	defer srv.Close()

	repo, err := fetchRepo(context.Background(), srv.Client(), srv.URL+"/repos/x")
	if err != nil {
		t.Fatal(err)
	}
	if repo.Stars != 42 {
		t.Errorf("Stars = %d, ожидалось 42", repo.Stars)
	}
}
```

С таким сервером легко проверить «неприятные» сценарии, которые трудно воспроизвести с реальным
API: ответ 500, битый JSON, медленный ответ (обработчик ждёт `r.Context().Done()`), обрыв
соединения. `httptest.NewTLSServer` делает то же с HTTPS, а `srv.Client()` уже доверяет его
сертификату.

> ✅ **Идиома: внедряй базовый URL и клиента**
>
> Чтобы код, ходящий во внешний API, можно было протестировать, не зашивай URL и
> `http.DefaultClient` внутрь функций. Сделай их полями структуры (`Client{BaseURL, HTTP}`) —
> в тесте подставишь `srv.URL` и `srv.Client()`. Это ровно то, что ты сделаешь в упражнении 18.5.

---

## 18.10. REST-дизайн и валидация

REST — не стандарт, а набор соглашений. Следовать им полезно: клиенты API угадывают поведение
без документации, а инструменты (кэши, прокси, библиотеки повторов) работают правильно.

### Ресурсы и методы

URL обозначает **ресурс** (существительное, во множественном числе), метод — **действие**:

| Запрос | Действие | Успех |
|---|---|---|
| `GET /todos` | список (с фильтрами `?done=true`, пагинацией `?limit=20&offset=40`) | 200 + массив |
| `POST /todos` | создать | 201 + `Location: /todos/7` + объект |
| `GET /todos/7` | получить один | 200 + объект / 404 |
| `PUT /todos/7` | заменить целиком | 200 + объект (или 204) |
| `PATCH /todos/7` | изменить часть полей | 200 + объект |
| `DELETE /todos/7` | удалить | 204 / 404 |

Плохо: `POST /createTodo`, `GET /todos/delete?id=7` (GET не должен ничего менять — его кэшируют,
предзагружают и повторяют). Хорошо: глаголы — это HTTP-методы.

**Идемпотентность**: повтор `GET`, `PUT`, `DELETE` не меняет результат (удалить уже удалённое —
по-прежнему «удалено», хоть и 404), а повтор `POST` создаёт второй ресурс. От этого зависит,
можно ли безопасно повторять запрос при сетевой ошибке.

### Ошибки: 400 против 422

- **400 Bad Request** — запрос невозможно разобрать: битый JSON, неверный тип поля, `id` не число.
- **422 Unprocessable Entity** — запрос разобран, но данные нарушают правила: пустой `title`,
  дата в прошлом, `quantity` < 1.
- **409 Conflict** — данные корректны, но противоречат состоянию: email уже занят.

Отвечай единым форматом ошибок во всём API, например `{"error": "..."}` или подробнее:

```json
{"error": "validation failed", "fields": {"title": "не должен быть пустым", "due": "в прошлом"}}
```

### Валидация

Удобный приём — метод `Validate` у входной структуры, собирающий **все** ошибки сразу (клиенту
не придётся исправлять их по одной):

```go
type CreateTodo struct {
	Title    string    `json:"title"`
	Priority int       `json:"priority"`
	Due      time.Time `json:"due"`
}

// Validate возвращает ошибки по полям; пустая map — всё в порядке.
func (c *CreateTodo) Validate(now time.Time) map[string]string {
	errs := map[string]string{}
	c.Title = strings.TrimSpace(c.Title) // нормализация до проверки
	if c.Title == "" {
		errs["title"] = "не должен быть пустым"
	} else if utf8.RuneCountInString(c.Title) > 200 {
		errs["title"] = "не длиннее 200 символов"
	}
	if c.Priority < 1 || c.Priority > 5 {
		errs["priority"] = "от 1 до 5"
	}
	if !c.Due.IsZero() && c.Due.Before(now) {
		errs["due"] = "не может быть в прошлом"
	}
	return errs
}

// В обработчике:
//	if errs := in.Validate(time.Now()); len(errs) > 0 {
//		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": "validation failed", "fields": errs})
//		return
//	}
```

> ⚠️ **Частая ошибка: доверять вводу**
>
> Всё, что приходит от клиента — путь, query, заголовки, тело, — может быть произвольным: огромным,
> отрицательным, с `../`, с SQL внутри. Ограничивай размер (`MaxBytesReader`), проверяй диапазоны,
> используй параметризованные SQL-запросы, никогда не подставляй ввод в пути файлов без
> `filepath.IsLocal`. Валидация на клиенте (в браузере) — это удобство, а не защита.

### Частичное обновление: указатели в PATCH

В PATCH нужно отличать «поле не передано» от «передано нулевое значение» (`"done": false`).
Обычные поля так не умеют — после декодирования `Done == false` в обоих случаях. Решение —
поля-указатели:

```go
type PatchTodo struct {
	Title *string `json:"title"` // nil — не передано
	Done  *bool   `json:"done"`
}

if in.Done != nil {
	todo.Done = *in.Done // меняем только то, что прислали
}
```

---

## 18.11. Структура небольшого сервиса

Соберём всё вместе. Небольшой сервис удобно организовать так:

```
notes/
├── go.mod
├── cmd/
│   └── notes/
│       └── main.go         // точка входа: конфиг, логгер, запуск, graceful shutdown
└── internal/
    ├── api/
    │   ├── server.go       // type Server, routes(), middleware
    │   ├── handlers.go     // обработчики
    │   └── handlers_test.go
    └── store/
        └── memory.go       // хранилище за интерфейсом
```

Каталог `internal/` запрещает импорт этих пакетов из других модулей — это граница публичного API.
`main.go` остаётся тонким: собрать зависимости и запустить.

Ключевые принципы:

- **Зависимости — явно, через структуру.** Никаких глобальных переменных для базы, логгера и
  конфига: `Server` получает их в конструкторе. Тогда в тесте можно подставить фейки.
- **Хранилище — за интерфейсом**, объявленным там, где он используется (в `api`), — тогда
  обработчики тестируются с in-memory реализацией.
- **`run() error`** вместо логики в `main`, чтобы `defer` отработали и код можно было вызвать из теста.
- **Конфигурация** — из переменных окружения и/или флагов, с разумными умолчаниями.

Ниже — компактная версия такого сервиса в одном файле (в реальном проекте её разнесли бы по пакетам,
как показано выше). Это законченная программа: её можно запустить и пощупать через `curl`.

```go
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// ---------- Модель и хранилище ----------

type Note struct {
	ID      int       `json:"id"`
	Text    string    `json:"text"`
	Created time.Time `json:"created"`
}

var ErrNotFound = errors.New("not found")

// NoteStore — то, что нужно серверу от хранилища.
type NoteStore interface {
	List() []Note
	Get(id int) (Note, error)
	Add(text string) Note
	Delete(id int) error
}

type memStore struct {
	mu    sync.RWMutex // много читателей или один писатель
	next  int
	notes map[int]Note
}

func newMemStore() *memStore { return &memStore{next: 1, notes: map[int]Note{}} }

func (s *memStore) List() []Note {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Note, 0, len(s.notes))
	for _, n := range s.notes {
		out = append(out, n)
	}
	slices.SortFunc(out, func(a, b Note) int { return a.ID - b.ID })
	return out
}

func (s *memStore) Get(id int) (Note, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	n, ok := s.notes[id]
	if !ok {
		return Note{}, ErrNotFound
	}
	return n, nil
}

func (s *memStore) Add(text string) Note {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := Note{ID: s.next, Text: text, Created: time.Now().UTC()}
	s.notes[n.ID] = n
	s.next++
	return n
}

func (s *memStore) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.notes[id]; !ok {
		return ErrNotFound
	}
	delete(s.notes, id)
	return nil
}

// ---------- HTTP-слой ----------

type Server struct {
	store  NoteStore
	logger *slog.Logger
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /notes", s.handleList)
	mux.HandleFunc("POST /notes", s.handleCreate)
	mux.HandleFunc("GET /notes/{id}", s.handleGet)
	mux.HandleFunc("DELETE /notes/{id}", s.handleDelete)
	return s.logRequests(s.recoverPanics(mux))
}

func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.store.List())
}

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Text string `json:"text"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный JSON")
		return
	}
	text := strings.TrimSpace(in.Text)
	if text == "" {
		writeError(w, http.StatusUnprocessableEntity, "text не должен быть пустым")
		return
	}
	n := s.store.Add(text)
	w.Header().Set("Location", "/notes/"+strconv.Itoa(n.ID))
	writeJSON(w, http.StatusCreated, n)
}

func (s *Server) handleGet(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "id должен быть числом")
		return
	}
	n, err := s.store.Get(id)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "заметка не найдена")
		return
	}
	writeJSON(w, http.StatusOK, n)
}

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "id должен быть числом")
		return
	}
	if err := s.store.Delete(id); errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "заметка не найдена")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---------- Middleware ----------

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		s.logger.Info("request", "method", r.Method, "path", r.URL.Path,
			"status", rec.status, "dur", time.Since(start))
	})
}

func (s *Server) recoverPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if p := recover(); p != nil {
				s.logger.Error("panic", "err", p, "path", r.URL.Path)
				writeError(w, http.StatusInternalServerError, "internal error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// ---------- Хелперы ----------

func writeJSON(w http.ResponseWriter, status int, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(append(data, '\n'))
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// ---------- Запуск ----------

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "ошибка:", err)
		os.Exit(1)
	}
}

func run(args []string, logOut io.Writer) error {
	fs := flag.NewFlagSet("notes", flag.ContinueOnError)
	addr := fs.String("addr", envOr("NOTES_ADDR", "localhost:8080"), "адрес сервера")
	if err := fs.Parse(args); err != nil {
		return err
	}

	logger := slog.New(slog.NewJSONHandler(logOut, nil))
	srv := &http.Server{
		Addr:              *addr,
		Handler:           (&Server{store: newMemStore(), logger: logger}).routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		logger.Info("listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

func envOr(key, def string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return def
}
```

```
$ go run . -addr localhost:8080 &
$ curl -i -X POST localhost:8080/notes -d '{"text":"купить хлеб"}'
HTTP/1.1 201 Created
Content-Type: application/json
Location: /notes/1
Date: Fri, 08 Mar 2024 09:05:07 GMT
Content-Length: 83

{"id":1,"text":"купить хлеб","created":"2024-03-08T09:05:07.123456789Z"}
$ curl localhost:8080/notes
[{"id":1,"text":"купить хлеб","created":"2024-03-08T09:05:07.123456789Z"}]
$ curl -i -X DELETE localhost:8080/notes/1
HTTP/1.1 204 No Content
```

Обрати внимание, как мало здесь «магии»: маршрутизатор, middleware, JSON, таймауты и graceful
shutdown — всё из стандартной библиотеки, и каждая часть тестируется отдельно (`routes()` возвращает
обычный `http.Handler`, который можно гонять через `httptest.NewRecorder`).

> ✅ **Идиома: когда брать фреймворк**
>
> Для большинства JSON API стандартного `net/http` с Go 1.22+ достаточно. Сторонние роутеры
> (chi, gorilla/mux) и фреймворки (echo, gin) имеют смысл, если нужны их конкретные возможности
> (группы маршрутов с middleware, regex в путях, готовая экосистема), — но они строятся на тех же
> `http.Handler`, и знание стандартной библиотеки делает переход между ними тривиальным.

---

## 18.12. Заголовки, cookies и CORS

### Заголовки и `Content-Type`

`http.Header` — это `map[string][]string` с методами, которые приводят имя к **канонической
форме** (`content-type` → `Content-Type`, функция `http.CanonicalHeaderKey`). Поэтому работай
с заголовками через методы, а не через индексацию map:

```go
w.Header().Set("Content-Type", "application/json") // заменить все значения одним
w.Header().Add("Vary", "Origin")                     // добавить ещё одно значение
w.Header().Del("X-Powered-By")
ct := r.Header.Get("content-type")                   // первое значение; регистр не важен
all := r.Header.Values("Accept-Encoding")            // все значения
_ = r.Header["content-type"]                         // ОШИБКА: ключ map не канонизирован — nil
```

`Content-Type` ответа влияет на то, как браузер интерпретирует тело. Если его не выставить,
`net/http` угадает тип по первым 512 байтам (`http.DetectContentType`): для JSON получится
`text/plain; charset=utf-8`, а для тела, начинающегося с `<html>`, — `text/html`. Угадывание
— источник XSS (строка от пользователя с `<script>` вдруг станет HTML), поэтому тип выставляют
явно, а в ответы ошибок добавляют `X-Content-Type-Options: nosniff` (`http.Error` делает это сам).

Входящий `Content-Type` разбирают через `mime.ParseMediaType`, потому что у него бывают
параметры:

```go
mt, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
// "application/json; charset=utf-8" → mt="application/json", params["charset"]="utf-8"
if err != nil || mt != "application/json" {
	http.Error(w, "нужен application/json", http.StatusUnsupportedMediaType) // 415
	return
}
```

### Cookies

Cookie выставляет сервер заголовком `Set-Cookie`, а браузер возвращает его в каждом запросе
заголовком `Cookie`. В Go:

```go
http.SetCookie(w, &http.Cookie{
	Name:     "session",
	Value:    sessionID, // случайный токен из crypto/rand, а не данные пользователя
	Path:     "/",
	MaxAge:   3600,                 // секунд; 0 — сессионная cookie, <0 — удалить
	HttpOnly: true,                 // недоступна из JavaScript — защита от кражи через XSS
	Secure:   true,                 // только по HTTPS
	SameSite: http.SameSiteLaxMode, // не отправлять в большинстве межсайтовых запросов (CSRF)
})
// Set-Cookie: session=...; Path=/; Max-Age=3600; HttpOnly; Secure; SameSite=Lax

c, err := r.Cookie("session")
if errors.Is(err, http.ErrNoCookie) {
	// cookie нет — пользователь не вошёл
}
_ = c.Value
```

> ⚠️ **Частая ошибка: доверять содержимому cookie**
>
> Cookie хранится у клиента, и он может записать туда что угодно. Не клади в cookie
> `role=admin` или `user_id=7` в открытом виде: храни там только случайный идентификатор
> сессии, а данные — на сервере. Если данные всё-таки нужно хранить у клиента, подписывай их
> HMAC (`crypto/hmac`, глава 17) и проверяй подпись через `hmac.Equal`.

### CORS: запросы из браузера с другого домена

Браузер по умолчанию запрещает JavaScript-коду со страницы `https://app.example.com` читать
ответы `https://api.example.com` (same-origin policy). CORS — механизм, которым **сервер**
разрешает это явно. Для «непростых» запросов (методы `PUT`/`DELETE`, `Content-Type:
application/json`, свои заголовки) браузер сначала отправляет **preflight** — запрос `OPTIONS`
с заголовками `Origin`, `Access-Control-Request-Method` и `Access-Control-Request-Headers` — и
только при положительном ответе отправляет настоящий запрос.

```go
// CORS разрешает запросы только с перечисленных источников.
func CORS(allowed map[string]bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if allowed[origin] {
				h := w.Header()
				h.Set("Access-Control-Allow-Origin", origin)
				h.Add("Vary", "Origin") // ответ зависит от Origin — важно для кэшей
				h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE")
				h.Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
				h.Set("Access-Control-Max-Age", "600") // кэшировать preflight 10 минут
			}
			if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
				w.WriteHeader(http.StatusNoContent) // ответ на preflight — без вызова обработчика
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
```

Важные детали:

- CORS — защита **пользователей браузера**, а не сервера: `curl` и другие серверы его
  игнорируют. Авторизацию он не заменяет.
- `Access-Control-Allow-Origin: *` нельзя сочетать с cookies и `Authorization`
  (`Access-Control-Allow-Credentials: true`) — браузер такой ответ отвергнет. Для запросов
  с учётными данными указывай конкретный `Origin` из белого списка.
- Не «отражай» любой `Origin` без проверки — это то же самое, что `*`, но ещё и с cookies.
- Middleware CORS должен стоять **снаружи** авторизации: preflight приходит без токена.
  И учти, что `ServeMux` с шаблоном `"GET /items"` на `OPTIONS` ответит 405 — поэтому CORS
  оборачивает весь `mux`, а не отдельные маршруты.

---

## 18.13. Статика, `embed` и серверный HTML

### Раздача файлов

`http.FileServer` (и `http.FileServerFS`, Go 1.22) раздаёт файлы из файловой системы и сам
делает много полезного: выставляет `Content-Type` по расширению, поддерживает `Range` (докачка,
перемотка видео), `If-Modified-Since`/`Last-Modified` (ответ 304), отдаёт `index.html` для
каталога и защищён от выхода за корень через `..`.

```go
//go:embed static
var staticFiles embed.FS

func routes() http.Handler {
	mux := http.NewServeMux()
	sub, err := fs.Sub(staticFiles, "static") // файлы лежат под static/... — срезаем префикс
	if err != nil {
		panic(err)
	}
	// /static/css/site.css → файл css/site.css внутри sub
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(sub)))
	return mux
}
```

`StripPrefix` нужен потому, что `FileServer` ищет файл по **полному** пути запроса: без него
запрос `/static/css/site.css` превратился бы в поиск `static/css/site.css` внутри `sub`. Вместо
`embed` можно раздавать каталог с диска: `http.FileServer(http.Dir("./public"))` или
`http.FileServerFS(os.DirFS("./public"))`. `http.ServeFile(w, r, path)` и
`http.ServeFileFS` отдают один файл, а `http.ServeContent` — любое `io.ReadSeeker` (например,
сгенерированный в памяти отчёт) с поддержкой `Range` и кэширования.

> ⚠️ **Частая ошибка: листинг каталогов и лишние файлы**
>
> Для каталога без `index.html` `FileServer` выдаёт **список файлов**. Если в раздаваемом каталоге
> окажутся `.env`, бэкапы или исходники, их увидят все. Раздавай только специально собранный
> каталог статики (с `embed` — только то, что явно перечислено в `//go:embed`). Запрос
> `/static/index.html` `FileServer` перенаправляет на `/static/` (301) — это нормально.

### Серверный рендеринг: `html/template`

Для HTML-страниц используй `html/template` (глава 17): он экранирует данные в зависимости от
контекста и закрывает основной класс XSS-уязвимостей. Шаблоны разбирают **один раз** при старте,
а на каждый запрос только выполняют:

```go
//go:embed templates/*.html
var templateFS embed.FS

var pages = template.Must(template.ParseFS(templateFS, "templates/*.html")) // html/template

func (s *Server) handleNote(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	note, err := s.store.Get(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	// Рендерим в буфер: если шаблон упадёт на середине, клиент получит 500,
	// а не половину страницы со статусом 200 (та же идея, что в writeJSON).
	var buf bytes.Buffer
	if err := pages.ExecuteTemplate(&buf, "note.html", note); err != nil {
		s.logger.Error("render", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	buf.WriteTo(w)
}
```

---

## 18.14. Загрузка файлов: `multipart/form-data`

HTML-форма с `<input type="file">` и `enctype="multipart/form-data"` отправляет тело,
разделённое на части: обычные поля и файлы. Сервер разбирает его так:

```go
func (s *Server) handleUpload(w http.ResponseWriter, r *http.Request) {
	// 1. Жёсткий лимит на всё тело — до любого разбора.
	r.Body = http.MaxBytesReader(w, r.Body, 10<<20) // 10 МБ

	// 2. До 1 МБ держать в памяти, остальное ParseMultipartForm сбросит во временные файлы.
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		http.Error(w, "некорректная форма или слишком большой файл", http.StatusBadRequest)
		return
	}
	defer r.MultipartForm.RemoveAll() // удалить временные файлы

	title := r.FormValue("title")
	f, hdr, err := r.FormFile("file") // multipart.File + *multipart.FileHeader
	if err != nil {
		http.Error(w, "нет файла", http.StatusBadRequest)
		return
	}
	defer f.Close()

	// 3. Имя файла от клиента — НЕ путь: берём только базовое имя или генерируем своё.
	name := filepath.Base(hdr.Filename)

	// 4. Тип определяем по содержимому, а не по заголовку от клиента.
	head := make([]byte, 512)
	n, _ := io.ReadFull(f, head)
	if ct := http.DetectContentType(head[:n]); ct != "image/png" && ct != "image/jpeg" {
		http.Error(w, "нужен PNG или JPEG", http.StatusUnsupportedMediaType)
		return
	}
	// ... f.Seek(0, io.SeekStart) и io.Copy в хранилище ...
	fmt.Fprintf(w, "получен %s (%d байт): %s\n", name, hdr.Size, title)
}
```

Для очень больших файлов вместо `ParseMultipartForm` используют потоковый разбор
`r.MultipartReader()`: он отдаёт части по одной (`NextPart`), и файл можно копировать прямо в
хранилище через `io.Copy`, не сохраняя целиком ни в памяти, ни на диске.

Клиентская сторона (например, в тестах) собирает такое тело через `mime/multipart.Writer`:

```go
var body bytes.Buffer
mw := multipart.NewWriter(&body)
mw.WriteField("title", "отчёт")
fw, _ := mw.CreateFormFile("file", "report.png")
fw.Write(pngBytes)
mw.Close() // дописывает завершающую границу — без Close тело битое
req := httptest.NewRequest(http.MethodPost, "/upload", &body)
req.Header.Set("Content-Type", mw.FormDataContentType()) // содержит boundary
```

---

## 18.15. Клиент всерьёз: `Transport`, повторное чтение тела и ретраи

### Настройка `http.Transport`

`http.Client` — тонкая обёртка: редиректы, cookies (`Jar`), общий `Timeout`. Всю работу
с соединениями делает `http.Transport`. Для сервиса, который активно ходит в несколько хостов,
стоит настроить его явно — проще всего клонировав стандартный:

```go
t := http.DefaultTransport.(*http.Transport).Clone()
t.MaxIdleConns = 200                     // простаивающих соединений на все хосты
t.MaxIdleConnsPerHost = 50               // ...и на один хост (по умолчанию всего 2!)
t.MaxConnsPerHost = 100                  // общий предел соединений на хост (0 — без предела)
t.IdleConnTimeout = 90 * time.Second     // закрывать простаивающие
t.TLSHandshakeTimeout = 5 * time.Second
t.ResponseHeaderTimeout = 10 * time.Second // ждать заголовки ответа не дольше

client := &http.Client{Transport: t, Timeout: 30 * time.Second}
```

> 🔍 **Под капотом: почему `MaxIdleConnsPerHost = 2` бывает проблемой**
>
> Допустим, сервис шлёт в один бэкенд 100 параллельных запросов. Транспорт откроет 100
> соединений, но после ответов в пул вернёт только 2 — остальные 98 закроет. На следующей волне
> снова откроет 98 новых: TCP- и TLS-рукопожатия, а на стороне ОС — тысячи сокетов в состоянии
> `TIME_WAIT`. Увеличение `MaxIdleConnsPerHost` до ожидаемого параллелизма это лечит.

`Clone()` важен: он сохраняет разумные умолчания `DefaultTransport` (прокси из окружения,
таймауты установки соединения, `ForceAttemptHTTP2`). Голый `&http.Transport{}` их не имеет.

### Повторное чтение тела

`Body` запроса и ответа — это **поток**: прочитать его можно один раз. Типичные ситуации:

- **Middleware прочитал тело** (например, для подписи или лога), и обработчику ничего не
  осталось. Решение — прочитать в память (с лимитом!) и подменить:
  `data, err := io.ReadAll(r.Body); r.Body = io.NopCloser(bytes.NewReader(data))`.
- **Клиент повторяет запрос** с телом. Тело первой попытки уже прочитано транспортом. Нужен
  новый `io.Reader` на каждую попытку — для этого у запроса есть `req.GetBody`
  (`func() (io.ReadCloser, error)`), заполняемый `NewRequest` для `bytes.Reader`,
  `bytes.Buffer` и `strings.Reader`. Перед повтором: `req.Body, err = req.GetBody()`.
- Если `GetBody == nil`, а тело есть, повторять запрос **нельзя** — второй раз уйдёт пустое
  тело.

### Ретраи клиента

Скелет функции повтора с экспоненциальной задержкой и jitter:

```go
func doWithRetry(ctx context.Context, c *http.Client, req *http.Request, attempts int) (*http.Response, error) {
	delay := 100 * time.Millisecond
	for i := 1; ; i++ {
		resp, err := c.Do(req.WithContext(ctx))
		retryable := err != nil || resp.StatusCode == http.StatusBadGateway ||
			resp.StatusCode == http.StatusServiceUnavailable || resp.StatusCode == http.StatusGatewayTimeout
		if !retryable || i == attempts {
			return resp, err // успех, «окончательная» ошибка или попытки кончились
		}
		if resp != nil {
			io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10)) // соединение — обратно в пул
			resp.Body.Close()
		}
		// Ждём delay ± jitter, но не дольше, чем живёт ctx.
		select {
		case <-time.After(delay/2 + rand.N(delay)):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		delay *= 2
		if req.GetBody != nil { // свежая копия тела для следующей попытки
			body, err := req.GetBody()
			if err != nil {
				return nil, err
			}
			req.Body = body
		}
	}
}
```

Правила хорошего ретрая:

- повторяй только **временные** ошибки: сетевые, 502/503/504, 429 (с учётом `Retry-After`);
  никогда — 400, 401, 404, 422: повтор их не исправит;
- повторяй только **идемпотентные** запросы (или POST с ключом идемпотентности);
- задержка растёт экспоненциально, со случайным разбросом (иначе все клиенты повторят
  синхронно), а общее время ограничено контекстом;
- тело неудачного ответа дочитывай и закрывай, иначе соединения утекут.

Это упражнение 18.7.

---

## 18.16. HTTPS и HTTP/2

### `ListenAndServeTLS`

Чтобы сервер говорил по HTTPS, нужны сертификат и закрытый ключ (файлы в формате PEM):

```go
srv := &http.Server{
	Addr:              ":8443",
	Handler:           mux,
	ReadHeaderTimeout: 5 * time.Second,
	TLSConfig:         &tls.Config{MinVersion: tls.VersionTLS12},
}
err := srv.ListenAndServeTLS("cert.pem", "key.pem") // как ListenAndServe, но с TLS
```

Для локальной разработки сертификат можно сделать утилитой вроде `mkcert`, а Go-тесты используют
`httptest.NewTLSServer` с готовым сертификатом. В продакшене TLS часто завершается на
балансировщике (nginx, облачный LB), а Go-сервис слушает обычный HTTP во внутренней сети;
сертификаты Let's Encrypt внутри Go-процесса выдаёт пакет `golang.org/x/crypto/acme/autocert`.

### HTTP/2 «бесплатно»

`net/http` поддерживает HTTP/2 **автоматически**, если соединение идёт по TLS: и сервер
(`ListenAndServeTLS`), и клиент (`http.DefaultTransport`, а также транспорт после `Clone()`)
договариваются о протоколе через расширение TLS ALPN. Никакого кода писать не нужно — обработчики
те же, только `r.Proto` будет `"HTTP/2.0"`:

```go
ts := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, r.Proto)
}))
ts.EnableHTTP2 = true
ts.StartTLS()
defer ts.Close()
resp, _ := ts.Client().Get(ts.URL)
fmt.Println(resp.Proto) // HTTP/2.0
```

Без TLS (обычный `ListenAndServe`) сервер говорит HTTP/1.1. HTTP/2 без шифрования (h2c) нужен
редко (например, gRPC внутри кластера); в Go 1.24 для этого появилось поле `http.Server.Protocols`
(`SetUnencryptedHTTP2(true)`), а раньше использовали `golang.org/x/net/http2/h2c`.

> 🔍 **Под капотом: что меняет HTTP/2**
>
> По одному TCP-соединению идут **параллельные потоки** (streams): много запросов одновременно
> без очереди, сжатые заголовки (HPACK). Для обработчиков разница почти незаметна, но есть
> следствия: `http.Hijacker` недоступен (WebSocket поверх HTTP/2 требует отдельного протокола),
> заголовок `Connection` игнорируется, а пул клиента держит обычно **одно** соединение на хост.

---

## 18.17. Безопасность HTTP-сервиса: чек-лист

Собранные в одном месте правила из этой главы — пригодятся при ревью кода:

| Угроза | Защита |
|---|---|
| Медленные клиенты (Slowloris), зависшие соединения | `http.Server` с `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout` |
| Огромные тела и заголовки | `http.MaxBytesReader` на каждом обработчике с телом, `MaxHeaderBytes` |
| Долгие обработчики | `context` + `r.Context()`, `http.TimeoutHandler` |
| Зависший внешний сервис | свой `http.Client` с `Timeout`, никогда не `DefaultClient` |
| XSS | `html/template` (не `text/template`), явный `Content-Type`, `X-Content-Type-Options: nosniff` |
| Path traversal | не склеивать пути из ввода; `filepath.IsLocal`, `os.Root`, `http.FileServer` |
| Кража сессии | cookie с `HttpOnly`, `Secure`, `SameSite`; случайный ID из `crypto/rand` |
| CSRF | `SameSite`-cookies, проверка `Origin`; для форм — CSRF-токен |
| Подбор токена по времени | `subtle.ConstantTimeCompare`, `hmac.Equal` |
| Утечка служебных эндпоинтов | свой `ServeMux`, а не `DefaultServeMux` (`net/http/pprof`!) |
| Утечка деталей в ошибках | клиенту — общее сообщение, подробности — в лог |
| Паника в обработчике | middleware recover; в своих горутинах — свой `recover` |
| Перехват трафика | HTTPS (TLS 1.2+), заголовок `Strict-Transport-Security` |

---

## Итоги

- Всё в `net/http` строится вокруг `http.Handler` с единственным методом `ServeHTTP`.
  `http.HandlerFunc` превращает обычную функцию в обработчик; `ServeMux`, middleware и файловые
  серверы — тоже обработчики.
- Обработчики вызываются конкурентно (горутина на соединение/запрос): общее состояние защищай
  мьютексом.
- Маршруты Go 1.22: `"GET /items/{id}"`, `{path...}`, `{$}`, `r.PathValue("id")`; побеждает
  более специфичный шаблон; 405 с `Allow` — автоматически.
- Ответ формируется строго в порядке: заголовки → `WriteHeader` → тело. После ответа с ошибкой —
  `return`. JSON-ответы удобно отправлять через хелпер, кодирующий в буфер.
- Тело запроса ограничивай `http.MaxBytesReader`; JSON читай строгим `Decoder` с
  `DisallowUnknownFields`.
- Middleware — `func(http.Handler) http.Handler`. Порядок в цепочке важен: логирование снаружи,
  recover — вокруг всего, что может паниковать. Данные запроса (пользователь) — через контекст
  с неэкспортируемым ключом.
- В продакшене — явный `http.Server` с таймаутами (`ReadHeaderTimeout` обязательно) и graceful
  shutdown через `signal.NotifyContext` + `srv.Shutdown(ctx)`.
- HTTP-клиент: собственный `http.Client` с `Timeout`, один на приложение; запросы через
  `NewRequestWithContext`; `defer resp.Body.Close()` сразу после проверки ошибки; статус 4xx/5xx
  проверяешь сам; тело дочитывай для переиспользования соединений.
- Тестирование: `httptest.NewRecorder` для обработчиков и маршрутов, `httptest.NewServer` для
  клиентов — без реальной сети.
- Заголовки — через методы `Header` (канонизация имён), `Content-Type` — всегда явно; cookies —
  с `HttpOnly`, `Secure`, `SameSite`; CORS — белый список `Origin` и ответ на preflight `OPTIONS`.
- Статика — `http.FileServerFS` + `embed` + `StripPrefix`; HTML — только `html/template`;
  загрузка файлов — `MaxBytesReader` + `ParseMultipartForm` (или потоковый `MultipartReader`).
- Клиент под нагрузкой — свой `Transport` (`Clone()`, `MaxIdleConnsPerHost`); тело запроса для
  повтора — через `GetBody`; ретраи — только временных ошибок идемпотентных запросов, с backoff
  и jitter.
- HTTP/2 включается автоматически поверх TLS (`ListenAndServeTLS`); безопасность сервиса —
  таймауты, лимиты, экранирование, правильные cookies.

## Вопросы для самопроверки

1. Что такое `http.HandlerFunc` и как функция становится `http.Handler`?
   <details><summary>Ответ</summary>

   Это тип `func(ResponseWriter, *Request)` с методом `ServeHTTP`, который вызывает саму функцию.
   Конвертация `http.HandlerFunc(f)` даёт значение, реализующее интерфейс `Handler`, без аллокаций
   и обёрток.
   </details>

2. Почему обработчик, увеличивающий общий счётчик `n++`, без мьютекса — ошибка?
   <details><summary>Ответ</summary>

   Сервер вызывает обработчики конкурентно — каждое соединение (и каждый запрос HTTP/2)
   обслуживается своей горутиной. Несинхронизированный доступ к общей переменной — гонка данных:
   инкременты теряются, а детектор гонок (`-race`) это обнаружит.
   </details>

3. Обработчик сначала вызвал `w.Write(...)`, затем `w.WriteHeader(404)`. Какой статус получит
   клиент?
   <details><summary>Ответ</summary>

   200. Первый `Write` неявно отправляет `WriteHeader(200)`; повторный `WriteHeader` игнорируется
   (в лог пишется «superfluous response.WriteHeader call»).
   </details>

4. Зарегистрированы шаблоны `"GET /items/{id}"` и `"GET /items/new"`. Какой обработчик получит
   `GET /items/new`? А `POST /items/5`?
   <details><summary>Ответ</summary>

   `/items/new` — обработчик `"GET /items/new"`, потому что он специфичнее. На `POST /items/5`
   `ServeMux` сам ответит 405 Method Not Allowed с заголовком `Allow: GET, HEAD`.
   </details>

5. Чем `http.MaxBytesReader` лучше `io.LimitReader` для тела запроса?
   <details><summary>Ответ</summary>

   `LimitReader` при достижении лимита возвращает `EOF`, и код обработает обрезанные данные как
   полные. `MaxBytesReader` возвращает ошибку `*http.MaxBytesError` (можно ответить 413) и
   сообщает серверу закрыть соединение.
   </details>

6. В каком порядке выполнятся middleware в `Chain(h, Logging, Recover, Auth)`, и залогирует ли
   `Logging` ответ 401 от `Auth`?
   <details><summary>Ответ</summary>

   Запрос: `Logging → Recover → Auth → h`. Да: `Logging` — самый внешний, он видит любой ответ,
   сформированный внутри цепочки, включая 401 от `Auth` и 500 от `Recover`.
   </details>

7. Чем опасен `http.ListenAndServe(":8080", mux)` в продакшене?
   <details><summary>Ответ</summary>

   У созданного им сервера нет таймаутов: медленные или зависшие клиенты (Slowloris) держат
   соединения и горутины бесконечно. Также нет возможности корректно остановить сервер. Нужно
   создавать `http.Server` с `ReadHeaderTimeout` и другими таймаутами и использовать `Shutdown`.
   </details>

8. Что делает `srv.Shutdown(ctx)` и что вернёт после него `ListenAndServe`?
   <details><summary>Ответ</summary>

   Перестаёт принимать новые соединения, закрывает простаивающие и ждёт завершения активных
   запросов, пока не истечёт `ctx`. `ListenAndServe` немедленно возвращает `http.ErrServerClosed` —
   это штатная ситуация, не ошибка.
   </details>

9. Клиент получил ответ со статусом 500. Будет ли `err != nil` у `client.Do`?
   <details><summary>Ответ</summary>

   Нет. `err` от `Do` означает отсутствие ответа (сеть, таймаут, отмена). Любой полученный HTTP-ответ,
   включая 4xx/5xx, возвращается с `err == nil` — статус нужно проверять самому.
   </details>

10. Почему важно закрывать `resp.Body` и дочитывать его?
    <details><summary>Ответ</summary>

    Незакрытое тело держит соединение и ресурсы транспорта — утечка, ведущая к исчерпанию
    дескрипторов. Недочитанное тело не позволяет вернуть keep-alive соединение в пул, и следующий
    запрос откроет новое TCP/TLS-соединение.
    </details>

11. Чем отличаются `httptest.NewRecorder` и `httptest.NewServer`, когда что использовать?
    <details><summary>Ответ</summary>

    `NewRecorder` — фейковый `ResponseWriter` в памяти: обработчик вызывается напрямую, без сети;
    подходит для юнит-тестов обработчиков и маршрутов. `NewServer` поднимает настоящий HTTP-сервер
    на localhost со случайным портом; нужен для тестирования клиентского кода, таймаутов, соединений.
    </details>

12. Когда отвечать 400, а когда 422?
    <details><summary>Ответ</summary>

    400 — запрос невозможно разобрать (битый JSON, неверный тип, нечисловой id). 422 — запрос разобран,
    но данные не проходят бизнес-валидацию (пустое обязательное поле, значение вне диапазона).
    </details>

13. Зарегистрирован только шаблон `"/static/"`. Что получит клиент на `GET /static`? А на
    `GET /a/../static/x`?
    <details><summary>Ответ</summary>

    В обоих случаях — редирект: на `/static/` (добавление слеша; в старых версиях Go — 301, в
    свежих — 307) и на очищенный путь `/static/x`. `ServeMux` не сопоставляет «грязные» пути
    с шаблонами напрямую.
    </details>

14. Фронтенд на `https://app.example.com` шлёт `PUT` с JSON в API на другом домене и получает
    ошибку CORS, хотя `curl` работает. Почему и что должен сделать сервер?
    <details><summary>Ответ</summary>

    `PUT` с `Content-Type: application/json` — «непростой» запрос: браузер сначала шлёт preflight
    `OPTIONS`. Сервер должен ответить на него (обычно 204) с `Access-Control-Allow-Origin` (конкретный
    разрешённый `Origin`), `Access-Control-Allow-Methods` и `Access-Control-Allow-Headers`, а на сам
    запрос — тоже с `Access-Control-Allow-Origin`. `curl` CORS не проверяет — это механизм браузера.
    </details>

15. Почему клиент с `http.DefaultTransport` плохо работает при 100 параллельных запросах к одному
    хосту и как это исправить?
    <details><summary>Ответ</summary>

    `MaxIdleConnsPerHost` по умолчанию 2: после волны запросов в пуле остаются 2 соединения, остальные
    закрываются, и следующая волна снова открывает десятки новых TCP/TLS-соединений (плюс сокеты в
    `TIME_WAIT`). Нужно клонировать транспорт (`DefaultTransport.(*http.Transport).Clone()`) и
    увеличить `MaxIdleConnsPerHost` (и при необходимости `MaxIdleConns`).
    </details>

16. Функция повторяет POST-запрос при ошибке, просто вызывая `client.Do(req)` ещё раз. Что
    пойдёт не так?
    <details><summary>Ответ</summary>

    Тело запроса — поток, и первая попытка его уже прочитала (а `Do` закрыл): вторая уйдёт с пустым
    или ошибочным телом. Перед повтором нужно получить новую копию через `req.GetBody()` (заполняется
    `NewRequest` для `bytes.Reader`/`bytes.Buffer`/`strings.Reader`). Кроме того, POST не
    идемпотентен: повтор может создать дубль, если первая попытка на самом деле дошла.
    </details>

17. Что нужно сделать, чтобы Go-сервер обслуживал клиентов по HTTP/2?
    <details><summary>Ответ</summary>

    Включить TLS — `srv.ListenAndServeTLS(cert, key)`. HTTP/2 согласуется автоматически через ALPN,
    код обработчиков не меняется. Без TLS сервер работает по HTTP/1.1 (h2c требует отдельной
    настройки — `Server.Protocols` в Go 1.24+).
    </details>

18. Зачем у cookie сессии флаги `HttpOnly`, `Secure` и `SameSite`?
    <details><summary>Ответ</summary>

    `HttpOnly` запрещает чтение cookie из JavaScript (XSS не украдёт сессию), `Secure` — отправку по
    незашифрованному HTTP, `SameSite=Lax`/`Strict` — отправку в большинстве межсайтовых запросов,
    что защищает от CSRF.
    </details>

## Упражнения

- **18.1 Первый HTTP-хендлер** ⭐ — `exercises/ch18/ex01_hello` — `go test ./exercises/ch18/ex01_hello`
- **18.2 JSON echo: чтение запроса и JSON-ответы** ⭐⭐ — `exercises/ch18/ex02_echo` — `go test ./exercises/ch18/ex02_echo`
- **18.3 CRUD API для списка дел (ServeMux Go 1.22)** ⭐⭐⭐ — `exercises/ch18/ex03_todoapi` — `go test ./exercises/ch18/ex03_todoapi`
- **18.4 Middleware: логирование, recover, авторизация, цепочки** ⭐⭐ — `exercises/ch18/ex04_middleware` — `go test ./exercises/ch18/ex04_middleware`
- **18.5 HTTP-клиент с таймаутом** ⭐⭐ — `exercises/ch18/ex05_client` — `go test ./exercises/ch18/ex05_client`
- **18.6 Rate-limit middleware (token bucket)** ⭐⭐⭐ — `exercises/ch18/ex06_ratelimit` — `go test ./exercises/ch18/ex06_ratelimit`
- **18.7 Клиент с повторами: backoff, GetBody, контекст** ⭐⭐⭐ — `exercises/ch18/ex07_retry` — `go test ./exercises/ch18/ex07_retry`

Проверить прогресс по главе: `go run ./cmd/progress ch18`.
