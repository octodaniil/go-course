// Упражнение 10.2 — Оборачивание ошибок
//
// Каждый уровень программы добавляет к ошибке свой контекст через
// fmt.Errorf("...: %w", err), не теряя исходную причину.
//
// ParsePort(s) — разобрать номер порта 1..65535:
//   - не число: `parse port "<s>": <ошибка strconv.Atoi>` — исходная ошибка
//     обёрнута: errors.Is(err, strconv.ErrSyntax) и errors.As с *strconv.NumError работают;
//   - вне диапазона: `parse port "<s>": port out of range` (ErrPortRange).
//
// ParseAddr(s) — разобрать "host:port" (разделитель — ПОСЛЕДНЕЕ двоеточие):
//   - нет двоеточия: `parse addr "<s>": missing port` (ErrMissingPort);
//   - пустой host: `parse addr "<s>": empty host` (ErrEmptyHost);
//   - ошибка порта: `parse addr "<s>": <ошибка ParsePort>`.
//
// LoadConfig(name, read) — прочитать содержимое через read(name), ожидается
// строка "addr=host:port" (пробелы и перевод строки по краям игнорируются):
//   - ошибка read: `load config <name>: <ошибка read>`;
//   - неверный формат (нет "addr="): любая ошибка с префиксом `load config <name>: `;
//   - ошибка ParseAddr: `load config <name>: <ошибка ParseAddr>`.
//
// Пример итогового текста:
//
//	load config bad: parse addr "localhost:0": parse port "0": port out of range
//
// Подсказка: strings.LastIndex, strings.Cut, strings.TrimSpace.
package wrap

import "errors"

var (
	ErrPortRange   = errors.New("port out of range")
	ErrMissingPort = errors.New("missing port")
	ErrEmptyHost   = errors.New("empty host")
)

// ParsePort разбирает номер порта.
func ParsePort(s string) (int, error) {
	// TODO: реализуй
	return 0, nil
}

// ParseAddr разбирает строку вида "host:port".
func ParseAddr(s string) (host string, port int, err error) {
	// TODO: реализуй
	return "", 0, nil
}

// Config — минимальная конфигурация.
type Config struct {
	Name string
	Host string
	Port int
}

// LoadConfig читает и разбирает конфигурацию.
func LoadConfig(name string, read func(name string) (string, error)) (Config, error) {
	// TODO: реализуй
	return Config{}, nil
}
