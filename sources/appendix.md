# Приложение. Шпаргалка по Go — подтверждения

Проверено: 2026-12-01, Go 1.27.4 (windows/amd64). Всего утверждений: 131; исправлено: 6; удалено: 0.

Версии API сверены по `C:\Program Files\Go\api\go1.NN.txt`, языковые изменения и инструменты — по release notes
1.8, 1.14, 1.17–1.26 (веб был доступен, страницы открыты). Глаголы `fmt`, `len("привет")`, семантика переменной
цикла (модули `go 1.21` против `go 1.22`) проверены запуском. Спецификация — локальная `doc/go_spec.html`,
модель памяти — `doc/go_mem.html`.

## 1. Синтаксис
| # | Утверждение (кратко) | Подкрепление | Статус |
|---|---|---|---|
| 1 | Короткое объявление только в функциях | [spec: Short variable declarations](https://go.dev/ref/spec#Short_variable_declarations) | ✓ |
| 2 | `iota` 0,1,2 в блоке const; `KB/MB/GB` | [spec: Iota](https://go.dev/ref/spec#Iota) | ✓ |
| 3 | Нулевые значения; nil для указателей, срезов, map, каналов, функций, интерфейсов | [spec: The zero value](https://go.dev/ref/spec#The_zero_value) | ✓ |
| 4 | `int` 64 бита на 64-битных; `byte`=`uint8`, `rune`=`int32` | [spec: Numeric types](https://go.dev/ref/spec#Numeric_types) (размер int — «implementation-specific», 64 бита у gc на 64-бит) | ✓ |
| 5 | `int(f)` отбрасывает дробную часть; `string(r)` | [spec: Conversions between numeric types](https://go.dev/ref/spec#Conversions_between_numeric_types) «truncated (rounded toward zero)»; [Conversions to and from a string type](https://go.dev/ref/spec#Conversions_to_and_from_a_string_type) | ✓ |
| 6 | `[...]`, `s[1:3:3]`, `copy` копирует min(len) | [spec: Slice expressions](https://go.dev/ref/spec#Slice_expressions), [Appending and copying slices](https://go.dev/ref/spec#Appending_and_copying_slices) | ✓ |
| 7 | `clear` — 1.21 | [spec: Clear](https://go.dev/ref/spec#Clear) [Go 1.21] | ✓ |
| 8 | Порядок обхода map случаен | [spec: For statements with range clause](https://go.dev/ref/spec#For_range) «not specified»; рандомизация — `src/internal/runtime/maps/table.go` «Randomize iteration order by starting iteration at a random slot» | ✓ |
| 9 | Поднятие полей и методов при встраивании | [spec: Struct types](https://go.dev/ref/spec#Struct_types) (promoted fields/methods) | ✓ |
| 10 | `range` по срезу — копия элемента; по строке — байтовый индекс и руна; по каналу — до закрытия | [spec: For range](https://go.dev/ref/spec#For_range) | ✓ |
| 11 | `range 10` — Go 1.22; `range` по функции-итератору — Go 1.23 | [go1.22](https://go.dev/doc/go1.22), [go1.23](https://go.dev/doc/go1.23) | ✓ |
| 12 | `switch`: break не нужен, `fallthrough`, switch без выражения | [spec: Switch statements](https://go.dev/ref/spec#Switch_statements) | ✓ |
| 13 | Метки для `continue`/`break` | [spec: Continue statements](https://go.dev/ref/spec#Continue_statements) | ✓ |
| 14 | `defer` LIFO; `recover` в отложенной функции | [spec: Defer statements](https://go.dev/ref/spec#Defer_statements), [Handling panics](https://go.dev/ref/spec#Handling_panics) | ✓ |
| 15 | Неявная реализация; `var _ Shape = (*Rect)(nil)` | [spec: Implementing an interface](https://go.dev/ref/spec#Implementing_an_interface); [Effective Go: Interface checks](https://go.dev/doc/effective_go#blank_implements) | ✓ |
| 16 | `fmt` использует `Stringer` | [fmt#Stringer](https://pkg.go.dev/fmt#Stringer) | ✓ |
| 17 | Дженерики Go 1.18; `~T`; `any`, `comparable`; `cmp.Ordered` | [go1.18](https://go.dev/doc/go1.18); [spec: General interfaces](https://go.dev/ref/spec#General_interfaces); `api/go1.21.txt` (`pkg cmp`) | ✓ |
| 18 | `errors.Is/As/Join`, `%w` | [errors](https://pkg.go.dev/errors); `api/go1.20.txt` (`errors.Join`) | ✓ |
| 19 | `v, ok := <-ch`: ok=false — закрыт и пуст | [spec: Receive operator](https://go.dev/ref/spec#Receive_operator) | ✓ |
| 20 | `wg.Go` — Go 1.25 | [go1.25](https://go.dev/doc/go1.25); `api/go1.25.txt` | ✓ |
| 21 | `atomic.Int64` | `api/go1.19.txt` | ✓ |
| 22 | Продвинутое: `TypeFor` 1.22, `unsafe.String` 1.20, `unique` 1.23, `weak`/`AddCleanup` 1.24 | см. `sources/ch22.md` п. 2–3, 10; `api/go1.22.txt`–`go1.24.txt` | ✓ |
| 23 | `//go:build` — «первая строка файла» | `go help buildconstraint`: «preceded only by blank lines and other comments» — не обязательно первая → «в начале файла, до package» | ✎ исправлено |
| 24 | Директивы без пробела после `//` | `go help generate` «no space in "//go"»; [cmd/compile directives](https://pkg.go.dev/cmd/compile#hdr-Compiler_Directives) | ✓ |
| 25 | `unique` — сравнение по указателю | [Go Blog: unique](https://go.dev/blog/unique) «comes down to a pointer comparison» | ✓ |
| 26 | Таблица встроенных функций; `min/max/clear` — 1.21; `print/println` → stderr | [spec: Built-in functions](https://go.dev/ref/spec#Built-in_functions), [Bootstrapping](https://go.dev/ref/spec#Bootstrapping); `go doc builtin.print` «…writes the result to standard error. Print is useful for bootstrapping and debugging» | ✓ |
| 27 | Таблица глаголов `fmt` (`{1 2}`, `{X:1 Y:2}`, `main.Point{X:1, Y:2}`, `ff`, `3.14`, `"a\n"`, `U+044F`) | запуск: `{1 2}\|{X:1 Y:2}\|main.Point{X:1, Y:2}\|main.Point\|ff\|3.14\|"a\n"\|U+044F\|true`. Но `Point` в шпаргалке выше имеет поле `Tag`, а `Point{1, 2}` с ним не компилируется → в заголовке уточнено `type Point struct{ X, Y int }` | ✎ исправлено |
| 28 | `%w` только в `fmt.Errorf` | [fmt](https://pkg.go.dev/fmt#Errorf) | ✓ |

## 2. Команды `go`
| # | Утверждение (кратко) | Подкрепление | Статус |
|---|---|---|---|
| 29 | `go install` → `$GOBIN` (`~/go/bin`) | `go help install`: «$GOBIN… which defaults to $GOPATH/bin or $HOME/go/bin if the GOPATH environment variable is not set» → уточнено | ✎ исправлено |
| 30 | `go run`, `go build ./...` (бинарник только для main), `-o`, `go test`, `go vet`, `go fmt`, `go doc`, `go env`, `go version -m`, `go clean -cache -testcache`, `go list -m all`, `go work init` | `go help <cmd>` для каждой команды; [go1.18](https://go.dev/doc/go1.18) (`go version -m`, workspaces) | ✓ |
| 31 | `go get -tool`, `go tool` — Go 1.24 | [go1.24](https://go.dev/doc/go1.24) | ✓ |
| 32 | `go get -u` — минорные и патч | `go help get` «newer minor or patch releases» | ✓ |
| 33 | `pkg@none` удаляет; `go mod tidy/download/why -m/graph/vendor` | `go help get` («@none»), `go help mod` | ✓ |
| 34 | `-run` regexp, `/` для подтестов | `go help testflag` | ✓ |
| 35 | `-count=1` отключает кэш | `go help test` «The idiomatic way to disable test caching explicitly is to use -count=1» | ✓ |
| 36 | `-race` нужен cgo | запуск: «go: -race requires cgo» | ✓ |
| 37 | `-timeout` по умолчанию 10 мин | `go help testflag` «The default is 10 minutes (10m)» | ✓ |
| 38 | `-failfast`, `-parallel`, `-cover`, `-bench`/`-benchmem`, `-benchtime=3s/1000x`, профили, `-fuzz`/`-fuzztime`, `-shuffle=on` | `go help testflag` | ✓ |
| 39 | `go tool cover/pprof/trace/dist list/objdump -s/nm`; `-gcflags=-m`, `-S`; `-ldflags "-s -w -X"`; `-trimpath` | `go help build`; `go doc cmd/link` (`-s`, `-w`, `-X`); `go tool dist list` — запуск | ✓ |

## 2. Переменные окружения
| # | Утверждение (кратко) | Подкрепление | Статус |
|---|---|---|---|
| 40 | `GOPATH` по умолчанию `~/go` | `go help gopath` «defaults to a directory named "go" in the user's home directory» | ✓ |
| 41 | `GOPROXY` по умолчанию `https://proxy.golang.org,direct` | запуск `go env GOPROXY` | ✓ |
| 42 | `GOPRIVATE`, `GOFLAGS` | `go help environment` | ✓ |
| 43 | `GOTOOLCHAIN`: `local`, `go1.23.4`, `auto` | [go.dev/doc/toolchain](https://go.dev/doc/toolchain) «takes the form <name>, <name>+auto, or <name>+path… auto is shorthand for local+auto» | ✓ |
| 44 | `GOGC` 100, `off`; `GOMEMLIMIT` | [runtime: Environment Variables](https://pkg.go.dev/runtime#hdr-Environment_Variables) | ✓ |
| 45 | `GOMAXPROCS`, `GODEBUG` (`gctrace=1`, `schedtrace=1000`), `GOTRACEBACK` (`all`, `crash`) | там же | ✓ |
| 46 | `GOEXPERIMENT=nogreenteagc` | [go1.26](https://go.dev/doc/go1.26) «may be disabled by setting GOEXPERIMENT=nogreenteagc… expected to be removed in Go 1.27»; в Go 1.27.4 ещё есть: `src/internal/goexperiment/exp_greenteagc_off.go` | ✓ |
| 47 | `GOAMD64` `v1…v4`, по умолчанию `v1` | [go1.18](https://go.dev/doc/go1.18) «Allowed values are v1, v2, v3, or v4… defaults to v1»; `go env GOAMD64` = v1 | ✓ |
| 48 | `CGO_ENABLED=0` — без cgo, статический бинарник | [cmd/cgo](https://pkg.go.dev/cmd/cgo); статичность — деталь платформы (Linux без cgo) | ✓ |

## 3. Что читать дальше
| # | Утверждение (кратко) | Подкрепление | Статус |
|---|---|---|---|
| 49 | Адреса: tour, effective_go, ref/spec, ref/mem, blog, wiki/CodeReviewComments, google styleguide, doc/devel/release | адреса открыты / известны (go.dev/wiki/CodeReviewComments, go.dev/doc/devel/release) | ✓ |
| 50 | Effective Go без дженериков | [Effective Go](https://go.dev/doc/effective_go) (примечание вверху: «written for Go's release in 2009 and is not actively updated… does not cover… generics») | ✓ |
| 51 | Статьи блога перечислены (Slices, Errors are values, Working with Errors in Go 1.13, Pipelines, Context, Range Over Function Types) | [go.dev/blog/all](https://go.dev/blog/all) | ✓ |
| 52 | TGPL не охватывает модули и дженерики | книга 2015 г., модули — Go 1.11, дженерики — Go 1.18 | ✓ |
| 53 | Learning Go 2-е изд. (2024) «включает дженерики, итераторы и slog» | [O'Reilly: Learning Go, 2nd Edition](https://www.oreilly.com/library/view/learning-go-2nd/9781098139285/) — январь 2024 (до Go 1.23, где появились итераторы); охват итераторов не подтверждён → «(январь 2024), включает дженерики» | ✎ исправлено |
| 54 | Русский перевод 1-го изд. — «Go: идиомы и паттерны проектирования» | поиск: книга Джона Боднера с таким названием (Хабр, каталоги) | ✓ (вторичный источник) |
| 55 | 100 Go Mistakes — `100go.co`; Concurrency in Go; Go Programming Blueprints; Let's Go | библиографические факты; сайт 100go.co существует | ✓ |

## 4. Вопросы с собеседований
| # | Утверждение (кратко) | Подкрепление | Статус |
|---|---|---|---|
| 56 | Массив — значение, размер в типе; срез — указатель/len/cap | [spec: Array types](https://go.dev/ref/spec#Array_types), [Slice types](https://go.dev/ref/spec#Slice_types); [Go Blog: Go Slices](https://go.dev/blog/slices-intro) | ✓ |
| 57 | `append`: ~×2 для малых, ~×1,25 для больших, округление до класса размера | `src/runtime/slice.go` `nextslicecap` (`threshold = 256`, `newcap += (newcap + 3*threshold) >> 2`), `roundupsize` | ✓ (деталь реализации) |
| 58 | Map на Swiss Tables с 1.24 (группы по 8 слотов с метаданными) | [go1.24](https://go.dev/doc/go1.24); [Go Blog: Swiss Table](https://go.dev/blog/swisstable) «groups of 8 slots… 64-bit control word» | ✓ |
| 59 | До 1.24 — бакеты по 8 с цепочками переполнения | `src/runtime/map.go` go1.23.0 («Each bucket contains up to 8 key/elem pairs… we chain on extra buckets») | ✓ |
| 60 | Порядок не определён спецификацией, рантайм рандомизирует | п. 8; [Go 1 release notes](https://go.dev/doc/go1) («defined to be unpredictable») | ✓ |
| 61 | `&m[k]` — ошибка компиляции | [spec: Address operators](https://go.dev/ref/spec#Address_operators) (операнд должен быть адресуемым; индексирование map не адресуемо) | ✓ |
| 62 | nil map: чтение — нулевое значение, `len` 0, `delete` no-op; запись — паника `assignment to entry in nil map` | [spec: Index expressions](https://go.dev/ref/spec#Index_expressions), [Deletion of map elements](https://go.dev/ref/spec#Deletion_of_map_elements); `src/runtime/map.go` `plainError("assignment to entry in nil map")` | ✓ |
| 63 | `new` vs `make` | [spec: Allocation](https://go.dev/ref/spec#Allocation), [Making slices, maps and channels](https://go.dev/ref/spec#Making_slices_maps_and_channels) | ✓ |
| 64 | `len("привет")` = 12 | запуск: `12` | ✓ |
| 65 | Наборы методов `T` и `*T` | [spec: Method sets](https://go.dev/ref/spec#Method_sets) | ✓ |
| 66 | Аргументы `defer` вычисляются сразу; LIFO; меняет именованные результаты | [spec: Defer statements](https://go.dev/ref/spec#Defer_statements) | ✓ |
| 67 | Паника в горутине без recover роняет процесс | [spec: Handling panics](https://go.dev/ref/spec#Handling_panics) («the program is terminated») | ✓ |
| 68 | Интерфейс — пара (itab/тип, данные); typed nil | [Go FAQ: nil error](https://go.dev/doc/faq#nil_error); `src/runtime/runtime2.go` (`iface`, `eface`) | ✓ (деталь реализации) |
| 69 | «accept interfaces, return structs», интерфейсы у потребителя | [Go Code Review Comments: Interfaces](https://go.dev/wiki/CodeReviewComments#interfaces) | ✓ |
| 70 | `%w`, `Is`, `As` | [Go Blog: Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors) | ✓ |
| 71 | `any` = `interface{}` | [go1.18](https://go.dev/doc/go1.18) «alias for the empty interface» | ✓ |
| 72 | Горутина: маленький растущий стек, M:N | [Go FAQ: goroutines](https://go.dev/doc/faq#goroutines) | ✓ |
| 73 | G-M-P, кража работы, передача P при syscall | `src/runtime/proc.go` (комментарий «Goroutine scheduler»: G, M, P; `findRunnable`, `handoffp`) | ✓ (деталь реализации) |
| 74 | Асинхронное вытеснение с Go 1.14 | [go1.14](https://go.dev/doc/go1.14) «Goroutines are now asynchronously preemptible» | ✓ |
| 75 | Небуферизованный — рандеву; буферизованный блокирует при полном/пустом | [spec: Channel types](https://go.dev/ref/spec#Channel_types), [Send statements](https://go.dev/ref/spec#Send_statements) | ✓ |
| 76 | Отправка в закрытый — паника; чтение из закрытого; close nil/повторно — паника; nil-канал блокирует | [spec: Close](https://go.dev/ref/spec#Close), [Send statements](https://go.dev/ref/spec#Send_statements), [Receive operator](https://go.dev/ref/spec#Receive_operator) | ✓ |
| 77 | Закрывать не обязательно для GC | [spec: Close](https://go.dev/ref/spec#Close) (close — сигнал «больше значений не будет»); общепринятая практика | ✓ |
| 78 | `errgroup`: первая ошибка, `WithContext`, `SetLimit` | [errgroup](https://pkg.go.dev/golang.org/x/sync/errgroup) | ✓ |
| 79 | Data race: «по модели памяти результат не определён» | [Go Memory Model](https://go.dev/ref/mem): чтение не больше машинного слова «must observe» какую-то запись; «races on multiword data structures can lead to inconsistent values» — «не определён» неточно (это про C/C++) → переформулировано | ✎ исправлено |
| 80 | `-race` находит только случившиеся гонки | [Data Race Detector](https://go.dev/doc/articles/race_detector) «it can't find races in code paths that are not executed» | ✓ |
| 81 | Мьютекс или каналы — что проще и выразительнее | [Go Wiki: MutexOrChannel](https://go.dev/wiki/MutexOrChannel) «Use whichever is most expressive and/or most simple» | ✓ |
| 82 | Правила context (первый параметр, не хранить в структурах, cancel, не nil → TODO, Value — данные запроса) | [context](https://pkg.go.dev/context) («Do not store Contexts inside a struct type», «Do not pass a nil Context… Pass context.TODO», «Use context Values only for request-scoped data», «Failing to call the CancelFunc leaks») | ✓ |
| 83 | Утечки горутин; GC не собирает живые горутины | педагогическое; профиль goroutine — [runtime/pprof](https://pkg.go.dev/runtime/pprof#Profile) | ✓ |
| 84 | worker pool/семафор/errgroup | см. п. 78; [Go Memory Model](https://go.dev/ref/mem) (буферизованный канал как семафор) | ✓ |
| 85 | `RWMutex`: много читателей или один писатель | [sync#RWMutex](https://pkg.go.dev/sync#RWMutex) | ✓ |
| 86 | Escape analysis; `-gcflags=-m` | [Go FAQ: stack or heap](https://go.dev/doc/faq#stack_or_heap) | ✓ |
| 87 | GC: конкурентный трёхцветный mark-sweep, неперемещающий | [GC guide](https://go.dev/doc/gc-guide) «Go has a non-moving GC», «mark-sweep»; [Go Blog: Getting to Go](https://go.dev/blog/ismmkeynote) («tri-color concurrent algorithm»; поколенческий вариант пробовали и не взяли) | ✓ |
| 88 | Гибридный write barrier с Go 1.8 | [go1.8](https://go.dev/doc/go1.8) «eliminating stop-the-world stack rescanning», дизайн — [proposal 17503](https://github.com/golang/proposal/blob/master/design/17503-eliminate-rescan.md) (hybrid write barrier) | ✓ |
| 89 | GOGC с Go 1.18 учитывает стеки и глобальные | [GC guide](https://go.dev/doc/gc-guide) «GOGC includes the root set only as of Go 1.18» | ✓ |
| 90 | `GOMEMLIMIT` 1.19 — мягкий лимит | [go1.19](https://go.dev/doc/go1.19) «soft memory limit» | ✓ |
| 91 | Green Tea по умолчанию с 1.26, в 1.25 — эксперимент | [go1.26](https://go.dev/doc/go1.26), [go1.25](https://go.dev/doc/go1.25) | ✓ |
| 92 | Профилирование: benchstat, pprof, `net/http/pprof`, trace | [Diagnostics](https://go.dev/doc/diagnostics) | ✓ |
| 93 | Способы уменьшить аллокации | педагогическое; см. гл. 20 | ✓ |
| 94 | `sync.Pool` — не кэш, объекты могут быть удалены | `go doc sync.Pool` «may be removed automatically at any time without notification… relieving pressure on the garbage collector» | ✓ |
| 95 | Подсрез удерживает массив; `bytes.Clone`, `strings.Clone` | [Go Blog: Go Slices](https://go.dev/blog/slices-intro) («A possible "gotcha"»); `api/go1.20.txt` (`bytes.Clone`, `strings.Clone`) | ✓ |
| 96 | go.mod/go.sum; хеши сверяются с `sum.golang.org`; MVS | [Go Modules Reference](https://go.dev/ref/mod) (go.sum, checksum database, Minimal version selection); `go env GOSUMDB` = `sum.golang.org` | ✓ |
| 97 | `internal/` — «ограничение компилятора» | проверяет `cmd/go`: `src/cmd/go/internal/load/pkg.go` «use of internal package %s not allowed» → «проверяет команда go» | ✎ исправлено |
| 98 | Тестирование: `TestXxx`, `t.Run`, `t.Helper`, `t.Cleanup` | [testing](https://pkg.go.dev/testing) | ✓ |
| 99 | `httptest`, инъекция времени, `testing/synctest` | [net/http/httptest](https://pkg.go.dev/net/http/httptest); [go1.25](https://go.dev/doc/go1.25) (synctest GA) | ✓ |
| 100 | Graceful shutdown | `go doc net/http.Server.Shutdown` (см. `sources/ch21.md` п. 60–61) | ✓ |
| 101 | SQL-инъекции: плейсхолдеры | [Go: Avoiding SQL injection risk](https://go.dev/doc/database/sql-injection) | ✓ |
| 102 | Go 1.22: переменная цикла на итерацию при `go 1.22` в go.mod | запуск: модуль `go 1.21` → `3 3 3`, `go 1.22` → `0 1 2`; [go1.22](https://go.dev/doc/go1.22) | ✓ |
| 103 | Итераторы 1.23: `iter.Seq/Seq2`, `yield` false при break; `slices.All`, `maps.Keys`, `slices.Sorted` | [go1.23](https://go.dev/doc/go1.23); [spec: For range](https://go.dev/ref/spec#For_range); `api/go1.23.txt` | ✓ |

## 5. Что появилось в какой версии
| # | Утверждение (кратко) | Подкрепление | Статус |
|---|---|---|---|
| 104 | `go 1.N` в go.mod определяет возможности языка; vet `stdversion` | [go1.23](https://go.dev/doc/go1.23) (stdversion); п. 102 | ✓ |
| 105 | 1.18: дженерики, `any`, `comparable`; fuzz; `go work`; `net/netip`; VCS в бинарнике | [go1.18](https://go.dev/doc/go1.18); `api/go1.18.txt` (`pkg net/netip`) | ✓ |
| 106 | 1.19: `GOMEMLIMIT`/`SetMemoryLimit`; `atomic.Int64`, `atomic.Pointer[T]` | [go1.19](https://go.dev/doc/go1.19); `api/go1.19.txt` | ✓ |
| 107 | 1.20: срез → массив | [go1.20](https://go.dev/doc/go1.20) «Go 1.20 extends this to allow conversions from a slice to an array» | ✓ |
| 108 | 1.20: `errors.Join`, несколько `%w`, `unsafe.String/StringData/SliceData`, `WithCancelCause`, `ResponseController`, PGO (превью) | [go1.20](https://go.dev/doc/go1.20); `api/go1.20.txt` | ✓ |
| 109 | 1.21: `min`, `max`, `clear`; `panic(nil)` → `*runtime.PanicNilError` | [go1.21](https://go.dev/doc/go1.21) («calling panic with a nil interface value… causes a run-time panic of type *runtime.PanicNilError») | ✓ |
| 110 | 1.21: `slices`, `maps`, `cmp`, `log/slog`, `OnceFunc/OnceValue`, `AfterFunc/WithoutCancel` | `api/go1.21.txt` | ✓ |
| 111 | 1.21: PGO GA | [go1.21](https://go.dev/doc/go1.21) «now ready for general use» | ✓ |
| 112 | 1.21: `GOTOOLCHAIN` | [go.dev/doc/toolchain](https://go.dev/doc/toolchain) «Starting in Go 1.21…» | ✓ |
| 113 | 1.22: переменная цикла, `range` по int | [go1.22](https://go.dev/doc/go1.22) | ✓ |
| 114 | 1.22: шаблоны `ServeMux`, `math/rand/v2`, `sql.Null[T]`, `reflect.TypeFor`, `slices.Concat`, новый трассировщик | [go1.22](https://go.dev/doc/go1.22) («completely overhauled» execution tracer); `api/go1.22.txt` | ✓ |
| 115 | 1.23: range-over-func; `iter`; итераторы в `slices`/`maps`; `unique` | [go1.23](https://go.dev/doc/go1.23) | ✓ |
| 116 | 1.23: таймеры собираются GC без `Stop` | [go1.23](https://go.dev/doc/go1.23) «eligible for garbage collection immediately, even if their Stop methods have not been called» (при `go 1.23` в go.mod) | ✓ |
| 117 | 1.23: ограничение `//go:linkname` | [go1.23](https://go.dev/doc/go1.23) | ✓ |
| 118 | 1.24: обобщённые псевдонимы типов | [go1.24](https://go.dev/doc/go1.24) «now fully supports generic type aliases» | ✓ |
| 119 | 1.24: Swiss Tables, `B.Loop`, `weak`, `AddCleanup`, `os.Root`, `tool`, `strings.SplitSeq/Lines`, `omitzero`, `rand.Text`, `T.Context()` | [go1.24](https://go.dev/doc/go1.24); `api/go1.24.txt` | ✓ |
| 120 | 1.25: из спецификации убраны core types | [go1.25](https://go.dev/doc/go1.25) «the notion of core types has been removed» | ✓ |
| 121 | 1.25: `WaitGroup.Go`, `synctest` GA, cgroup-aware `GOMAXPROCS`, `trace.FlightRecorder` | [go1.25](https://go.dev/doc/go1.25); `api/go1.25.txt` | ✓ |
| 122 | 1.25: эксперименты Green Tea GC и `encoding/json/v2` | [go1.25](https://go.dev/doc/go1.25) (`GOEXPERIMENT=greenteagc`, `GOEXPERIMENT=jsonv2`) | ✓ |
| 123 | 1.26: `new(выражение)` | [go1.26](https://go.dev/doc/go1.26) «now allows its operand to be an expression» | ✓ |
| 124 | 1.26: Green Tea по умолчанию, `errors.AsType`, `slog.NewMultiHandler`, `reflect.Type.Fields/Methods` | [go1.26](https://go.dev/doc/go1.26); `api/go1.26.txt` | ✓ |
| 125 | Полные списки — `go.dev/doc/go1.N` | адреса страниц открыты (1.17–1.26) | ✓ |

## Прочее (вводный текст, примеры кода)
| # | Утверждение (кратко) | Подкрепление | Статус |
|---|---|---|---|
| 126 | Программа «Привет» (`os.Args[1:]`) | запуск: компилируется и работает | ✓ |
| 127 | `pp.X = 10` — автоматическое разыменование | [spec: Selectors](https://go.dev/ref/spec#Selectors) («if the type of x is a defined pointer type… x.f is shorthand for (*x).f») | ✓ |
| 128 | `case nil` в type switch | [spec: Type switches](https://go.dev/ref/spec#Type_switches) | ✓ |
| 129 | `runtime.AddCleanup(p, func(fd int){...}, fd)` — замена `SetFinalizer` | `go doc runtime.SetFinalizer` «New Go code should consider using AddCleanup instead» | ✓ |
| 130 | `//go:embed static/*` с `embed.FS` | `go doc embed` | ✓ |
| 131 | Escape-последовательности в тексте (`"a\n"`, `\.` в regexp) не потеряны | проверено поиском обратных слэшей и управляющих символов в файле | ✓ |
