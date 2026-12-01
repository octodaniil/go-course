# Глава 19. Go в реальных проектах

До сих пор мы изучали язык: типы, интерфейсы, горутины, тесты. Но знание языка — это ещё не умение
писать сервисы. В реальном проекте возникают вопросы другого уровня: как разложить код по пакетам,
откуда брать настройки, как логировать, как работать с базой данных, как собрать бинарник для сервера
и упаковать его в Docker. Эта глава — мост от «я знаю Go» к «я пишу на Go в команде».

Хорошая новость: в Go почти на все эти вопросы есть простые ответы, и почти всё нужное есть в
стандартной библиотеке. Go-сообщество в целом недолюбливает «магию» — фреймворки внедрения
зависимостей, ORM с генерацией запросов на лету, аннотации. Вместо них — явный код, который легко
читать и отлаживать.

## Что ты узнаешь

- Как устроен типичный Go-сервис: `cmd/`, `internal/`, слои handler → service → repository.
- Как внедрять зависимости через конструкторы и интерфейсы — без DI-фреймворков.
- Как читать конфигурацию из переменных окружения и флагов и делать это тестируемо.
- Как логировать структурно с `log/slog`: Logger и Handler, уровни и `LevelVar`, JSON, атрибуты,
  `With`/`WithGroup`, `LogValuer`, логгер в контексте и собственный Handler.
- Как работать с базой через `database/sql`: пул соединений и его настройки, запросы, `Scan`,
  `NULL` (`sql.NullString`, `sql.Null[T]`), транзакции, prepared statements, защита от SQL-инъекций.
- Паттерн Repository и in-memory реализации для тестов.
- Makefile/Taskfile, golangci-lint v2, `govulncheck`.
- Кросс-компиляция, `CGO_ENABLED=0`, `-trimpath`, `-ldflags "-s -w -X ..."`, информация о сборке
  через `runtime/debug.ReadBuildInfo` и Docker multi-stage.

---

## 19.1. Структура проекта

### Модуль и пакеты

Проект на Go — это **модуль**: каталог с файлом `go.mod`, в котором записан путь модуля
(`module github.com/acme/notes`) и версия Go. Каждый каталог внутри модуля — отдельный **пакет**.
Путь импорта пакета = путь модуля + относительный путь каталога.

Go не навязывает структуру каталогов. Но за годы сложились соглашения, которые ты встретишь почти в
каждом сервисе:

```
notes/
├── go.mod
├── go.sum
├── Makefile
├── Dockerfile
├── .golangci.yml
├── cmd/
│   ├── notes-api/          # бинарник HTTP-сервера
│   │   └── main.go
│   └── notes-migrate/      # отдельная утилита миграций
│       └── main.go
├── internal/
│   ├── config/             # загрузка конфигурации
│   ├── logger/             # настройка slog
│   ├── note/               # доменная область «заметки»
│   │   ├── note.go         # сущность Note и доменные ошибки
│   │   ├── service.go      # бизнес-логика
│   │   ├── repository.go   # интерфейс + реализация для PostgreSQL
│   │   └── memory.go       # in-memory реализация для тестов
│   └── httpapi/            # HTTP-хендлеры, маршрутизация, middleware
└── migrations/
    ├── 0001_create_notes.up.sql
    └── 0001_create_notes.down.sql
```

**`cmd/<имя>/main.go`** — точки входа. Каждый подкаталог `cmd` собирается в отдельный бинарник:
`go build ./cmd/notes-api`. В `main` не должно быть бизнес-логики: он читает конфигурацию, создаёт
зависимости, связывает их и запускает сервер. Это называют *composition root* — «корень сборки».

**`internal/`** — особый каталог, который понимает сам компилятор. Пакет внутри `internal` можно
импортировать только из кода, лежащего в родителе этого `internal`. То есть
`github.com/acme/notes/internal/note` доступен всему модулю `notes`, но никакой другой модуль
импортировать его не сможет — `go build` выдаст ошибку `use of internal package not allowed`.

Зачем это нужно? Всё, что экспортировано из публичного пакета, становится твоим публичным API, и
сломать его — значит сломать чужой код. `internal` позволяет свободно рефакторить: снаружи этого
никто не видит. Для сервиса (а не библиотеки) почти весь код должен лежать в `internal`.

**`pkg/`** — каталог для кода, который *можно* импортировать снаружи. Это соглашение спорное: многие
авторы (включая команду Go) считают его лишним уровнем вложенности. Если код действительно
предназначен для переиспользования другими модулями — часто лучше вынести его в отдельный модуль.

> ✅ **Идиома / best practice.** Не начинай проект со сложной структуры. Маленький сервис может
> состоять из одного `main.go` и пары файлов рядом. Каталоги `cmd/` и `internal/` появляются, когда
> появляется второй бинарник или код, который хочется спрятать. Официальные рекомендации — статья
> «Organizing a Go module» на go.dev. А популярный репозиторий «golang-standards/project-layout»,
> вопреки названию, **не** является стандартом и не одобрен командой Go.

### Пакеты по смыслу, а не по типу

Частая ошибка новичков, пришедших из Java или Rails, — раскладывать код по техническим слоям:

```
internal/
├── models/       # все структуры
├── controllers/  # все хендлеры
├── services/     # вся бизнес-логика
└── repositories/ # все запросы к БД
```

Такая структура плохо масштабируется: чтобы добавить фичу «заметки», нужно трогать четыре пакета, а
пакеты становятся свалками несвязанного кода. Кроме того, легко получить циклический импорт
(`services` импортирует `models`, `models` хочет метод из `services`), а Go циклические импорты
запрещает.

Go-стиль — **пакеты по доменным областям**: `note`, `user`, `billing`. Внутри пакета `note` лежит
всё про заметки: сущность, сервис, интерфейс хранилища. Имя пакета становится частью имени:
`note.Service`, `note.ErrNotFound`, `user.Repository` — читается естественно и без повторов
(не `note.NoteService`).

> ⚠️ **Частая ошибка.** Пакеты `utils`, `common`, `helpers`, `misc`. Такое имя ничего не говорит о
> содержимом, и пакет быстро превращается в свалку. Если функция форматирует деньги — ей место в
> пакете `money`; если это хелпер для HTTP-ответов — в `httpapi`.

### Слои: handler → service → repository

Внутри доменной области код обычно делят на три слоя:

```
  HTTP-запрос
      │
      ▼
┌──────────────┐   разбирает запрос, валидирует формат, вызывает сервис,
│   handler    │   превращает результат/ошибку в HTTP-ответ
└──────┬───────┘
       │  note.Service
       ▼
┌──────────────┐   бизнес-правила: «заголовок не пустой», «нельзя удалить
│   service    │   чужую заметку», «при создании отправить событие»
└──────┬───────┘
       │  note.Repository (интерфейс)
       ▼
┌──────────────┐   SQL-запросы, маппинг строк в структуры,
│  repository  │   перевод sql.ErrNoRows в note.ErrNotFound
└──────────────┘
```

Главное правило: **зависимости направлены вниз**, и каждый слой знает о соседе только через
минимальный интерфейс. Хендлер не знает про SQL. Сервис не знает про HTTP (он не возвращает
статус-коды, он возвращает доменные ошибки `ErrNotFound`, `ErrValidation`). Репозиторий не знает
про бизнес-правила.

Почему это важно:

1. **Тестируемость.** Сервис можно протестировать с in-memory репозиторием за миллисекунды, без
   базы. Хендлер — с поддельным сервисом через `httptest`.
2. **Заменяемость.** Сегодня PostgreSQL, завтра добавился gRPC-интерфейс рядом с HTTP — бизнес-логика
   не меняется.
3. **Читаемость.** Открыв `service.go`, видишь бизнес-правила без шума SQL и JSON.

> ✅ **Идиома.** Не переусердствуй со слоями. Для CRUD-эндпоинта без логики сервисный слой,
> который просто вызывает репозиторий, — лишняя церемония. Слои добавляют, когда появляется что
> в них положить.

### Внедрение зависимостей через конструкторы

Dependency Injection (DI) в Go — это не фреймворк, а простая идея: **объект получает свои
зависимости снаружи, а не создаёт их сам**. Реализуется это обычными конструкторами:

```go
package note

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
)

// Note — доменная сущность.
type Note struct {
	ID        int64
	OwnerID   int64
	Title     string
	Body      string
	CreatedAt time.Time
}

var (
	ErrNotFound   = errors.New("note not found")
	ErrValidation = errors.New("validation failed")
)

// Repository — то, что сервису нужно от хранилища. Интерфейс объявлен
// здесь, в пакете-ПОТРЕБИТЕЛЕ, а не рядом с реализацией.
type Repository interface {
	Create(ctx context.Context, n *Note) error
	Get(ctx context.Context, id int64) (Note, error)
}

// Clock — источник времени. Тоже зависимость: в тестах подменяется.
type Clock func() time.Time

// Service — бизнес-логика заметок.
type Service struct {
	repo   Repository
	now    Clock
	logger *slog.Logger
}

// NewService — конструктор: все зависимости передаются явно.
func NewService(repo Repository, now Clock, logger *slog.Logger) *Service {
	return &Service{repo: repo, now: now, logger: logger}
}

func (s *Service) Create(ctx context.Context, ownerID int64, title, body string) (Note, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Note{}, fmt.Errorf("%w: title is required", ErrValidation)
	}
	n := Note{OwnerID: ownerID, Title: title, Body: body, CreatedAt: s.now()}
	if err := s.repo.Create(ctx, &n); err != nil {
		return Note{}, fmt.Errorf("create note: %w", err)
	}
	s.logger.InfoContext(ctx, "note created", "note_id", n.ID, "owner_id", ownerID)
	return n, nil
}
```

А в `main` всё собирается вместе:

```go
func run(ctx context.Context) error {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	log := logger.New(os.Stdout, cfg.LogLevel)

	db, err := sql.Open("pgx", cfg.DSN)
	if err != nil {
		return err
	}
	defer db.Close()

	repo := note.NewPostgresRepository(db)
	svc := note.NewService(repo, time.Now, log)
	handler := httpapi.New(svc, log)

	srv := &http.Server{Addr: cfg.Addr, Handler: handler}
	// ... запуск и graceful shutdown (см. ниже)
}
```

Весь граф зависимостей виден в одной функции. Хочешь понять, откуда сервис берёт время? Читаешь
`main`. Никаких аннотаций, контейнеров и рефлексии.

> 🔍 **Под капотом.** Почему интерфейс объявлен в пакете `note`, а не рядом с реализацией в пакете
> `postgres`? В Go интерфейсы удовлетворяются **неявно**: тип реализует интерфейс, просто имея
> нужные методы, без слова `implements`. Поэтому интерфейс может объявить тот, кому он нужен, — и
> ровно с тем набором методов, который нужен *ему*. У репозитория может быть 15 методов, а сервису
> отчётов нужны два — он объявит свой маленький интерфейс из двух методов. Это принцип
> «accept interfaces, return structs»: функции принимают интерфейсы (гибкость для вызывающего), а
> конструкторы возвращают конкретные типы (полный доступ к возможностям).

> ⚠️ **Частая ошибка.** Создавать интерфейс «на всякий случай» для каждой структуры, как в Java
> (`type UserService interface` + `type userServiceImpl struct`). В Go интерфейс появляется тогда,
> когда есть хотя бы две реализации — например, настоящая и тестовая — или когда нужно разорвать
> зависимость между пакетами.

**DI-фреймворки.** В экосистеме есть `google/wire` (генерация кода связывания на этапе компиляции)
и `uber-go/fx` (DI-контейнер в рантайме). Они полезны в огромных монорепозиториях с сотнями
компонентов, но для типичного сервиса ручное связывание в `main` проще, понятнее и не требует
изучать ещё один инструмент. Начинай без них.

> ⚠️ **Частая ошибка: глобальные переменные.** `var DB *sql.DB` в пакете `database`, к которой
> обращаются все. Это скрытая зависимость: по сигнатуре функции не видно, что она ходит в базу;
> тесты не могут подменить базу и не могут выполняться параллельно. Передавай зависимости явно.

### Жизненный цикл: `run`, сигналы и graceful shutdown

Удобный паттерн для `main` — вынести всё в функцию `run`, которая возвращает ошибку. Тогда в `main`
остаётся одна точка выхода, а `defer` внутри `run` гарантированно отработают (`os.Exit` их не
вызывает!).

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
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	// Контекст отменяется по Ctrl+C (SIGINT) или SIGTERM (так Kubernetes
	// и Docker просят процесс завершиться).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second, // защита от Slowloris
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("server started", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err // сервер не смог стартовать (например, порт занят)
	case <-ctx.Done():
		logger.Info("shutting down")
	}

	// Даём активным запросам до 10 секунд на завершение.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
