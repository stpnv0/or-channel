# or-channel

Пакет `or` реализует объединение произвольного количества done-каналов в один. Результирующий канал закрывается, как только закроется любой из переданных.

Используется рекурсивный подход: каналы разбиваются на пары через `select`, остаток передаётся рекурсивно.

## Структура проекта

```
4_1/
├── go.mod          # Модуль Go
├── main.go         # Пример использования
├── README.md
└── or/
    ├── or.go       # Пакет or — функция Or
    └── or_test.go  # Тесты
```

## API

```go
func Or(channels ...<-chan interface{}) <-chan interface{}
```

- **0 каналов** — возвращает `nil`.
- **1 канал** — возвращает его как есть.
- **2+ каналов** — возвращает новый канал, который закроется при закрытии любого из входных.

## Пример

```go
package main

import (
	"fmt"
	"time"

	"or-channel/or"
)

func main() {
	sig := func(after time.Duration) <-chan interface{} {
		c := make(chan interface{})
		go func() {
			defer close(c)
			time.Sleep(after)
		}()
		return c
	}

	start := time.Now()
	<-or.Or(
		sig(2*time.Hour),
		sig(5*time.Minute),
		sig(1*time.Second),
		sig(1*time.Hour),
		sig(1*time.Minute),
	)
	fmt.Printf("done after %v\n", time.Since(start))
	// done after ~1s
}
```

## Запуск

```bash
go run main.go
```

## Тесты

```bash
go test ./or/...
```
