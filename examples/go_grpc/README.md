# Работа с gRPC-интерфейсом Tarantool DB из Go

Пример доступен с версии Tarantool DB 3.4.0.

В этом руководстве описано, как сохранить proto-контракты из gRPC Gateway,
сгенерировать по ним Go-код и использовать его в клиентском приложении.
Приложение создаёт, читает, изменяет и удаляет записи в собственном кластере Tarantool DB.

Руководство включает следующие шаги:

* [Пререквизиты](#пререквизиты)
* [Запуск стенда](#запуск-стенда)
* [Определение конфигурации](#определение-конфигурации)
* [Сохранение proto-контрактов](#сохранение-proto-контрактов)
* [Генерация Go-кода](#генерация-go-кода)
* [Запуск приложения](#запуск-приложения)
* [Остановка стенда](#остановка-стенда)

## Пререквизиты

Для выполнения примера требуются:

* установленный [Docker-образ](https://www.tarantool.io/docs/tdb/ru/3_x/install_and_upgrade/install/install_docker) Tarantool DB версии 3.4.0 или выше;
* приложение Docker Compose и утилиты `make` и OpenSSL 3;
* Go версии 1.24.0 или выше;
* компилятор [Protocol Buffers (`protoc`)](https://protobuf.dev/installation/).
   Компилятор `protoc` устанавливается отдельно от Go-плагинов `protoc-gen-go` и
   `protoc-gen-go-grpc`. Перед генерацией кода компилятор **должен быть доступен через `PATH`**;
* утилита `grpcurl` для сохранения контрактов;
* исходные файлы примера `go_grpc`.

> [!NOTE]
> Есть два способа получить исходные файлы примера:
>
> * Репозиторий [github.com/tarantool/tarantooldb-examples](https://github.com/tarantool/tarantooldb-examples/tree/release-3x/master).
>   Пример `go_grpc` расположен в директории `examples/go_grpc`.
> * Отдельный архив [go_grpc.zip](https://download-directory.github.io/?url=https%3A%2F%2Fgithub.com%2Ftarantool%2Ftarantooldb-examples%2Ftree%2Frelease-3x%2Fmaster%2Fexamples%2Fgo_grpc&filename=go_grpc), скачанный из этого репозитория.

## Запуск стенда

Для успешного запуска должны быть свободны следующие порты:

* 3301;
* 8081;
* 9081–9082;
* 9091–9092.

Перейдите в директорию примера `go_grpc`:

```shell
cd examples/go_grpc
```

Запустите стенд:

```shell
make start
```

Запущенный стенд состоит из:

* кластера Tarantool DB:
  * 1 роутер;
  * 2 набора реплик по 2 хранилища;
* 2 экземпляров gRPC Gateway;
* 1 узла etcd;
* 1 узла [Tarantool Cluster Manager](https://www.tarantool.io/docs/tdb/ru/3_x/getting_started#getting_started-tcm) (TCM).

После запуска должны работать все контейнеры, кроме
[init_host](../up_with_docker_compose/README.md#контейнер-init_host).
Этот контейнер настраивает шардирование и применяет миграции, после чего удаляется.

Также после запуска кластера становится доступен веб-интерфейс TCM.
Для входа в TCM откройте в браузере адрес [http://localhost:8081](http://localhost:8081).
Логин и пароль для входа:

* **Username**: `admin`
* **Password**: `secret`

Выберите кластер **Go gRPC example** и откройте вкладку **Stateboard**.
Узлы, предоставляющие gRPC-интерфейс, отображаются как `grpc-gateway-1` и `grpc-gateway-2`.

| Интерфейс | Адрес |
| --- | --- |
| gRPC первого шлюза | `localhost:9091` |
| gRPC второго шлюза | `localhost:9092` |
| Метрики первого шлюза | `http://localhost:9081/metrics` |
| Метрики второго шлюза | `http://localhost:9082/metrics` |
| Роутер (iproto) | `localhost:3301` |

## Определение конфигурации

Топология, пользователи и [технологические роли](https://www.tarantool.io/docs/tdb/ru/3_x/admin_guide/model/roles) кластера заданы в конфигурационном файле `cluster/config.yml`.
Параметры шлюзов задаются в файлах `cluster/grpc-gateway-1.yml`
и `cluster/grpc-gateway-2.yml`. Для сохранения proto-контрактов в файлах включён gRPC reflection
(опция `config.server.enable_reflection: true`).

При запуске применяется миграция `cluster/migrations/scenario/001_books.lua`.
Она создаёт пустой спейс `books` с полями `id`, `bucket_id`, `title` и `author`.
Ключ шардирования спейса `books` — это поле `id`, значение `bucket_id` вычисляет шлюз.

В веб-интерфейсе TCM откройте вкладку **Tuples** и выберите спейс `books`.

## Сохранение proto-контрактов

Перейдите из директории примера в директорию клиентского приложения:

```shell
cd go
```

Сохраните описание CRUD API и все его зависимости из запущенного шлюза:

```shell
grpcurl -plaintext -proto-out-dir proto localhost:9091 describe tdb.crud.v1.Crud
```

Файлы появятся в директории `proto`:

* `tdb/crud/v1/service.proto` — сервис CRUD и его методы;
* остальные файлы в `tdb/crud/v1/` — сообщения запросов и ответов;
* `tdb/shared/v1/options.proto` — параметры выполнения запросов;
* `tdb/shared/v1/value.proto` — типизированные значения `Value` и записи `Record`.

> [!NOTE]
> Reflection используется только для получения схем. Сгенерированный Go-клиент
> работает без reflection. Директории `go/proto` и `go/gen` исключены из Git.

## Генерация Go-кода

В директории `go` установите плагины для `protoc`:

```shell
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.11
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
export PATH="$(go env GOPATH)/bin:$PATH"
```

Запустите генерацию:

```shell
bash generate.sh
```

В директории `gen` появятся Go-типы сообщений и gRPC-клиент `CrudClient`.

Узнать больше о плагинах и параметрах генерации можно в документации Go:

- [Go quick start](https://grpc.io/docs/languages/go/quickstart/)
- [Go Generated Code Guide](https://protobuf.dev/reference/go/go-generated/).

## Запуск приложения

В директории `go` запустите Go-приложение:

```shell
go run .
```

Приложение подключается к адресу `localhost:9091` и выполняет операции `Insert`, `Get`,
`Replace`, `Update`, `Select` и `Delete` для записи с `id=1` в спейсе `books`.
Приложение добавляет книгу «The Hobbit», затем читает её карточку, заменяет карточку
данными иллюстрированного издания, уточняет полное имя автора и выбирает
обновлённую запись. В конце приложение удаляет созданную карточку.

Вывод:

```text
Insert: The Hobbit
Get: The Hobbit
Replace: The Hobbit: Illustrated Edition
Update: John Ronald Reuel Tolkien
Select: 1 record(s)
Delete: true
```

> [!NOTE]
> После успешного выполнения запись удаляется, поэтому приложение можно запустить
> повторно. Если запись с идентификатором `id=1` уже существует, `Insert` завершится ошибкой.
> Приложение не будет заменять существующие данные.

Для обращения ко второму шлюзу выполните команду ниже:

```shell
go run . -addr localhost:9092
```

В файле `main.go` подключение создаётся через `grpc.NewClient`, а методы вызываются
через сгенерированный `pb.NewCrudClient`. Формат записей в контракте задан
как `tdb.shared.v1.Record`: поля книги содержат типизированные значения `Value`.
Для идентификатора используется `uintValue`, для названия и автора — `stringValue`.

> [!NOTE]
> После изменения контрактов сохраните proto повторно из используемой версии шлюза
> и выполните команду `bash generate.sh`.

## Остановка стенда

Чтобы остановить стенд, вернитесь из директории `go` в директорию примера
и выполните команду `make stop`:

```shell
cd ..
make stop
```

Команда `make stop` удаляет контейнеры и сеть примера вместе с данными стенда.
Сохранённые proto-файлы и сгенерированный Go-код остаются локально.