```

`srv.Shutdown` закрывает слушающие сокеты (новые соединения не принимаются), закрывает простаивающие
keep-alive соединения и ждёт, пока активные запросы завершатся (или пока не истечёт `shutdownCtx` —
тогда `Shutdown` вернёт ошибку контекста). Сразу после вызова `Shutdown` метод `ListenAndServe`
возвращает `http.ErrServerClosed` — поэтому эту ошибку мы не считаем ошибкой. Без graceful shutdown
при каждом деплое пользователи получали бы оборванные ответы. Учти: «угнанные» (hijacked) соединения,
например WebSocket, `Shutdown` не отслеживает — их закрывают сами, через `srv.RegisterOnShutdown`.

> ⚠️ **Частая ошибка.** `http.ListenAndServe(":8080", mux)` без таймаутов. У сервера по умолчанию
> нет ни `ReadTimeout`, ни `ReadHeaderTimeout`: медленный клиент может держать соединение вечно.
> В продакшене всегда создавай `http.Server` явно и задавай как минимум `ReadHeaderTimeout`.

---

## 19.2. Конфигурация

### Принципы

Методология «12-factor app» формулирует простое правило: **конфигурация, которая меняется между
окружениями (dev, staging, prod), хранится в переменных окружения**. Адрес базы, порт, уровень
логирования, ключи внешних API — всё это env. Код и бинарник одинаковы везде; разные только
переменные.

Почему env, а не файл `config.yaml`?

- Переменные окружения поддерживаются везде: Docker, Kubernetes, systemd, CI.
- Их невозможно случайно закоммитить в git вместе с паролями.
- Не нужно монтировать файлы в контейнер.

Флаги командной строки (`-addr :8080`) удобны для утилит и для локального запуска. Часто делают
так: **флаг > переменная окружения > значение по умолчанию**.

### Чтение env: `os.Getenv` и `os.LookupEnv`

```go
port := os.Getenv("PORT") // "" если не задана — неотличимо от «задана пустой»

if v, ok := os.LookupEnv("PORT"); ok {
	// переменная задана (возможно, пустой строкой)
	_ = v
}
```

Все значения — строки, поэтому нужен парсинг: `strconv.Atoi`, `strconv.ParseBool`,
`time.ParseDuration`. И **валидация при старте**: если конфигурация неверна, сервис должен упасть
сразу и с понятной ошибкой, а не через час на первом запросе к базе.

### Тестируемая загрузка конфигурации

Если функция `Load` вызывает `os.Getenv` напрямую, тестировать её неудобно: нужно менять
окружение процесса (`t.Setenv` помогает, но такие тесты нельзя запускать параллельно). Решение —
та же инъекция зависимостей: передать функцию чтения переменной параметром.

```go
package config

import (
	"fmt"
	"strconv"
	"time"
)

type Config struct {
	Addr     string
	DSN      string
	Timeout  time.Duration
	MaxConns int
}

// Load собирает конфигурацию. В main: config.Load(os.Getenv).
func Load(getenv func(string) string) (Config, error) {
	cfg := Config{
		Addr:     ":8080",
		Timeout:  5 * time.Second,
		MaxConns: 10,
	}
	if v := getenv("APP_ADDR"); v != "" {
		cfg.Addr = v
	}
	cfg.DSN = getenv("APP_DSN")
	if cfg.DSN == "" {
		return Config{}, fmt.Errorf("APP_DSN is required")
	}
	if v := getenv("APP_TIMEOUT"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return Config{}, fmt.Errorf("APP_TIMEOUT: %w", err)
		}
		cfg.Timeout = d
	}
	if v := getenv("APP_MAX_CONNS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return Config{}, fmt.Errorf("APP_MAX_CONNS must be a positive integer, got %q", v)
		}
		cfg.MaxConns = n
	}
	return cfg, nil
}
```

Тест превращает обычную `map` в функцию:

```go
func TestLoad(t *testing.T) {
	env := map[string]string{"APP_DSN": "postgres://localhost/test"}
	cfg, err := Load(func(k string) string { return env[k] })
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != ":8080" {
		t.Errorf("Addr = %q", cfg.Addr)
	}
}
```

Обрати внимание: сигнатура `func(string) string` совпадает с `os.Getenv`, поэтому в `main`
передаём `os.Getenv` без всяких обёрток. Функции в Go — значения первого класса, и маленький
функциональный тип часто удобнее интерфейса из одного метода.

### Флаги: пакет `flag`

```go
package main

import (
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {
	addr := flag.String("addr", envOr("APP_ADDR", ":8080"), "адрес HTTP-сервера")
	timeout := flag.Duration("timeout", 5*time.Second, "таймаут запросов")
	verbose := flag.Bool("v", false, "подробный вывод")
	flag.Parse()

	fmt.Println(*addr, *timeout, *verbose, flag.Args())
}

func envOr(key, def string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return def
}
```

```
$ go run . -addr :9000 -timeout 2s -v extra args
:9000 2s true [extra args]
```

Значение по умолчанию флага берётся из env — так и получается приоритет «флаг > env > default».
`flag` автоматически генерирует справку (`-h`) и понимает форматы `-flag value`, `-flag=value`,
а одинарный и двойной дефис равноправны (`-addr` и `--addr` — одно и то же).

Две особенности пакета `flag`, о которых часто не знают:

- **Булевы флаги не принимают значение через пробел.** `-v false` означает «`-v` включён, а
  `false` — первый позиционный аргумент». Выключить можно только так: `-v=false`.
- **Разбор останавливается на первом позиционном аргументе** (или на `--`). В примере выше
  `extra args` попали в `flag.Args()`; флаг, написанный *после* них, тоже стал бы обычным
  аргументом, а не флагом.

> ✅ **Идиома.** Для тестируемости используй `flag.NewFlagSet` вместо глобального `flag.CommandLine`
> и передавай `args []string` в функцию `run(args []string, getenv func(string) string, stdout io.Writer) error`.
> Тогда весь `main` можно протестировать как обычную функцию — этот приём популярен благодаря
> статье Мэта Райера «How I write HTTP services in Go».

> ⚠️ **Частая ошибка: секреты в логах.** Не логируй структуру конфигурации целиком при старте — в
> ней пароль базы в DSN. Либо логируй выборочно, либо реализуй для секретного типа интерфейс
> `slog.LogValuer` (см. следующий раздел).

Для сложных конфигураций есть библиотеки (`kelseyhightower/envconfig`, `caarlos0/env` — читают env
в структуру по тегам; `spf13/viper` — «комбайн» для файлов, env и флагов). Но 50 строк явного кода,
как выше, часто проще любой зависимости.

---

## 19.3. Логирование: `log/slog`

### Зачем структурные логи

Классический пакет `log` пишет строки:

```
2025/03/01 12:00:00 user 42 created note 17 in 3ms
```

Человеку читать удобно, а машине — нет. Когда сервис пишет миллион строк в час, логи читают не
глазами, а системами вроде Loki, Elasticsearch, CloudWatch, и там хочется искать «все запросы
пользователя 42 со статусом 500». Для этого нужны **структурные логи**: сообщение + набор
пар ключ–значение.

```json
{"time":"2025-03-01T12:00:00Z","level":"INFO","msg":"note created","user_id":42,"note_id":17,"duration_ms":3}
```

С Go 1.21 структурное логирование есть в стандартной библиотеке — пакет `log/slog`. До этого
использовали сторонние `zap`, `zerolog`, `logrus`; в новом коде начинай со `slog`.

### Устройство: Logger, Handler, Record

```
logger.Info("msg", "k", v)   ──►   Record{Time, Level, Msg, Attrs}   ──►   Handler
      (API для вызова)                     (одна запись)                (формат и куда писать)
```

- **`*slog.Logger`** — то, с чем ты работаешь: методы `Debug`, `Info`, `Warn`, `Error`, `Log`,
  `LogAttrs`, `With`, `WithGroup` и их варианты с контекстом (`InfoContext` и т.д.). Логгер —
  тонкая обёртка: сам он ничего не форматирует.
- **`slog.Handler`** — интерфейс, который решает, *как* и *куда* писать запись. В стандартной
  библиотеке два готовых хендлера: `TextHandler` (`key=value`) и `JSONHandler`.
- **`slog.Record`** — одна запись лога: время, уровень, сообщение, PC вызова и атрибуты.

Интерфейс `Handler` состоит из четырёх методов:

```go
type Handler interface {
	Enabled(context.Context, Level) bool   // писать ли запись этого уровня вообще?
	Handle(context.Context, Record) error  // записать одну запись
	WithAttrs(attrs []Attr) Handler        // новый хендлер с «вшитыми» атрибутами (для Logger.With)
	WithGroup(name string) Handler         // новый хендлер, где следующие атрибуты — в группе
}
```

`Logger.Info` сначала спрашивает `Enabled` и, только если уровень включён, собирает `Record` и
вызывает `Handle`. Поэтому отключённый `Debug` стоит очень дёшево. Настраиваются стандартные
хендлеры через `*slog.HandlerOptions`: `Level` (минимальный уровень), `AddSource` (добавлять
`source` — файл и строку вызова) и `ReplaceAttr` (функция-фильтр для каждого атрибута).

```go
package main

import (
	"log/slog"
	"os"
)

func main() {
	text := slog.New(slog.NewTextHandler(os.Stdout, nil))
	text.Info("server started", "addr", ":8080", "workers", 4)

	json := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	json.Info("server started", "addr", ":8080", "workers", 4)
}
```

```
time=2025-03-01T12:00:00.123+03:00 level=INFO msg="server started" addr=:8080 workers=4
{"time":"2025-03-01T12:00:00.123456789+03:00","level":"INFO","msg":"server started","addr":":8080","workers":4}
```

(Время у тебя, разумеется, будет своё. Обрати внимание на формат: `TextHandler` пишет время по
RFC 3339 с миллисекундами, а `JSONHandler` — в формате `time.RFC3339Nano`, то есть с точностью до
наносекунд и без хвостовых нулей.)

Правило выбора простое: **TextHandler — для локальной разработки, JSONHandler — для продакшена**,
где логи читает машина.

### Уровни

В `slog` четыре стандартных уровня: `LevelDebug` (-4), `LevelInfo` (0), `LevelWarn` (4),
`LevelError` (8). Числа выбраны с промежутками, чтобы можно было вставить свои уровни
(например, `Trace = -8`). Хендлер отбрасывает записи ниже минимального уровня:

```go
h := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelWarn})
logger := slog.New(h)
logger.Info("не попадёт в вывод")
logger.Warn("попадёт")
```

Уровень можно менять **на лету** через `slog.LevelVar` — например, по сигналу или через админский
эндпоинт, чтобы включить debug-логи на работающем сервисе:

```go
var level slog.LevelVar // нулевое значение — LevelInfo
logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: &level}))
logger.Debug("скрыто")
level.Set(slog.LevelDebug)
logger.Debug("теперь видно")
```

Почему это работает? Поле `HandlerOptions.Level` имеет тип `slog.Leveler` — интерфейс с одним
методом `Level() Level`. Его реализует и сам `slog.Level` (фиксированный уровень), и
`*slog.LevelVar` — переменная, которую можно безопасно менять из любой горутины (внутри — атомик).
Хендлер спрашивает текущий уровень при каждой записи.

> ⚠️ **Частая ошибка.** Передать `Level: level` вместо `Level: &level`. Метод `Level()` объявлен у
> `*LevelVar`, так что значение `LevelVar` интерфейсу `Leveler` не удовлетворяет — это ошибка
> компиляции. Хуже вариант — `Level: level.Level()`: компилируется, но фиксирует уровень на момент
> создания, и `level.Set` потом ни на что не влияет.

Если вычисление атрибутов для отладочной записи само по себе дорогое, сначала спроси логгер:

```go
if logger.Enabled(ctx, slog.LevelDebug) {
	logger.DebugContext(ctx, "state dump", "state", expensiveDump())
}
```

Как выбирать уровень:

| Уровень | Когда | Пример |
|---|---|---|
| Debug | детали для отладки, в проде обычно выключены | «SQL: SELECT ...», «cache miss key=...» |
| Info | значимые нормальные события | «server started», «order created» |
| Warn | что-то странное, но сервис справился | «retrying request», «deprecated API used» |
| Error | операция не выполнена, нужна реакция | «failed to charge card» |

### Атрибуты

Пары ключ–значение можно передавать двумя способами:

```go
// 1. Чередованием ключей и значений — коротко, но без проверки типов.
logger.Info("payment", "user_id", 42, "amount", 99.90)

