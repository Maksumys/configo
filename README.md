# configo

Небольшая библиотека для загрузки конфигурации в Go. Берёт значения из нескольких источников и мержит их в один типизированный struct.

## Зачем

Надоело писать в каждом проекте одно и то же: читаем yaml, потом идём по env-переменным, потом где-то дефолты. Configo делает всё это за вас и в правильном порядке приоритетов.

## Установка

```
go get github.com/Maksumys/configo
```

## Как работает

Источники мержатся в таком порядке (каждый следующий перебивает предыдущий):

```
дефолты из тегов  →  файл (json/yaml)  →  переменные окружения
```

То есть если порт задан в yaml как 8080, а в ENV стоит APP_PORT=9000 — итоге будет 9000.

## Быстрый старт

Описываете свой конфиг как обычный struct, вешаете теги:

```go
type Config struct {
    Http struct {
        Host string `configo:"host" default:"127.0.0.1"`
        Port int    `configo:"port" default:"80"`
    } `configo:"http"`
}
```

Парсите:

```go
cfg, err := configo.Parse[Config](configo.Option{
    Path:       "config.yaml",
    Key:        "server",     // секция внутри файла
    EnvPrefix:  "APP",
    EnvInclude: true,
})
```

Готово, дальше просто пользуетесь `cfg.Http.Host` и `cfg.Http.Port`.

Если ошибка при запуске — смерть: используйте `MustParse`, он упадёт с паникой вместо того чтобы работать с нулевыми значениями.

```go
cfg := configo.MustParse[Config](configo.Option{...})
```

## Теги

| Тег | Что делает |
|---|---|
| `configo:"name"` | Привязывает поле к ключу в конфиге/env |
| `configo:"-"` | Поле игнорируется полностью |
| `default:"value"` | Дефолтное значение, если нигде больше не задано |

Работают типы: `string`, `bool`, `int` / `int8..64`, `uint` / `uint8..64`, вложенные struct, указатели на всё вышеперечисленное, `[]string`.

## Пример с файлом

Есть `config.yaml`:

```yaml
server:
  http:
    host: localhost
    port: 8080
```

Тогда:

```go
type Config struct {
    Http struct {
        Host string `configo:"host" default:"127.0.0.1"`
        Port int    `configo:"port" default:"80"`
    } `configo:"http"`
}

cfg, err := configo.Parse[Config](configo.Option{
    Path: "config.yaml",
    Key:  "server",
})
// cfg.Http.Host == "localhost"
// cfg.Http.Port == 8080
```

`Key` — это секция верхнего уровня в файле, внутрь которой смотрит парсер. Удобно, когда в одном файле хранятся настройки нескольких сервисов.

## Пример с ENV

Переменные окружения соответствуют пути к полю. Разделитель — `_`, префикс задаётся через `EnvPrefix`.

Для конфига выше и `EnvPrefix: "APP"` нужно выставить:

```
APP_SERVER_HTTP_HOST=10.0.0.1
APP_SERVER_HTTP_PORT=9000
```

Без префикса:

```
SERVER_HTTP_HOST=10.0.0.1
```

## Экспорт конфига

Если нужно распечатать итоговый конфиг, например в логи или сгенерировать `.env`-файл:

```go
// JSON
fmt.Println(configo.MarshalConf(configo.FormatJson, "", "server", cfg))

// ENV-формат
fmt.Println(configo.MarshalConf(configo.FormatEnv, "APP", "server", cfg))
```

ENV-вывод будет выглядеть примерно так:

```
APP_SERVER_HTTP_HOST=localhost
APP_SERVER_HTTP_PORT=8080
```
