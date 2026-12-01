# Размещение курса на сервере

Сайт рассчитан на небольшую группу (друзья, команда): у каждого свой аккаунт, свой код
упражнений и свой прогресс, есть общая таблица «Друзья».

## Как это устроено

```
 интернет ──► caddy (HTTPS) ──► web ──(внутренняя сеть, токен)──► runner
                                 │                                  │
                         /data: аккаунты,                  компилирует и запускает
                         прогресс, код учеников            код учеников, без интернета
```

- **web** (`cmd/web -mode=server`) — главы, аккаунты, прогресс. Чужой код здесь не выполняется.
  Работает от непривилегированного пользователя, файловая система только для чтения, кроме `/data`.
- **runner** (`cmd/runner`) — компилирует и запускает код. Отдельный контейнер:
  - внутренняя сеть `sandbox` — нет выхода в интернет, нет доступа к данным сайта (тома `/data` у него нет);
  - каждый запуск — под отдельным uid в своём каталоге `0700`, по истечении времени убиваются
    все процессы этого uid; тесты — 30 с, программы — 10 с, вывод ограничен;
  - лимиты контейнера: 1,5 ГБ памяти, 512 процессов, 2 CPU; не больше 4 запусков одновременно;
  - урезанные capabilities, `no-new-privileges`, корневая ФС только для чтения.
- **caddy** — HTTPS-сертификат Let's Encrypt автоматически.

> Это разумная изоляция для сайта «для своих», но не уровень публичного Go Playground
> (там gVisor). Не открывай регистрацию всем подряд — используй код приглашения.

## Что понадобится

- VPS с Linux (Ubuntu 22.04/24.04), **2 ГБ RAM**, 2 CPU, 20 ГБ диска — подойдёт любой
  провайдер за ~5 $/мес.
- Домен (или поддомен) с A-записью на IP сервера.

## Установка

```bash
# 1. Docker
curl -fsSL https://get.docker.com | sh

# 2. Код курса
git clone https://github.com/octodaniil/go-course.git
cd go-course

# 3. Настройки
cp deploy/.env.example deploy/.env
nano deploy/.env        # COURSE_DOMAIN, COURSE_INVITE, RUNNER_TOKEN (openssl rand -hex 32)

# 4. Запуск (первая сборка — несколько минут: прогревается кэш компилятора)
docker compose -f deploy/docker-compose.yml --env-file deploy/.env up -d --build
```

Открой `https://твой-домен`, зарегистрируйся с кодом приглашения и отправь друзьям ссылку и код.

## Обслуживание

| Задача | Команда |
|---|---|
| Обновить курс | `git pull && docker compose -f deploy/docker-compose.yml --env-file deploy/.env up -d --build` |
| Логи | `docker compose -f deploy/docker-compose.yml logs -f web runner` |
| Бэкап данных | `docker run --rm -v gocourse_course_data:/d -v $PWD:/b alpine tar czf /b/backup.tgz -C /d .` |
| Восстановить | `docker run --rm -v gocourse_course_data:/d -v $PWD:/b alpine tar xzf /b/backup.tgz -C /d` |

Данные пользователей — в томе `gocourse_course_data`: `users.json` (имена и хеши паролей
PBKDF2-SHA256), `sessions.json`, `users/<id>/progress.json` и `users/<id>/code/...`.

## Рабочий экземпляр: https://go.bukhvin.ru

Курс развёрнут на общем сервере, не по схеме выше: вместо Caddy TLS снимает nginx хоста,
образы собирает GitHub Actions (`.github/workflows/deploy.yml`) и при каждом пуше в `main`
выкатывает их командой `pj update go-course <sha>`. Конфиги стека — `deploy/bukhvin-piter/`;
на сервере они правятся руками, CI их не трогает. Из-за общей памяти runner ограничен
512 МБ и одним запуском за раз.

## Локальная проверка серверного режима без Docker

```bash
RUNNER_TOKEN=dev go run ./cmd/runner -addr 127.0.0.1:8081 -work /tmp/runs -isolate=false
RUNNER_TOKEN=dev COURSE_INVITE=test go run ./cmd/web -mode=server -addr 127.0.0.1:8095 -data ./data -runner http://127.0.0.1:8081
```