// 2. Типизированными атрибутами — без упаковки в any, быстрее.
logger.LogAttrs(ctx, slog.LevelInfo, "payment",
	slog.Int("user_id", 42),
	slog.Float64("amount", 99.90),
)
```

> ⚠️ **Частая ошибка.** Нечётное число аргументов: `logger.Info("x", "user_id")`. slog не упадёт,
> а запишет `!BADKEY=user_id`. `go vet` (анализатор `slog`) ловит такие ошибки — ещё одна причина
> запускать vet в CI.

Атрибуты можно группировать:

```go
logger.Info("request",
	slog.Group("http", slog.String("method", "GET"), slog.Int("status", 200)),
)
// JSON: {"msg":"request","http":{"method":"GET","status":200}}
```

### `With`: логгер с контекстными атрибутами

`logger.With(attrs...)` возвращает **новый** логгер, который добавляет атрибуты к каждой записи.
Исходный логгер не меняется.

```go
base := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", "billing")

reqLogger := base.With("request_id", "abc-123", "user_id", 42)
reqLogger.Info("charge started")
reqLogger.Info("charge finished", "amount", 100)
```

```
{"time":"...","level":"INFO","msg":"charge started","service":"billing","request_id":"abc-123","user_id":42}
{"time":"...","level":"INFO","msg":"charge finished","service":"billing","request_id":"abc-123","user_id":42,"amount":100}
```

> 🔍 **Под капотом.** `With` не просто запоминает атрибуты: он вызывает `Handler.WithAttrs`, и
> стандартные `TextHandler`/`JSONHandler` **заранее сериализуют** их в байты. При каждой записи
> эти байты просто копируются в вывод. Поэтому `With` выгоднее, чем передавать одни и те же
> атрибуты в каждый вызов. (Это деталь реализации стандартных хендлеров; сторонний хендлер может
> устроить `WithAttrs` как угодно.)

### `WithGroup`: пространство имён для атрибутов

`slog.Group(...)` группирует атрибуты одной записи. А `logger.WithGroup("name")` возвращает логгер,
у которого **все последующие** атрибуты — и из `With` после него, и из каждого вызова — попадают в
группу `name`. Это удобно, когда библиотека или подсистема получает логгер снаружи и не должна
конфликтовать с чужими ключами:

```go
package main

import (
	"log/slog"
	"os"
)

func main() {
	opts := &slog.HandlerOptions{
		// Убираем время, чтобы вывод был воспроизводимым.
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey && len(groups) == 0 {
				return slog.Attr{} // пустой Attr хендлер пропускает
			}
			return a
		},
	}
	base := slog.New(slog.NewJSONHandler(os.Stdout, opts)).With("service", "billing")

	db := base.WithGroup("db").With("driver", "pgx")
	db.Info("query done", "rows", 3, "ms", 12)

	text := slog.New(slog.NewTextHandler(os.Stdout, opts)).WithGroup("db")
	text.Info("query done", "rows", 3)
}
```

```
{"level":"INFO","msg":"query done","service":"billing","db":{"driver":"pgx","rows":3,"ms":12}}
level=INFO msg="query done" db.rows=3
```

Атрибут `service` был добавлен **до** `WithGroup`, поэтому остался на верхнем уровне. В JSON
группа — вложенный объект, в тексте — префикс ключа через точку. Стандартные атрибуты (`time`,
`level`, `msg`) в группу не попадают никогда.

### Логгер в контексте

Как передать логгер с `request_id` из middleware в глубину — в сервис и репозиторий? Есть два
подхода.

**1. Явно** — логгер как зависимость структуры (как в `note.Service` выше). Просто и прозрачно, но
атрибуты конкретного запроса так не передать.

**2. Через `context.Context`.** Middleware кладёт логгер с атрибутами запроса в контекст, а код
ниже достаёт его:

```go
package logctx

import (
	"context"
	"log/slog"
)

type ctxKey struct{}

func With(ctx context.Context, l *slog.Logger) context.Context {
	return context.WithValue(ctx, ctxKey{}, l)
}

func From(ctx context.Context) *slog.Logger {
	if l, ok := ctx.Value(ctxKey{}).(*slog.Logger); ok {
		return l
	}
	return slog.Default()
}
```

Middleware:

```go
func requestLogger(base *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			id = newRequestID()
		}
		l := base.With("request_id", id, "method", r.Method, "path", r.URL.Path)
		start := time.Now()
		next.ServeHTTP(w, r.WithContext(logctx.With(r.Context(), l)))
		l.Info("request done", "duration", time.Since(start))
	})
}
```

Ключ контекста — **неэкспортируемый тип** `ctxKey struct{}`. Если бы ключом была строка
`"logger"`, любой другой пакет мог бы случайно положить в контекст значение с тем же ключом.
Пустая структура к тому же не занимает памяти.

> ✅ **Идиома.** Хранить логгер в контексте — допустимое и распространённое исключение из правила
> «не клади зависимости в context». Но не злоупотребляй: база данных, конфигурация, сервисы в
> контексте — это анти-паттерн (скрытые зависимости). Логгер и трейсинг — «сквозная
> функциональность», им туда можно.

### Свой Handler: атрибуты из контекста

Альтернатива логгеру в контексте — свой `slog.Handler`, который достаёт атрибуты (например,
`request_id`) из контекста, переданного в `InfoContext(ctx, ...)`. Тогда во всём коде используется
один обычный логгер, а атрибуты запроса подмешиваются автоматически. Своё «с нуля» писать не
нужно — достаточно **обернуть** готовый хендлер (паттерн «декоратор»):

```go
package main

import (
	"context"
	"log/slog"
	"os"
)

type requestIDKey struct{}

// ContextHandler добавляет request_id из контекста к каждой записи.
type ContextHandler struct {
	slog.Handler // встраивание: Enabled и др. делегируются внутреннему хендлеру
}

func (h ContextHandler) Handle(ctx context.Context, r slog.Record) error {
	if id, ok := ctx.Value(requestIDKey{}).(string); ok {
		r.AddAttrs(slog.String("request_id", id))
	}
	return h.Handler.Handle(ctx, r)
}

// WithAttrs и WithGroup обязаны вернуть снова ContextHandler — иначе после
// logger.With(...) обёртка «потеряется» и request_id перестанет добавляться.
func (h ContextHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return ContextHandler{h.Handler.WithAttrs(attrs)}
}

func (h ContextHandler) WithGroup(name string) slog.Handler {
	return ContextHandler{h.Handler.WithGroup(name)}
}

func main() {
	opts := &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey && len(groups) == 0 {
				return slog.Attr{}
			}
			return a
		},
	}
	logger := slog.New(ContextHandler{slog.NewJSONHandler(os.Stdout, opts)})

	ctx := context.WithValue(context.Background(), requestIDKey{}, "abc-123")
	logger.InfoContext(ctx, "charge started", "amount", 100)
	logger.With("user_id", 42).InfoContext(ctx, "charge finished")
	logger.Info("no context") // context.Background() — request_id нет
}
```

```
{"level":"INFO","msg":"charge started","amount":100,"request_id":"abc-123"}
{"level":"INFO","msg":"charge finished","user_id":42,"request_id":"abc-123"}
{"level":"INFO","msg":"no context"}
```

> ⚠️ **Частая ошибка.** Вызывать `logger.Info(...)` вместо `logger.InfoContext(ctx, ...)`. Методы
> без `Context` передают хендлеру `context.Background()`, и хендлер ничего из контекста запроса не
> увидит. В коде, где есть `ctx`, используй контекстные методы.

> 🔍 **Под капотом.** `Record` передаётся в `Handle` **по значению**, но внутри у него срез
> атрибутов, разделяемый с копиями. Если хендлер хочет изменить запись и потом передать её дальше
> **нескольким** получателям или сохранить, нужен `r.Clone()`. В примере выше `AddAttrs` на
> локальной копии безопасен, потому что запись уходит только в один внутренний хендлер.
> Собственные хендлеры удобно проверять пакетом `testing/slogtest` (Go 1.21): он прогоняет набор
> контрактных тестов на соответствие правилам `slog`.

### `slog.Default` и интеграция со старым `log`

```go
slog.SetDefault(logger)
slog.Info("через пакетную функцию") // использует default-логгер
log.Println("старый log тоже теперь идёт через slog-хендлер")
```

`SetDefault` перенаправляет и вывод классического пакета `log` — удобно, когда сторонние
библиотеки пишут через `log.Printf`. Такие строки идут в хендлер с уровнем `Info`; поменять его
можно функцией `slog.SetLogLoggerLevel` (Go 1.22). Пакетные функции `slog.Info`, `slog.Debug`,
`slog.InfoContext` и т.д. всегда пишут через текущий default-логгер.

А что, если `SetDefault` не вызывали? Тогда default-логгер slog сам пишет **через пакет `log`**, в
привычном текстовом виде: `2025/03/01 12:00:00 INFO server started addr=:8080`. Уровень Debug при
этом отбрасывается.

> ⚠️ **Частая ошибка.** Вызывать `slog.SetDefault` в библиотеке или в тестах, которые идут
> параллельно. Default-логгер — глобальное состояние процесса. Его настраивает только `main`;
> библиотеки принимают `*slog.Logger` параметром (или берут `slog.Default()`, если не передали).

### Тихий логгер для тестов: `DiscardHandler`

В тестах часто нужен логгер, который никуда не пишет. С **Go 1.24** для этого есть готовый
`slog.DiscardHandler`: его `Enabled` всегда возвращает `false`, так что записи даже не собираются.

```go
logger := slog.New(slog.DiscardHandler) // Go 1.24+
```

Модуль курса объявляет `go 1.23`, и `go vet` (анализатор `stdversion`) честно предупредит:
`slog.DiscardHandler requires go1.24 or later (module is go1.23)`. Для Go 1.21–1.23 эквивалент —
хендлер, пишущий в `io.Discard`:

```go
logger := slog.New(slog.NewTextHandler(io.Discard, nil)) // работает с Go 1.21
```

Он чуть дороже (записи форматируются и выбрасываются), но для тестов это неважно.

> 🔍 **Под капотом.** Компилятор не запрещает использовать API новее версии из `go.mod`: если
> установлен Go 1.24+, программа с `slog.DiscardHandler` соберётся. Но строка `go 1.23` обещает,
> что модуль собирается Go 1.23, — а там этого идентификатора нет. Именно это и проверяет vet.
> Более поздние дополнения `slog`, которые тоже требуют поднять версию в `go.mod`:
> `slog.GroupAttrs` и `Record.Source` (Go 1.25), `slog.NewMultiHandler` — хендлер, рассылающий
> запись в несколько хендлеров (Go 1.26).

### Скрытие секретов: `LogValuer`

Интерфейс `slog.LogValuer` — один метод `LogValue() slog.Value`. Если значение атрибута его
реализует, хендлер вызывает `LogValue` и пишет результат вместо исходного значения:

```go
package main

import (
	"log/slog"
	"os"
)

type Password string

func (Password) LogValue() slog.Value { return slog.StringValue("[REDACTED]") }

type User struct {
	ID    int64
	Email string
	Pass  Password
}

// LogValue выбирает, какие поля User попадут в лог: группа из двух полей.
func (u User) LogValue() slog.Value {
	return slog.GroupValue(slog.Int64("id", u.ID), slog.String("email", u.Email))
}

func main() {
	opts := &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey && len(groups) == 0 {
				return slog.Attr{}
			}
			return a
		},
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, opts))
	logger.Info("login", "user", "anya", "password", Password("qwerty"))
	logger.Info("signup", "user", User{ID: 7, Email: "anya@example.com", Pass: "qwerty"})
}
```

```
{"level":"INFO","msg":"login","user":"anya","password":"[REDACTED]"}
{"level":"INFO","msg":"signup","user":{"id":7,"email":"anya@example.com"}}
```

Тип сам решает, как он выглядит в логах, — и об этом не нужно помнить в каждом месте вызова.
Второе достоинство: `LogValue` вызывается **лениво**, только если запись действительно пишется.
Поэтому `LogValuer` годится и для дорогих в вычислении значений: на отключённом уровне Debug
они не вычисляются вовсе.

Ещё один инструмент — `HandlerOptions.ReplaceAttr`: функция, через которую проходит каждый атрибут
(в примере выше мы убираем им время). Через неё можно переименовать ключи (`msg` → `message`
для своей системы логов), замаскировать поля по имени (`password`, `token`), убрать время в тестах.

### Правила хорошего логирования

1. **Логируй ошибку один раз** — там, где её обрабатываешь, а не на каждом уровне при пробросе.
   Иначе одна ошибка даст пять одинаковых строк. На промежуточных уровнях оборачивай:
   `fmt.Errorf("load user: %w", err)`.
2. **Сообщение — константа, данные — в атрибутах.** `logger.Info("user created", "id", id)`, а не
   `logger.Info(fmt.Sprintf("user %d created", id))`. Константные сообщения легко искать и
   группировать.
3. **Не логируй персональные данные и секреты** (пароли, токены, номера карт, email — в зависимости
   от требований).
4. **Не логируй в горячих циклах на уровне Info.** Логи стоят денег: и CPU, и хранилища.

---

## 19.4. Работа с базами данных: `database/sql`

### Архитектура

Пакет `database/sql` — это **общий интерфейс** к SQL-базам. Сам он не умеет разговаривать ни с
PostgreSQL, ни с MySQL. Протокол конкретной базы реализует **драйвер** — сторонний пакет, который
регистрирует себя в `database/sql`:

```go
import (
	"database/sql"

	_ "github.com/jackc/pgx/v5/stdlib" // регистрирует драйвер "pgx"
)

