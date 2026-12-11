# Замена автокодировщика на свой алгоритм с помощью Go-коннектора

В примере приложение записывает кортежи пачками в спейс через выбранный роутер.
После записи приложение читает добавленные кортежи.
За счёт замены автокодировщика в MsgPack на свой алгоритм производительность записи в примере повышена на 20%.
В качестве примера производится также чтение записанных значений и их декодирование
собственным алгоритмом.

Содержание:

* [](user_guide-go_encoder-prereq)
* [](user_guide-go_encoder-space)
* [](user_guide-go_encoder-start_example)
* [](user_guide-go_encoder-run_application)
* [](user_guide-go_encoder-stop_example)

(user_guide-go_encoder-prereq)=
## Пререквизиты

Для выполнения примера требуются:

* установленный [Docker-образ](install_docker-image) Tarantool DB;
* приложение Docker Compose;
* исходные файлы примера `go_custom_encoder`.

  ```{admonition} Примечание
  :class: note

  Есть два способа получить исходные файлы примера:

  * Архив с полной документацией Tarantool DB, полученный по почте или скачанный в [личном кабинете tarantool.io](https://www.tarantool.io/en/accounts/customer_zone/packages/tarantooldb/release/documentation).
    Пример архива: `tarantooldb-documentation-3.1.1.tar.gz`.
    Пример `go_custom_encoder` расположен в таком архиве в директории `./doc/examples/go_custom_encoder/`.
    
  * Отдельный архив с исходными файлами всех примеров нужной версии. Как скачать архив, см. в [README репозитория](../../README.md).
    В архиве пример `go_custom_encoder` расположен в директории `examples/go_custom_encoder`.
  ```
 
(user_guide-go_encoder-space)=
## Формат спейса

Формат спейса в приложении и в кластере отличается.
В приложении указаны только пользовательские поля:

```{literalinclude} go/main.go
:start-at: type TestRecord
:end-before: func (c *TestRecord) EncodeMsgpack
:language: go
:dedent:
```

В базе данных в этом спейсе есть дополнительное поле `bucket_id` -- ключ шардирования:

```{literalinclude} tt/cluster/migrations/scenario/001_test.lua
:start-at: box.schema.space.create
:end-before: helpers.register_sharding_key
:language: lua
:dedent:
```

При кодировании данных в поле `bucket_id` записывается `nil`.
При декодировании поле `bucket_id` пропускается.

(user_guide-go_encoder-start_example)=
## Запуск стенда

Для успешного запуска должны быть свободны следующие порты:

* 2379
* 3301--3308
* 8081

Перейдите в директорию `go_custom_encoder/tt`:

```shell
cd ./doc/examples/go_custom_encoder/tt
```

Стенд состоит из:

- кластера Tarantool DB:
  - 2 роутера;
  - 2 набора реплик по 3 хранилища;
- кластера etcd из 3 узлов;
- 1 [Tarantool Cluster Manager](getting_started-tcm) (TCM);
- клиентского приложения, подающего нагрузку.

Запустите всё, кроме клиентского приложения, следующей командой:

```shell
make start
```

После запуска должны работать все контейнеры, кроме [init_host](admin_guide-deploy_docker_compose-init_host).

Также после запуска кластера становится доступен веб-интерфейс TCM.
Для входа в TCM откройте в браузере адрес [http://localhost:8081](http://localhost:8081).
Логин и пароль для входа:

- **Username**: `admin`
- **Password**: `secret`

В TCM откройте вкладку **Stateboard**. После применения настроек кластер будет выглядеть так:

![](/images/tcm-stateboard.png)

Выберите в наборе реплик `router-msk` узел `router-msk` и в открывшемся окне перейдите на вкладку **Terminal**.
Во вкладке **Terminal** проверьте наличие спейса `test`:

```lua
box.space
```

Спейс `test` должен присутствовать в выводе, он создается при запуске кластера.

(user_guide-go_encoder-run_application)=
## Запуск приложения

Откройте вторую вкладку терминала.
В этой вкладке перейдите в директорию `go_custom_encoder/go`:

```shell
cd ./doc/examples/go_custom_encoder/go
```

Запустите Go-приложение:

```shell
go run -tags go_tarantool_ssl_disable main.go
```

Здесь:

* `go_tarantool_ssl_disable` -- опция, отключающая поддержку TLS.
  Так как для поддержки TLS требуется установленный OpenSSL 3.x, для простоты в примере поддержка TLS отключена.

Вывод после окончания работы приложения выглядит так:

```shell
Recorded via crud in batches of 10000 records in 120.924997ms - auto-encoder
Recorded via crud in batches of 10000 records in 96.016347ms - custom-encoder
Rows verified
```

Проверьте, что в спейсе `test` появились данные.
Для этого в веб-интерфейсе TCM перейдите на вкладку **Tuples** и выберите в списке спейс `test`.
Откроется новая вкладка с содержимым кортежей спейса `test`.

(user_guide-go_encoder-stop_example)=
## Остановка стенда

Для остановки стенда:

* В первом терминале выполните команду:

  ```shell
  make stop
  ```
  
* Во втором терминале выполните команду `Ctrl + Z`.