db, err := sql.Open("pgx", "postgres://user:pass@localhost:5432/notes?sslmode=disable")
```

Импорт с подчёркиванием (blank import) нужен ради побочного эффекта: функция `init()` пакета
драйвера вызывает `sql.Register("pgx", ...)`. Сам пакет мы напрямую не используем.

Популярные драйверы:

| База | Драйвер | Заметки |
|---|---|---|
| PostgreSQL | `github.com/jackc/pgx/v5` | де-факто стандарт; есть и `stdlib`-адаптер, и собственный быстрый API |
| MySQL | `github.com/go-sql-driver/mysql` | |
| SQLite | `modernc.org/sqlite` | чистый Go, работает с `CGO_ENABLED=0` |
| SQLite | `github.com/mattn/go-sqlite3` | обёртка над C-библиотекой, требует cgo |

> В коде этого курса нет внешних зависимостей, поэтому примеры ниже используют только
> `database/sql` и компилируются без драйвера. Запускать их нужно в своём проекте, добавив драйвер
> через `go get`.

### `sql.DB` — это пул, а не соединение

Самое важное, что нужно понять: **`*sql.DB` — не одно соединение, а пул соединений**, безопасный для
конкурентного использования.

- `sql.Open` **не подключается** к базе. Он лишь проверяет аргументы и создаёт объект пула.
  Соединения открываются лениво, при первом запросе. Чтобы проверить доступность базы при старте,
  вызови `db.PingContext(ctx)`.
- `*sql.DB` создаётся **один раз** на всё приложение и живёт до его завершения. Открывать `sql.Open`
  на каждый запрос — грубая ошибка: каждый раз создаётся новый пул и новые TCP-соединения.
- Каждый запрос берёт свободное соединение из пула, выполняется и возвращает соединение обратно.

Настройки пула:

```go
db.SetMaxOpenConns(25)                  // максимум соединений (по умолчанию 0 — без ограничения!)
db.SetMaxIdleConns(25)                  // сколько простаивающих держать открытыми (по умолчанию 2)
db.SetConnMaxLifetime(30 * time.Minute) // максимальный возраст соединения (по умолчанию — вечно)
db.SetConnMaxIdleTime(5 * time.Minute)  // закрывать простаивающие дольше (Go 1.15; по умолчанию — никогда)
```

| Настройка | По умолчанию | Зачем менять |
|---|---|---|
| `SetMaxOpenConns(n)` | 0 — без ограничения | защитить базу от лавины соединений |
| `SetMaxIdleConns(n)` | 2; `n <= 0` — не держать простаивающих вовсе | при нагрузке 2 мало: соединения постоянно закрываются и открываются заново |
| `SetConnMaxLifetime(d)` | 0 — соединение живёт вечно | балансировщики и прокси (PgBouncer, облачные LB) рвут старые соединения; после переключения реплики пул «переедет» на новый хост |
| `SetConnMaxIdleTime(d)` | 0 — не закрывать по простою | после пика нагрузки освободить лишние соединения |

Две тонкости. `MaxIdleConns` не может превышать `MaxOpenConns`: если задать больше, пул молча
уменьшит его до `MaxOpenConns`. А если оставить `MaxIdleConns` = 2 при `MaxOpenConns` = 25, то под
нагрузкой лишние соединения после каждого запроса будут закрываться и тут же открываться снова
(в `db.Stats()` растёт `MaxIdleClosed`) — поэтому обычно оба значения задают одинаковыми.

> ⚠️ **Частая ошибка.** Оставить `MaxOpenConns` по умолчанию (0 = без ограничения). Под нагрузкой
> сервис откроет тысячи соединений, и PostgreSQL (у которого по умолчанию `max_connections = 100`)
> начнёт отказывать всем — включая другие сервисы. Всегда ограничивай пул, помня, что запущено
> несколько экземпляров сервиса: 10 подов × 25 соединений = 250.

> 🔍 **Под капотом.** Когда все `MaxOpenConns` соединений заняты, следующий запрос **ждёт** в
> очереди, пока соединение не освободится (или пока не отменят его контекст — тогда запрос вернёт
> ошибку контекста). Статистику пула возвращает `db.Stats()` (тип `sql.DBStats`): `OpenConnections`,
> `InUse`, `Idle`, `WaitCount` (сколько раз ждали), `WaitDuration` (сколько ждали суммарно),
> `MaxIdleClosed`, `MaxLifetimeClosed` и др. Её полезно выводить в метрики: растущий `WaitDuration` —
> верный признак того, что пул мал или соединения где-то «утекают».

Иногда нужно **одно и то же** соединение для нескольких запросов вне транзакции — например,
`SET search_path`, временная таблица или advisory-блокировка, которые живут в рамках сессии. Для
этого есть `db.Conn(ctx)`: он забирает соединение из пула в монопольное пользование до вызова
`conn.Close()` (который возвращает его обратно в пул). Через обычный `db` два запроса подряд могут
уйти по разным соединениям.

### Запросы: `QueryContext`, `QueryRowContext`, `ExecContext`

Есть три основных метода, и у каждого есть вариант с контекстом — **всегда используй варианты с
`Context`**, чтобы запрос отменялся вместе с HTTP-запросом или по таймауту.

**`ExecContext`** — для запросов, не возвращающих строки (INSERT, UPDATE, DELETE):

```go
func archiveOld(ctx context.Context, db *sql.DB, before time.Time) (int64, error) {
	res, err := db.ExecContext(ctx,
		`UPDATE notes SET archived = true WHERE created_at < $1 AND NOT archived`, before)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
```

`sql.Result` даёт два метода: `RowsAffected()` и `LastInsertId()`. Поддержка зависит от драйвера:
например, драйвер PostgreSQL `LastInsertId` не поддерживает (там используют `RETURNING id`, см.
раздел про Repository), а MySQL и SQLite — поддерживают.

> ⚠️ **Частая ошибка.** Выполнять `INSERT`/`UPDATE` через `QueryContext` и игнорировать `*sql.Rows`:
> `_, err := db.QueryContext(ctx, "UPDATE ...")`. Незакрытые `Rows` держат соединение, и пул
> «утекает». Для запросов без результата — только `ExecContext`.

**`QueryRowContext`** — для запроса, который вернёт не больше одной строки:

```go
func getNote(ctx context.Context, db *sql.DB, id int64) (Note, error) {
	var n Note
	err := db.QueryRowContext(ctx,
		`SELECT id, owner_id, title, body, created_at FROM notes WHERE id = $1`, id,
	).Scan(&n.ID, &n.OwnerID, &n.Title, &n.Body, &n.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Note{}, ErrNotFound
	}
	if err != nil {
		return Note{}, fmt.Errorf("get note %d: %w", id, err)
	}
	return n, nil
}
```

`QueryRowContext` возвращает только `*sql.Row`, без ошибки: любая ошибка запроса откладывается до
`Scan` (а с Go 1.15 её можно получить и без сканирования — методом `row.Err()`). Если строк нет,
`Scan` возвращает **`sql.ErrNoRows`**. Это не «настоящая» ошибка, а нормальная ситуация, которую
репозиторий переводит в доменную `ErrNotFound`. Так слой выше не зависит от `database/sql`. Если
строк больше одной, `Scan` берёт первую, а остальные отбрасывает — ошибки не будет. `Row`
закрывается сам внутри `Scan`, поэтому `Scan` нужно вызвать обязательно: без него соединение не
вернётся в пул.

> ⚠️ **Частая ошибка.** Сравнивать `err == sql.ErrNoRows` после того, как ошибку обернули
> (`fmt.Errorf("...: %w", err)`). Сравнение `==` с обёрнутой ошибкой ложно — используй
> `errors.Is(err, sql.ErrNoRows)`. Линтер `errorlint` находит такие места.

**Что даёт контекст.** Если контекст отменён или истёк его дедлайн, `database/sql` перестаёт ждать
свободное соединение и возвращает ошибку контекста, а драйвер (если умеет) прерывает выполнение
запроса на стороне базы. Отменённый контекст, переданный в `BeginTx`, **откатывает транзакцию**
автоматически, а у `Rows` — закрывает их.

**`QueryContext`** — для нескольких строк:

```go
func listNotes(ctx context.Context, db *sql.DB, ownerID int64, limit int) ([]Note, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT id, owner_id, title, body, created_at
		   FROM notes
		  WHERE owner_id = $1
		  ORDER BY created_at DESC
		  LIMIT $2`, ownerID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close() // ОБЯЗАТЕЛЬНО: иначе соединение не вернётся в пул

	var notes []Note
	for rows.Next() {
		var n Note
		if err := rows.Scan(&n.ID, &n.OwnerID, &n.Title, &n.Body, &n.CreatedAt); err != nil {
			return nil, err
		}
		notes = append(notes, n)
	}
	// rows.Next() вернул false: либо строки кончились, либо произошла ошибка.
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return notes, nil
}
```

Три обязательных элемента: `defer rows.Close()`, цикл `rows.Next()` + `Scan`, проверка `rows.Err()`
после цикла.

> ⚠️ **Частая ошибка: забытый `rows.Close()`.** Пока `rows` не закрыты (или не прочитаны до конца),
> соединение занято. Забудь `Close` в функции, которая выходит по ошибке посреди цикла, — и через
> некоторое время пул исчерпается, а все запросы встанут в очередь навсегда. Линтеры `sqlclosecheck`
> и `rowserrcheck` в golangci-lint ловят это.

> 🔍 **Под капотом.** Когда `rows.Next()` возвращает `false` (данные кончились или ошибка), `Rows`
> закрываются автоматически и соединение возвращается в пул. `Close` идемпотентен — повторный вызов
> безопасен. Поэтому `defer rows.Close()` ничего не стоит при нормальном проходе до конца, а
> спасает именно ранние выходы: `return` из середины цикла, ошибку `Scan`, `break`.

> ⚠️ **Частая ошибка: забытый `rows.Err()`.** Если соединение оборвалось посреди чтения, `Next()`
> вернёт `false`, и без проверки `rows.Err()` функция молча вернёт неполный список как успешный.

### `Scan` и типы

`Scan` принимает **указатели** и конвертирует значения столбцов в типы Go: `int64`, `float64`,
`bool`, `[]byte`, `string`, `time.Time`, а также в любые типы, реализующие интерфейс `sql.Scanner`.
Число аргументов должно совпадать с числом столбцов, иначе — ошибка
`sql: expected 5 destination arguments in Scan, not 4`. Конвертация проверяется: если в столбце
`"abc"`, а приёмник `*int64`, `Scan` вернёт ошибку, а не ноль.

> ⚠️ **Частая ошибка.** Сохранять `sql.RawBytes` после следующего `rows.Next()`. `Scan` в
> `*[]byte` всегда копирует данные, а `*sql.RawBytes` (оптимизация без копирования) — нет: это
> ссылка на внутренний буфер драйвера, который перезапишется следующей строкой. С `RawBytes`
> работают только до следующего `Next`/`Close`, а если значение нужно дольше — копируют.

> ✅ **Идиома.** Перечисляй столбцы явно, а не `SELECT *`. Если кто-то добавит столбец в таблицу,
> `SELECT *` вернёт на один столбец больше, и `Scan` упадёт с ошибкой. Явный список ещё и
> документирует, что код ожидает.

### NULL-значения

Если столбец может быть `NULL`, сканирование в `string` упадёт: `converting NULL to string is
unsupported`. Варианты:

```go
// 1. Типы sql.NullXxx: NullString, NullInt64, NullInt32, NullInt16, NullByte,
//    NullFloat64, NullBool, NullTime.
var body sql.NullString
err := row.Scan(&body)
if body.Valid {
	fmt.Println(body.String)
}

// 2. Обобщённый sql.Null[T] (Go 1.22+) — для любого типа: поля V и Valid.
var deletedAt sql.Null[time.Time]
err = row.Scan(&deletedAt)
if deletedAt.Valid {
	fmt.Println("удалена:", deletedAt.V)
}

// 3. Указатель: nil означает NULL.
var parentID *int64
err = row.Scan(&parentID)
```

Все `sql.NullXxx` и `sql.Null[T]` устроены одинаково: значение плюс флаг `Valid` (`false` — NULL).
Они реализуют `sql.Scanner` (для чтения) и `driver.Valuer` (для записи). Исторически типы
появлялись по одному: `NullString`, `NullInt64`, `NullFloat64`, `NullBool` — с самого начала,
`NullInt32` и `NullTime` — в Go 1.13, `NullInt16` и `NullByte` — в Go 1.17, и только в Go 1.22
появился обобщённый `Null[T]`, делающий остальные по сути не нужными в новом коде.

Указатели удобны тем, что так же естественно ложатся в JSON (`null`). Для записи NULL передавай в
запрос `nil`, `sql.NullString{Valid: false}` или `sql.Null[string]{}`.

> ⚠️ **Частая ошибка.** Сериализовать `sql.NullString` в JSON напрямую: получится
> `{"String":"","Valid":false}`, а не `null` — у этих типов нет `MarshalJSON`. На границе с API
> переводи их в указатели или в свои типы.

Ещё один приём — убрать NULL в самом запросе: `SELECT COALESCE(body, '') FROM notes`.

### Плейсхолдеры и SQL-инъекции

Параметры передаются в запрос **отдельно от текста запроса** через плейсхолдеры. `database/sql`
текст запроса не разбирает и передаёт драйверу как есть, поэтому **синтаксис плейсхолдеров
определяет драйвер (и база)**, а не Go:

| База / драйвер | Плейсхолдеры |
|---|---|
| PostgreSQL (`pgx`, `lib/pq`) | `$1`, `$2`, ... (номер можно повторять) |
| MySQL (`go-sql-driver/mysql`) | `?` |
| SQLite | `?`, а также `?NNN`, `:name`, `@name`, `$name` |
| SQL Server (`go-mssqldb`) | `@p1`, `@name` |
| Oracle | `:1`, `:name` |

Именованные параметры передаются через `sql.Named("name", value)`, но поддерживают их не все
драйверы. Поэтому код с SQL не переносится между базами простой сменой драйвера — это одна из причин,
почему инструменты вроде sqlc генерируют код под конкретную базу.

```go
// ❌ ПЛОХО: SQL-инъекция
query := fmt.Sprintf("SELECT id FROM users WHERE email = '%s'", email)
rows, err := db.QueryContext(ctx, query)
```

Если злоумышленник передаст `email = "' OR '1'='1"`, запрос превратится в
`... WHERE email = '' OR '1'='1'` и вернёт всех пользователей. А `'; DROP TABLE users; --` может
сделать что-нибудь похуже.

```go
// ✅ ХОРОШО: значение передаётся отдельно, драйвер/база гарантируют,
// что оно будет воспринято как данные, а не как код.
rows, err := db.QueryContext(ctx, "SELECT id FROM users WHERE email = $1", email)
```

> 🔍 **Под капотом.** С плейсхолдерами текст запроса и значения уходят в базу **раздельно**
> (в PostgreSQL — через extended query protocol: сначала Parse с текстом, потом Bind со значениями).
> База разбирает SQL ещё до того, как увидела значения, поэтому значение физически не может стать
> частью синтаксиса. Это не экранирование кавычек, а принципиально другой механизм.

Плейсхолдеры работают только для **значений**. Имена таблиц, столбцов, направление сортировки
(`ASC`/`DESC`) параметризовать нельзя. Если их нужно выбирать динамически — только через белый
список:

```go
var sortColumns = map[string]string{
	"created": "created_at",
	"title":   "title",
}

col, ok := sortColumns[userInput]
if !ok {
	col = "created_at"
}
query := "SELECT id, title FROM notes ORDER BY " + col // безопасно: col из нашего списка
```

### Транзакции

Транзакция — группа запросов, которая выполняется атомарно: либо все, либо ни одного. Классический
пример — перевод денег: списание и зачисление должны произойти вместе.

```go
func transfer(ctx context.Context, db *sql.DB, from, to int64, amount int64) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	// Rollback после Commit ничего не делает (вернёт sql.ErrTxDone, мы его игнорируем).
	// Зато при любом раннем return или панике транзакция гарантированно откатится.
	defer tx.Rollback()

	var balance int64
	// FOR UPDATE блокирует строку до конца транзакции: никто другой не
	// изменит баланс между нашим чтением и записью.
	err = tx.QueryRowContext(ctx,
		`SELECT balance FROM accounts WHERE id = $1 FOR UPDATE`, from).Scan(&balance)
	if err != nil {
		return fmt.Errorf("read balance: %w", err)
	}
	if balance < amount {
		return ErrInsufficientFunds
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE accounts SET balance = balance - $1 WHERE id = $2`, amount, from); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE accounts SET balance = balance + $1 WHERE id = $2`, amount, to); err != nil {
		return err
	}
	return tx.Commit()
}
```

Ключевые моменты:

1. **`defer tx.Rollback()` сразу после `BeginTx`.** Это гарантирует откат при любом выходе.
2. **Все запросы транзакции — через `tx`, а не через `db`.** Транзакция привязана к одному
   соединению; запрос через `db` уйдёт по другому соединению и окажется **вне** транзакции.
3. **`Commit` — последняя строка.** Его ошибку обязательно вернуть: коммит может не пройти
   (например, конфликт сериализации).
4. Уровень изоляции и режим «только чтение» задаются вторым параметром:
   `db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable, ReadOnly: true})`. `nil` —
   уровень по умолчанию для базы (в PostgreSQL — Read Committed). Если драйвер не поддерживает
   запрошенный уровень, `BeginTx` вернёт ошибку.
5. **Контекст `BeginTx` живёт всю транзакцию.** Если он отменён до `Commit`, `database/sql` сам
   откатит транзакцию, а `Commit` вернёт ошибку. Не передавай в `BeginTx` контекст, который
   отменится раньше, чем ты закончишь работу с `tx`.
6. **`*sql.Tx` — это одно соединение**, поэтому запросы внутри транзакции выполняются строго по
   очереди. Пока не дочитаны (или не закрыты) `Rows` одного запроса, следующий запрос в той же
   транзакции многие драйверы выполнить не дадут (у pgx — ошибка `conn busy`). Не распараллеливай
   работу с одной транзакцией по горутинам.

> ⚠️ **Частая ошибка: дедлок пула.** Внутри транзакции вызвать функцию, которая делает запрос через
> `db`. Если `MaxOpenConns = 1` (или все соединения заняты транзакциями), запрос через `db` будет
> вечно ждать свободное соединение, а транзакция — его результата.

Удобный хелпер, чтобы не повторять шаблон:

```go
func WithTx(ctx context.Context, db *sql.DB, fn func(tx *sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}
```

Упражнение 19.4 строит именно такую модель транзакций для in-memory хранилища.

### Prepared statements

Prepared statement — запрос, разобранный базой один раз и выполняемый многократно с разными
параметрами:

```go
stmt, err := db.PrepareContext(ctx, `INSERT INTO events (kind, payload) VALUES ($1, $2)`)
if err != nil {
	return err
}
defer stmt.Close()

for _, e := range events {
	if _, err := stmt.ExecContext(ctx, e.Kind, e.Payload); err != nil {
		return err
	}
}
```

Когда это нужно? Реже, чем кажется. Драйверы вроде pgx и так кэшируют подготовленные выражения
автоматически, а `*sql.Stmt` в пуле соединений устроен сложно: он лениво переподготавливается на
каждом новом соединении. Prepare имеет смысл для одного и того же запроса в горячем цикле. Для
массовой вставки ещё эффективнее специализированные механизмы (`COPY` в PostgreSQL через
`pgx.CopyFrom`) или многострочный `INSERT ... VALUES (...), (...)`.

> ⚠️ **Частая ошибка.** Подготовить `stmt` и не закрыть его. `*sql.Stmt` держит подготовленные
> выражения на стороне базы на каждом соединении, где его использовали; без `stmt.Close()` они
> копятся. Prepare на каждый запрос (`db.PrepareContext` → один `Exec` → `Close`) — тоже ошибка:
> это три сетевых обращения вместо одного.

### Как устроен драйвер и как тестировать SQL-код без базы

Между `database/sql` и драйвером — интерфейсы пакета `database/sql/driver`: `driver.Driver`
(`Open(dsn)`), `driver.Conn` (соединение), `driver.Rows` (курсор), `driver.Tx` и необязательные
расширения вроде `QueryerContext`/`ExecerContext`/`ConnBeginTx`. Пул, повторные попытки на «битых»
соединениях (`driver.ErrBadConn`), конвертацию типов в `Scan` и закрытие по контексту делает
`database/sql`; драйвер лишь говорит с базой по протоколу.

Отсюда практический приём: для юнит-тестов функций, принимающих `*sql.DB`, можно зарегистрировать
маленький **фейковый драйвер** (`sql.Register("fake", ...)`) прямо в тестовом файле — и проверить,
что код закрывает `Rows` (после вызова `db.Stats().InUse == 0`), проверяет `rows.Err()`,
переводит `sql.ErrNoRows` и откатывает транзакцию. Так устроено упражнение 19.8. Сам SQL при этом не
проверяется — для этого нужны интеграционные тесты на настоящей базе (например, в Docker через
testcontainers-go), которые запускают отдельно (build-тег или `testing.Short()`).

### Инструменты экосистемы

- **Миграции** — версионируемые SQL-скрипты изменения схемы: `golang-migrate/migrate`,
  `pressly/goose`, `atlas`. Миграции хранятся в репозитории (`migrations/0001_init.up.sql`) и
  применяются при деплое отдельной командой или при старте сервиса.
- **sqlc** — пишешь SQL-запросы в `.sql` файлах с комментарием-именем, а sqlc генерирует
  типобезопасный Go-код: структуры и функции с правильными `Scan`. Ошибка в имени столбца
  обнаруживается при генерации, а не в рантайме. Очень популярен в Go-сообществе как альтернатива
  ORM.
- **sqlx** — тонкая надстройка над `database/sql`: сканирование прямо в структуры по тегам `db:"..."`.
- **ORM** (GORM, ent, bun) — существуют и используются, но многие Go-команды предпочитают явный SQL:
  видно, какой именно запрос уходит в базу, проще оптимизировать.

---

## 19.5. Паттерн Repository

**Repository** — объект, который инкапсулирует доступ к хранилищу и предоставляет остальному коду
коллекционно-подобный интерфейс в терминах предметной области: «сохрани пользователя», «найди
пользователя по email». Остальной код не знает, лежат данные в PostgreSQL, в Redis или в `map`.

### Интерфейс и реализация на SQL

```go
package user

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

type User struct {
	ID    int64
	Email string
	Name  string
}

var (
	ErrNotFound       = errors.New("user not found")
	ErrDuplicateEmail = errors.New("email already taken")
)

type Repository interface {
	Create(ctx context.Context, u *User) error
	ByEmail(ctx context.Context, email string) (User, error)
}

// PostgresRepository — реализация на database/sql.
type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Create(ctx context.Context, u *User) error {
	// RETURNING id — способ PostgreSQL вернуть сгенерированный ключ
	// (LastInsertId драйвер pgx не поддерживает).
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO users (email, name) VALUES ($1, $2) RETURNING id`,
		u.Email, u.Name,
	).Scan(&u.ID)
	if err != nil {
		// Нарушение UNIQUE — код 23505. С pgx правильнее проверить через
		// errors.As(err, &pgErr) && pgErr.Code == "23505"; здесь —
		// упрощение без зависимости от драйвера.
		if strings.Contains(err.Error(), "23505") {
			return ErrDuplicateEmail
		}
		return fmt.Errorf("insert user: %w", err)
	}
	return nil
}

func (r *PostgresRepository) ByEmail(ctx context.Context, email string) (User, error) {
	var u User
	err := r.db.QueryRowContext(ctx,
		`SELECT id, email, name FROM users WHERE email = $1`, email,
	).Scan(&u.ID, &u.Email, &u.Name)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("select user: %w", err)
	}
	return u, nil
}
```

Обрати внимание на **перевод ошибок**: `sql.ErrNoRows` → `user.ErrNotFound`, код 23505 →
`user.ErrDuplicateEmail`. Репозиторий — граница, на которой ошибки инфраструктуры становятся
доменными. Сервис проверяет `errors.Is(err, user.ErrNotFound)` и ничего не знает про `database/sql`.

### In-memory реализация

```go
type MemoryRepository struct {
	mu     sync.RWMutex
	users  map[int64]User
	emails map[string]int64
	nextID int64
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{users: map[int64]User{}, emails: map[string]int64{}, nextID: 1}
}

func (r *MemoryRepository) Create(ctx context.Context, u *User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.emails[u.Email]; ok {
		return ErrDuplicateEmail
	}
	u.ID = r.nextID
	r.nextID++
	r.users[u.ID] = *u
	r.emails[u.Email] = u.ID
	return nil
}

func (r *MemoryRepository) ByEmail(ctx context.Context, email string) (User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	id, ok := r.emails[email]
	if !ok {
		return User{}, ErrNotFound
	}
	return r.users[id], nil
}

// Проверка на этапе компиляции: обе реализации удовлетворяют интерфейсу.
var (
	_ Repository = (*PostgresRepository)(nil)
	_ Repository = (*MemoryRepository)(nil)
)
```

Зачем in-memory реализация, если есть настоящая база?

- **Тесты сервисного слоя** выполняются за миллисекунды, параллельно, без Docker.
- **Локальная разработка** и демо без поднятой базы.
- Она **документирует контракт**: какое поведение ожидается от любого хранилища.

Важно, чтобы in-memory версия вела себя **так же**, как настоящая: возвращала те же ошибки,
хранила копии (а не указатели, которые вызывающий может изменить), была потокобезопасной. Хороший
приём — **общий набор контрактных тестов**, который прогоняется на обеих реализациях:

```go
func testRepository(t *testing.T, newRepo func() Repository) {
	t.Run("duplicate email", func(t *testing.T) {
		repo := newRepo()
		_ = repo.Create(context.Background(), &User{Email: "a@b.c"})
		err := repo.Create(context.Background(), &User{Email: "a@b.c"})
		if !errors.Is(err, ErrDuplicateEmail) {
			t.Fatalf("got %v", err)
		}
	})
	// ...
}

func TestMemoryRepository(t *testing.T) {
	testRepository(t, func() Repository { return NewMemoryRepository() })
}

// В интеграционных тестах (с build-тегом или -short) — та же функция
// для PostgresRepository на настоящей базе в Docker (testcontainers-go).
```

> ✅ **Идиома: fake вместо mock.** В Go-сообществе ручные «фейки» (простые рабочие реализации, как
> `MemoryRepository`) обычно предпочитают сгенерированным мокам (`gomock`, `mockery`), которые
> проверяют «был ли вызван метод X с аргументом Y». Тесты на моках хрупкие: они ломаются при любом
> рефакторинге внутренней реализации, даже если поведение не изменилось. Фейк проверяет поведение.

### Транзакции через границу репозитория

Неприятный вопрос: как сервису выполнить две операции разных репозиториев в одной транзакции, если
он не должен знать про `*sql.Tx`? Распространённые решения:

1. **Метод репозитория, выполняющий всю операцию** (`accounts.Transfer(ctx, from, to, amount)`).
   Просто, но бизнес-логика частично утекает в репозиторий.
2. **Unit of Work / `WithTx`**: хранилище предоставляет `WithTx(ctx, func(repos Repos) error) error`,
   внутри которого репозитории работают поверх одной транзакции. Сервис видит только интерфейсы.

```go
type Store interface {
	WithTx(ctx context.Context, fn func(r Repos) error) error
}

type Repos interface {
	Accounts() AccountRepository
	Ledger() LedgerRepository
}
```

Упражнение 19.4 — упрощённая версия второго подхода.

---

## 19.6. Инструменты: Makefile, линтеры, govulncheck

### Makefile и Taskfile

У Go-проекта обычно есть набор повторяющихся команд: собрать, протестировать, прогнать линтер,
собрать Docker-образ. Их принято записывать в `Makefile` — это и документация («как тут всё
запускается»), и автоматизация для CI.

```makefile
APP     := notes-api
VERSION ?= $(shell git describe --tags --always --dirty)
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: build test lint vuln run docker clean

build:
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/$(APP) ./cmd/$(APP)

test:
	go test -race -count=1 ./...

lint:
	golangci-lint run ./...

vuln:
	govulncheck ./...

run:
	go run ./cmd/$(APP)

docker:
	docker build --build-arg VERSION=$(VERSION) -t $(APP):$(VERSION) .

clean:
	rm -rf bin/
```

> ⚠️ **Частая ошибка.** В Makefile команды должны начинаться с **символа табуляции**, а не пробелов.
> Иначе — загадочная ошибка `missing separator`.

Обрати внимание: `-race` требует cgo (детектор гонок — это C/C++-библиотека ThreadSanitizer), а
значит, C-компилятор (исключение — macOS: с Go 1.20 там детектор работает без cgo). В CI на Linux он обычно есть; на Windows без gcc `go test -race` не
запустится.

На Windows `make` не установлен по умолчанию, и синтаксис Makefile неочевиден. Альтернатива —
**Task** (taskfile.dev): написан на Go, кроссплатформенный, конфигурация в YAML:

```yaml
# Taskfile.yml
version: '3'

vars:
  APP: notes-api

tasks:
  build:
    cmds:
      - go build -trimpath -o bin/{{.APP}}{{exeExt}} ./cmd/{{.APP}}
  test:
    cmds:
      - go test -race -count=1 ./...
  lint:
    cmds:
      - golangci-lint run ./...
```

Запуск: `task build`, `task test`.

### Линтеры: `go vet`, staticcheck, golangci-lint

**`go vet`** входит в поставку Go и ищет подозрительные конструкции: неверные форматные строки
`Printf`, копирование `sync.Mutex`, неверные теги структур, ошибки в аргументах `slog`,
недостижимый код, использование API новее версии из `go.mod` (`stdversion`). `go test`
автоматически запускает небольшое подмножество проверок vet (самые надёжные, например `printf`)
и не запускает тесты, если они нашли проблему.

**staticcheck** — самый авторитетный сторонний анализатор: находит баги, устаревшие API, упрощения.

**golangci-lint** — «агрегатор», который запускает десятки линтеров за один проход (параллельно и с
кэшем). Стандарт в индустрии. В марте 2025 вышла **версия 2** с новым форматом конфигурации:
файл `.golangci.yml` (также поддерживаются `.yaml`, `.toml`, `.json`) для v2 обязан содержать
`version: "2"`, иначе v2 откажется его читать:

```yaml
version: "2"

linters:
  # Базовый набор: standard (по умолчанию) = errcheck, govet, ineffassign,
  # staticcheck, unused. Варианты: standard, all, none, fast.
  default: standard
  enable:
    - bodyclose     # незакрытый resp.Body
    - rowserrcheck  # забытый rows.Err()
    - sqlclosecheck # незакрытые rows/stmt
    - errorlint     # сравнение ошибок через == вместо errors.Is
    - gosec         # потенциальные уязвимости
    - revive        # стиль
  settings:         # настройки линтеров (в v1 было linters-settings)
    errcheck:
      check-type-assertions: true
  exclusions:       # исключения (в v1 было issues.exclude-rules)
    rules:
      - path: _test\.go
        linters: [gosec]

formatters:         # форматтеры — отдельный раздел (в v1 были «линтерами»)
  enable:
    - gofmt
    - goimports
```

Что изменилось по сравнению с v1 и почему старые конфиги «вдруг» перестают работать:

- **`linters.default`** вместо пары `disable-all`/`enable-all`: явно выбирается базовый набор
  (`standard`, `all`, `none`, `fast`), к которому добавляют `enable` и из которого убирают `disable`.
- **Форматтеры** (`gofmt`, `gofumpt`, `goimports`, `gci`, `golines`) вынесены в раздел
  `formatters`, а для форматирования кода появилась команда `golangci-lint fmt`.
- `linters-settings` переехали в `linters.settings`, правила исключений — в `linters.exclusions`.
- `gosimple` и `stylecheck` слились со `staticcheck`: в v2 это один линтер `staticcheck`.
- Перевести старый конфиг помогает команда `golangci-lint migrate`.

Запуск: `golangci-lint run ./...`. Важно добавить его в CI, чтобы проверки были обязательными.
Версию golangci-lint в CI фиксируют явно: новые версии добавляют проверки, и «вчера зелёная»
сборка может покраснеть без изменений в коде.

> ✅ **Идиома.** Включай линтеры с первого дня проекта. Добавить golangci-lint в проект с 50 000 строк
> — это неделя исправлений; в новом проекте — бесплатно. В существующем проекте помогает
> `--new-from-rev=origin/main`: линтер сообщает только о проблемах в новом коде.

### Уязвимости в зависимостях: `govulncheck`

Твой код может быть безупречен, но уязвимость в зависимости (или в стандартной библиотеке твоей
версии Go) делает уязвимым и сервис. Официальный инструмент команды Go — **`govulncheck`**:

```bash
go install golang.org/x/vuln/cmd/govulncheck@latest
govulncheck ./...
```

Он сверяет модули из `go.mod` и версию Go с **базой уязвимостей Go** (vuln.go.dev), которую ведёт
команда Go. Главное отличие от «сканеров зависимостей», которые просто сравнивают версии из
`go.sum` со списком CVE, — **анализ достижимости**. В записи базы указано не только, какие версии
модуля уязвимы, но и *какие функции* содержат уязвимость. `govulncheck` строит граф вызовов твоей
программы и сообщает об уязвимости, только если уязвимая функция **реально достижима** из твоего
кода. Если ты импортируешь пакет, но уязвимую функцию не вызываешь (ни прямо, ни косвенно), это не
считается находкой первого уровня — такие случаи видны с флагом `-show verbose`. Шума в отчёте
поэтому на порядок меньше.

```
=== Symbol Results ===

Vulnerability #1: GO-2025-XXXX
    ...
  Example traces found:
    #1: internal/httpapi/server.go:42:15: httpapi.Handler calls http.ServeMux.ServeHTTP ...
  Fixed in: net/http@go1.23.X
```

(Вывод схематичный: номера и версии зависят от твоих зависимостей и версии Go.)

Что важно знать:

- Уязвимости **стандартной библиотеки** тоже находятся — и лечатся обновлением Go, а не
  `go get`. Это сильный аргумент вовремя ставить патч-релизы Go (1.23.x).
- Есть режим проверки готового бинарника: `govulncheck -mode=binary ./bin/app`. Он работает по
  встроенной в бинарник информации о сборке и символам функций, поэтому менее точен, чем анализ
  исходников (не может показать цепочки вызовов от твоего кода).
- Если найдены уязвимости, `govulncheck` завершается с ненулевым кодом — сборку в CI легко сделать
  «красной». Для интеграции с GitHub Code Scanning есть `-format sarif`, для машинной обработки —
  `-format json`; учти, что в этих режимах код выхода всегда 0, и решение «красить» ли сборку
  принимает уже обработчик отчёта.

> ✅ **Идиома.** Запускай `govulncheck ./...` в CI на каждый PR **и** по расписанию (раз в
> сутки): новая уязвимость может появиться в базе, когда твой код не менялся.

---

## 19.7. Сборка: кросс-компиляция, cgo, версия в бинарнике

### Кросс-компиляция: GOOS и GOARCH

Одна из суперспособностей Go — собрать бинарник для любой поддерживаемой платформы **с любой
платформы**, без дополнительных тулчейнов (пока не нужен cgo). Достаточно задать переменные `GOOS`
(операционная система) и `GOARCH` (архитектура):

```bash
# bash / macOS / Linux / Git Bash
GOOS=linux   GOARCH=amd64 go build -o bin/app-linux-amd64   ./cmd/app
GOOS=linux   GOARCH=arm64 go build -o bin/app-linux-arm64   ./cmd/app   # AWS Graviton, Raspberry Pi 4
GOOS=darwin  GOARCH=arm64 go build -o bin/app-darwin-arm64  ./cmd/app   # Mac на Apple Silicon
GOOS=windows GOARCH=amd64 go build -o bin/app.exe           ./cmd/app
```

```powershell
# PowerShell
$env:GOOS = "linux"; $env:GOARCH = "amd64"; go build -o bin/app ./cmd/app
Remove-Item Env:GOOS, Env:GOARCH
```

Полный список платформ: `go tool dist list`. Текущие значения: `go env GOOS GOARCH`. Для некоторых
архитектур есть уточняющие переменные: `GOAMD64=v1..v4` (Go 1.18; минимальный уровень набора
инструкций x86-64, по умолчанию `v1` — работает на любом x86-64), `GOARM` для 32-битного ARM.

Код под конкретную платформу выделяется **build-ограничениями** или суффиксами имён файлов:
`file_linux.go`, `file_windows.go`, `file_arm64.go` компилируются только на своей платформе;
в начале файла можно написать `//go:build linux && amd64` (строка — до `package`, после неё —
пустая строка).

### `CGO_ENABLED=0` и статические бинарники

**cgo** — механизм вызова C-кода из Go. По умолчанию cgo включён при сборке для своей платформы,
если в системе найден C-компилятор (с Go 1.20: нет компилятора в `PATH` — cgo по умолчанию
выключается), и выключен при кросс-компиляции. Когда cgo включён, некоторые пакеты стандартной
библиотеки могут использовать системные C-библиотеки: `net` — системный резолвер DNS через libc
(на Linux Go по умолчанию и так предпочитает свой резолвер, но в ряде конфигураций переключается на
libc), `os/user` — системную базу пользователей. Результат — бинарник, **динамически
слинкованный** с libc, который может не запуститься на системе с другой libc (например, собрал на
Ubuntu с glibc, запускаешь в Alpine с musl или в пустом образе).

`CGO_ENABLED=0` отключает cgo: стандартная библиотека использует только чистые Go-реализации, и
получается **статический бинарник** без внешних зависимостей. Его можно положить в пустой
Docker-образ (`scratch`) — и он заработает.

```bash
CGO_ENABLED=0 GOOS=linux go build -o app ./cmd/app
file app   # ... ELF 64-bit LSB executable, x86-64, ..., statically linked, ...
```

Цена: нельзя использовать пакеты, требующие C (например, `mattn/go-sqlite3`), и детектор гонок
`-race`. Если cgo всё же нужен, а библиотеки на целевой машине — нет, остаются варианты: собирать
в том же образе, где будет запуск, или линковать C статически (`-ldflags '-extldflags "-static"'`
плюс теги `netgo,osusergo`) — это отдельная и не всегда простая задача.

Узнать, с какими настройками собран бинарник, можно командой `go version -m ./app` — среди строк
`build` будет `CGO_ENABLED=0` или `1`.

### `-trimpath` и `-ldflags "-s -w"`

- **`-trimpath`** — убрать из бинарника абсолютные пути твоей машины (`C:\Users\anya\...`,
  путь к кэшу модулей): в стектрейсах будут пути вида `example.com/app/internal/note/service.go`.
  Это делает сборки **воспроизводимыми** (одинаковый исходник → побайтово одинаковый бинарник на
  разных машинах) и не раскрывает структуру каталогов сборочной машины.
- **`-ldflags "-s -w"`** — флаги линкера: `-s` убирает таблицу символов, `-w` — отладочную
  информацию DWARF. Бинарник становится примерно на треть меньше (пример: минимальный сервер на
  `net/http`, Go 1.27.4, windows/amd64 — около 8,8 МБ → 6,0 МБ; точные цифры зависят от программы,
  платформы и версии). Стектрейсы паник
  при этом **сохраняются**: рантайм использует собственную таблицу `pclntab`, а не символы ELF/PE.
  Теряется возможность полноценно отлаживать такой бинарник в Delve/gdb. С Go 1.22 `-s` сам по
  себе подразумевает `-w`.

### Версия в бинарнике: `-ldflags -X`

Хорошая практика — чтобы бинарник знал свою версию (`app --version`, метрика `build_info`,
эндпоинт `/version`). Линкер умеет **подставить значение строковой переменной** при сборке:

```go
package main

import "fmt"

// Значения по умолчанию для `go run`; при релизной сборке их подменяет линкер.
var (
	version = "dev"
	commit  = "none"
)

func main() {
	fmt.Printf("notes-api %s (%s)\n", version, commit)
}
```

```bash
go build -ldflags "-X main.version=1.4.2 -X main.commit=$(git rev-parse --short HEAD)" -o app .
./app
# notes-api 1.4.2 (a1b2c3d)
```

Синтаксис `-X importpath.name=value`; для пакета `main` путь — просто `main`, для других —
полный путь импорта (`-X github.com/acme/notes/internal/build.Version=1.4.2`). Точные правила:

- переменная должна быть **пакетного уровня** и иметь тип **`string`** (экспортированная или нет —
  неважно); локальные переменные и константы задать нельзя;
- она должна быть либо **не инициализирована** (`var commit string`), либо инициализирована
  **константной строкой** (`var version = "dev"`, `var v = prefix + "1"`, где `prefix` — константа);
- если переменная инициализирована **неконстантным выражением** (`var v = os.Getenv("V")`,
  `var v = fmt.Sprint(1)`), `-X` **молча не сработает**: значение вычислится при старте программы и
  перезапишет подставленное линкером;
- для переменной другого типа линкер выдаст ошибку:
  `main.n: cannot set with -X: not a var of type string (type:int)`;
- если такой переменной нет вовсе (опечатка в имени или пути), ошибки **не будет** — флаг просто
  ничего не сделает. Проверяй результат запуском `./app --version`.

> ⚠️ **Частая ошибка.** `-X main.Version=1.0` при переменной `version` (регистр!) или
> `-X internal/build.Version=1.0` с неполным путём пакета — сборка проходит, а бинарник печатает
> `dev`. Линкер не сообщает о несуществующих символах в `-X`. (А `-X version=1.0` совсем без пути
> линкер отвергнет: `-X flag requires argument of the form importpath.name=value`.)

### Информация о сборке: `runtime/debug.ReadBuildInfo`

С Go 1.18 команда `go build` **автоматически** встраивает в бинарник информацию о сборке: путь и
версию главного модуля, версию Go, все зависимости с версиями и хэшами, флаги сборки (`-ldflags`,
`-trimpath`, `CGO_ENABLED`, `GOOS`, `GOARCH`...) и — если сборка идёт в репозитории git (а также
Mercurial, Subversion или Fossil) — данные системы контроля версий. Читается она функцией
`runtime/debug.ReadBuildInfo()` изнутри программы или командой `go version -m ./app` снаружи:

```go
package main

import (
	"fmt"
	"runtime/debug"
)

func main() {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		fmt.Println("информации о сборке нет")
		return
	}
	fmt.Println("module:", bi.Main.Path, bi.Main.Version)
	fmt.Println("go:", bi.GoVersion)
	for _, s := range bi.Settings {
		switch s.Key {
		case "vcs", "vcs.revision", "vcs.time", "vcs.modified":
			fmt.Printf("%s=%s\n", s.Key, s.Value)
		}
	}
}
```

Вот что печатает эта программа (модуль `example.com/app`, Go 1.27) в разных ситуациях:

```
# go build в git-репозитории, на коммите НЕТ тега:
module: example.com/app v0.0.0-20261201173626-99b797d9cae8
go: go1.27.4
vcs=git
vcs.revision=99b797d9cae825abc32af51c57684494d7837029
vcs.time=2026-12-01T17:36:26Z
vcs.modified=false

# go build на коммите с тегом v1.4.2:
module: example.com/app v1.4.2
...
vcs.modified=false

# тот же коммит, но есть незакоммиченные изменения:
module: example.com/app v1.4.2+dirty
...
vcs.modified=true

# go run . или go build -buildvcs=false, или сборка вне репозитория:
module: example.com/app (devel)
go: go1.27.4
```

Разбор:

- **`vcs.revision`** — полный хэш коммита, **`vcs.time`** — время коммита (UTC, RFC 3339),
  **`vcs.modified`** — `true`, если в рабочем дереве были незакоммиченные изменения («грязная»
  сборка).
- **`bi.Main.Version`**: до Go 1.24 для главного модуля здесь всегда было `(devel)`. **С Go 1.24**
  `go build` берёт версию из VCS: тег коммита (`v1.4.2`), псевдоверсию, если тега нет
  (`v0.0.0-<время>-<хэш>`), и суффикс `+dirty` при незакоммиченных изменениях.
- Встраиванием управляет флаг **`-buildvcs`** (`auto` по умолчанию, `true`, `false`). `go run` и
  `go test` VCS-информацию не встраивают. Если в Docker-сборку не скопирован каталог `.git` (а его
  обычно исключают в `.dockerignore`), данных VCS в бинарнике не будет. Если же `.git` есть, а
  программы `git` в образе нет, то при `-buildvcs=auto` данные молча пропускаются, а при
  `-buildvcs=true` сборка завершается ошибкой.
- `ok == false` бывает, только если бинарник собран без поддержки модулей; для обычных сборок
  информация есть всегда.

> ✅ **Идиома.** Для простых случаев `ReadBuildInfo` избавляет от `-X` вовсе: версия и коммит
> уже в бинарнике. `-X` остаётся полезен, когда версию задаёт CI (номер релиза, не совпадающий с
> тегом), или когда сборка идёт без `.git`. Частый компромисс: переменная `version` с `-X`, а если
> она осталась `"dev"` — подставить данные из `ReadBuildInfo` (упражнение 19.7).

---

## 19.8. Docker и итоговый чек-лист

### Docker: multi-stage сборка

Чтобы собрать Go-программу, нужен образ с компилятором (`golang:1.23` — сотни мегабайт). Чтобы
*запустить* статический бинарник — не нужно ничего. Multi-stage сборка разделяет эти этапы:

```dockerfile
# syntax=docker/dockerfile:1

# ---------- Этап 1: сборка ----------
FROM golang:1.23 AS build
WORKDIR /src

# Сначала только go.mod/go.sum: слой с зависимостями кэшируется и
# не пересобирается, пока не изменятся зависимости.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux go build \
      -trimpath -ldflags "-s -w -X main.version=${VERSION}" \
      -o /out/notes-api ./cmd/notes-api

# ---------- Этап 2: запуск ----------
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/notes-api /notes-api
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/notes-api"]
```

Итоговый образ — единицы или десятки мегабайт вместо сотен: только бинарник плюс минимальная
база. Тег `golang:1.23` указывает на последний патч-релиз 1.23.x; для воспроизводимости в
продакшене версию фиксируют точнее (`golang:1.23.4`) или по digest.

Выбор базового образа для запуска:

| Образ | Размер | Что внутри |
|---|---|---|
| `scratch` | 0 | ничего; нужно самому скопировать CA-сертификаты (`/etc/ssl/certs`) и tzdata для HTTPS и часовых поясов |
| `gcr.io/distroless/static` | ~2 МБ | CA-сертификаты, tzdata, `/etc/passwd`, `/tmp` (в варианте с тегом `:nonroot` процесс запускается от пользователя nonroot); нет shell |
| `alpine` | ~5 МБ | есть shell и пакетный менеджер — удобно для отладки; libc — musl |

> ⚠️ **Частая ошибка.** Образ `FROM scratch`, а сервис ходит во внешний API по HTTPS — и получает
> `x509: certificate signed by unknown authority`. В `scratch` нет корневых сертификатов. Либо
> используй distroless, либо `COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/`.
> Для часовых поясов альтернатива — `import _ "time/tzdata"` (встраивает базу в бинарник,
> примерно +450 КБ) или флаг сборки `-tags timetzdata`.

> ✅ **Best practice.** Запускай процесс не от root (`USER nonroot`), добавь `.dockerignore`
> (исключи `.git`, `bin/`, локальные `.env`), передавай версию через `--build-arg`. Для ускорения
> сборки можно использовать кэш-маунты BuildKit:
> `RUN --mount=type=cache,target=/root/.cache/go-build go build ...`.

### Итоговый чек-лист Go-сервиса

1. `cmd/<app>/main.go` с функцией `run() error`; всё остальное — в `internal/`.
2. Зависимости передаются через конструкторы; интерфейсы объявлены у потребителей.
3. Конфигурация из env, валидация при старте, `getenv` инъецируется.
4. `slog` с JSON-хендлером в проде; `request_id` в каждой записи запроса.
5. `http.Server` с таймаутами и graceful shutdown по SIGTERM.
6. `*sql.DB` один на приложение, пул ограничен, все запросы с контекстом, плейсхолдеры.
7. Репозитории переводят ошибки БД в доменные; in-memory фейки для тестов.
8. Makefile/Taskfile; golangci-lint, `go test -race` и `govulncheck` в CI.
9. Статическая сборка (`CGO_ENABLED=0`, `-trimpath`), версия через `-ldflags -X` или
   `ReadBuildInfo`, multi-stage Dockerfile.

---

## Итоги

- Go не навязывает структуру проекта; распространённое соглашение — `cmd/` для бинарников и
  `internal/` для закрытого кода. Пакеты делят по доменным областям, а не по техническим слоям.
- Внутри области — слои handler → service → repository; зависимости направлены вниз, слои общаются
  через маленькие интерфейсы, объявленные у потребителя.
- DI в Go — это конструкторы и ручное связывание в `main`. Глобальные переменные и DI-фреймворки
  обычно не нужны.
- Конфигурация — из переменных окружения (и флагов), с валидацией при старте. Функция чтения env
  передаётся параметром, что делает загрузку тестируемой.
- `log/slog` (Go 1.21) — стандартное структурное логирование: Logger + Handler, уровни (включая
  `LevelVar`), атрибуты, `With`/`WithGroup`, контекстные методы, свой Handler-обёртка, `LogValuer`
  для секретов; `slog.DiscardHandler` — с Go 1.24.
- `*sql.DB` — пул соединений: создаётся один раз, ограничивается `SetMaxOpenConns` (по умолчанию —
  без лимита), `MaxIdleConns` по умолчанию всего 2. Всегда `...Context`-методы,
  `defer rows.Close()`, `rows.Err()`, `sql.ErrNoRows` → доменная ошибка.
- Значения в SQL передаются только через плейсхолдеры (их синтаксис задаёт драйвер) — это и есть
  защита от инъекций. NULL — через `sql.NullX`, `sql.Null[T]` (Go 1.22) или указатели.
- Транзакция: `BeginTx` → `defer Rollback()` → запросы через `tx` → `Commit()`; отмена контекста
  откатывает транзакцию.
- Repository с in-memory реализацией даёт быстрые и надёжные тесты бизнес-логики.
- golangci-lint v2 (конфиг с `version: "2"`, `linters.default`, отдельные `formatters`) и
  `govulncheck` с анализом достижимости — обязательная часть CI.
- Кросс-компиляция — `GOOS`/`GOARCH`; `CGO_ENABLED=0` даёт статический бинарник; `-trimpath` и
  `-s -w` — воспроизводимость и размер; версия — через `-X` (только строковые переменные пакета)
  или `runtime/debug.ReadBuildInfo` (VCS-данные с Go 1.18, версия из тега с Go 1.24); доставка —
  через multi-stage Docker-образ.

## Вопросы для самопроверки

1. Чем каталог `internal/` отличается от обычного и кто может импортировать пакет
   `example.com/app/internal/db`?

<details><summary>Ответ</summary>

Ограничение `internal` проверяет компилятор: пакет из `.../internal/...` можно импортировать только
из пакетов, находящихся в дереве каталогов родителя `internal`. Пакет `example.com/app/internal/db`
доступен любому пакету с путём, начинающимся на `example.com/app/`, но не другим модулям. Это
позволяет менять код без опасения сломать внешних пользователей.
</details>

2. Почему интерфейс репозитория принято объявлять в пакете сервиса, а не рядом с реализацией?

<details><summary>Ответ</summary>

Интерфейсы в Go удовлетворяются неявно, поэтому их может объявить потребитель — ровно с теми
методами, которые нужны ему. Пакет сервиса не зависит от пакета реализации (зависимость
инвертирована), а реализация не обязана знать о всех своих потребителях. Это принцип «accept
interfaces, return structs».
</details>

3. Что произойдёт, если вызвать `sql.Open` с неправильным паролем?

<details><summary>Ответ</summary>

Скорее всего — ничего: `sql.Open` не устанавливает соединение, а только создаёт пул и проверяет
формат аргументов. Ошибка аутентификации проявится при первом запросе или при вызове
`db.PingContext`, поэтому при старте сервиса принято вызывать `Ping`.
</details>

4. Почему `*sql.DB` нельзя создавать на каждый HTTP-запрос?

<details><summary>Ответ</summary>

`*sql.DB` — это пул соединений, рассчитанный на долгую жизнь и конкурентное использование.
Создание пула на каждый запрос означает новое TCP-соединение и аутентификацию каждый раз (медленно),
а незакрытые пулы приводят к утечке соединений и исчерпанию лимита на стороне базы.
</details>

5. Что вернёт `QueryRowContext(...).Scan(...)`, если строк нет, и как с этим работать в репозитории?

<details><summary>Ответ</summary>

`sql.ErrNoRows`. Репозиторий проверяет `errors.Is(err, sql.ErrNoRows)` и возвращает доменную
ошибку (например, `user.ErrNotFound`), чтобы вышестоящие слои не зависели от `database/sql`.
</details>

6. Зачем после цикла `for rows.Next()` вызывать `rows.Err()`?

<details><summary>Ответ</summary>

`Next()` возвращает `false` и когда строки закончились, и когда произошла ошибка (обрыв соединения,
отмена контекста). Отличить эти случаи можно только через `rows.Err()`. Без проверки функция может
вернуть неполный результат как успешный.
</details>

7. Почему плейсхолдеры защищают от SQL-инъекций, а экранирование кавычек вручную — плохая идея?
   Можно ли через плейсхолдер передать имя столбца для `ORDER BY`?

<details><summary>Ответ</summary>

С плейсхолдерами текст запроса и значения передаются базе раздельно: SQL разбирается до подстановки
значений, поэтому значение не может стать частью синтаксиса. Ручное экранирование легко сделать
неправильно (кодировки, разные правила в разных СУБД). Имена столбцов и таблиц плейсхолдерами
передать нельзя — только значения; динамические идентификаторы выбирают по белому списку.
</details>

8. Почему `defer tx.Rollback()` ставят сразу после `BeginTx`, ведь в конце будет `Commit`?

<details><summary>Ответ</summary>

Чтобы транзакция гарантированно откатилась при любом раннем `return` с ошибкой или панике. После
успешного `Commit` вызов `Rollback` ничего не делает (возвращает `sql.ErrTxDone`, которую
игнорируем), так что `defer` безопасен в обоих случаях.
</details>

9. Как передать логгер с атрибутом `request_id` из middleware во все слои, и почему ключ контекста
   делают отдельным неэкспортируемым типом?

<details><summary>Ответ</summary>

Middleware создаёт `logger.With("request_id", id)` и кладёт его в контекст запроса через
`context.WithValue`; нижние слои достают его функцией вроде `FromContext(ctx)` (с запасным
`slog.Default()`). Неэкспортируемый тип ключа (`type ctxKey struct{}`) гарантирует, что никакой
другой пакет не создаст такой же ключ и не перезапишет или не прочитает значение случайно.
</details>

10. Что делает `CGO_ENABLED=0` и почему это важно для образа `FROM scratch`?

<details><summary>Ответ</summary>

Отключает cgo: стандартная библиотека использует чистые Go-реализации (например, DNS-резолвера),
и бинарник получается статически слинкованным, без зависимости от libc. В `scratch` нет никаких
библиотек, поэтому динамически слинкованный бинарник там не запустится.
</details>

11. Как встроить в бинарник номер версии при сборке? Какие у этого способа ограничения?

<details><summary>Ответ</summary>

Объявить `var version = "dev"` и собрать с `go build -ldflags "-X main.version=1.2.3"`. Работает
только для переменных **пакетного уровня** типа `string` (не констант, не локальных), которые не
инициализированы или инициализированы константной строкой; при инициализации вызовом функции
`-X` молча не сработает. Указывается полный путь импорта пакета (для `main` — просто `main`), а
опечатка в имени ошибки не даёт. Альтернатива — `runtime/debug.ReadBuildInfo()` с автоматически
встроенной информацией о VCS.
</details>

12. Зачем Dockerfile сначала копирует только `go.mod` и `go.sum` и выполняет `go mod download`, и
    лишь потом — весь исходный код?

<details><summary>Ответ</summary>

Ради кэширования слоёв Docker. Слой с загруженными зависимостями пересобирается, только когда
меняются `go.mod`/`go.sum`. При изменении исходного кода зависимости не скачиваются заново, и сборка
идёт намного быстрее.
</details>

13. Чем отличаются `slog.Group(...)` и `logger.WithGroup(...)`? Что выведет
    `base.With("a", 1).WithGroup("g").Info("m", "b", 2)` с JSON-хендлером?

<details><summary>Ответ</summary>

`slog.Group` создаёт один атрибут-группу внутри конкретной записи. `WithGroup` возвращает логгер,
у которого все **последующие** атрибуты (и из `With`, и из вызовов) кладутся в группу. Атрибут `a`
добавлен до `WithGroup`, поэтому остаётся на верхнем уровне:
`{"time":...,"level":"INFO","msg":"m","a":1,"g":{"b":2}}`.
</details>

14. Какие значения по умолчанию у настроек пула `*sql.DB` и чем опасно оставить
    `MaxIdleConns` по умолчанию при `SetMaxOpenConns(50)`?

<details><summary>Ответ</summary>

`MaxOpenConns` = 0 (без ограничения), `MaxIdleConns` = 2, `ConnMaxLifetime` и `ConnMaxIdleTime` =
0 (без ограничения). При 50 рабочих соединениях и лимите простаивающих 2 после всплеска нагрузки
пул сразу закрывает все соединения сверх двух, а при следующем запросе открывает их снова —
лишние TCP-рукопожатия и аутентификации (в `db.Stats()` растёт `MaxIdleClosed`). Обычно
`MaxIdleConns` задают равным `MaxOpenConns`.
</details>

15. Чем `govulncheck` лучше простого сравнения версий из `go.sum` со списком CVE? Нужно ли
    что-то делать, если он нашёл уязвимость в `net/http`?

<details><summary>Ответ</summary>

`govulncheck` выполняет анализ достижимости: база уязвимостей Go указывает уязвимые функции, и
инструмент сообщает только о тех, которые реально вызываются (прямо или транзитивно) из твоего
кода, — поэтому почти нет ложных срабатываний. Уязвимость в `net/http` — это уязвимость стандартной
библиотеки; она исправляется обновлением Go до патч-релиза, указанного в отчёте (`Fixed in`), и
пересборкой бинарника.
</details>

16. Что изменилось в конфигурации golangci-lint v2 по сравнению с v1?

<details><summary>Ответ</summary>

Конфиг должен содержать `version: "2"`. Базовый набор линтеров задаётся `linters.default`
(`standard`, `all`, `none`, `fast`) вместо `disable-all`/`enable-all`; настройки переехали в
`linters.settings`, исключения — в `linters.exclusions`; форматтеры (`gofmt`, `goimports`,
`gofumpt`, `gci`, `golines`) вынесены в отдельный раздел `formatters` и запускаются командой
`golangci-lint fmt`; `gosimple` и `stylecheck` объединены со `staticcheck`. Старый конфиг
переводится командой `golangci-lint migrate`.
</details>

17. Что вернёт `bi.Main.Version` из `debug.ReadBuildInfo()` при `go build` на коммите с тегом
    `v1.4.2` и незакоммиченными изменениями (Go 1.24+)? А при `go run .`?

<details><summary>Ответ</summary>

При `go build` — `v1.4.2+dirty` (с Go 1.24 версия главного модуля берётся из тега VCS, а
незакоммиченные изменения дают суффикс `+dirty`; заодно `vcs.modified=true`). При `go run` VCS-данные
не встраиваются, и версия — `(devel)`. До Go 1.24 и при `-buildvcs=false` тоже всегда `(devel)`.
</details>

## Упражнения

- **19.1 Структурный логгер на slog** ⭐ — `exercises/ch19/ex01_logger` — `go test ./exercises/ch19/ex01_logger`
- **19.2 Конфигурация из переменных окружения** ⭐ — `exercises/ch19/ex02_config` — `go test ./exercises/ch19/ex02_config`
- **19.3 Repository + in-memory реализация + сервис** ⭐⭐ — `exercises/ch19/ex03_repository` — `go test ./exercises/ch19/ex03_repository`
- **19.4 Транзакционный перевод денег** ⭐⭐ — `exercises/ch19/ex04_transfer` — `go test ./exercises/ch19/ex04_transfer`
- **19.5 Мини-слой валидации** ⭐⭐ — `exercises/ch19/ex05_validation` — `go test ./exercises/ch19/ex05_validation`
- **19.6 HTTP-слой поверх сервиса** ⭐⭐⭐ — `exercises/ch19/ex06_handler` — `go test ./exercises/ch19/ex06_handler`
- **19.7 Версия из информации о сборке** ⭐⭐ — `exercises/ch19/ex07_buildinfo` — `go test ./exercises/ch19/ex07_buildinfo`
- **19.8 database/sql на фейковом драйвере** ⭐⭐⭐ — `exercises/ch19/ex08_sqlnotes` — `go test ./exercises/ch19/ex08_sqlnotes`

Эталонные решения — в `solutions/ch19/`. Загляни туда только после того, как тесты пройдут (или
если застрял надолго): сравни своё решение с эталонным и прочитай комментарии.
