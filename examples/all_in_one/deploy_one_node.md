# Запуск кластера из одного узла через Docker Compose

В этом руководстве показано, как развернуть кластер Tarantool DB из одного узла с помощью Docker Compose.
В примере применяется нестандартный способ первоначального запуска модуля [шардирования](https://www.tarantool.io/docs/tdb/ru/3_x/admin_guide/sharding)
— с помощью встроенного модуля.
Этот способ можно включить через конфигурацию кластера:

```yaml
groups:
  all_in_one:
    app:
      module: app.vshard_bootstrapper
```

Содержание:

* [Пререквизиты](#пререквизиты)
* [Запуск стенда](#запуск-стенда)
* [Используемые файлы](#используемые-файлы)
* [Остановка кластера](#остановка-кластера)

## Пререквизиты

Для выполнения примера требуются:

* установленный [Docker-образ](https://www.tarantool.io/docs/tdb/ru/3_x/install_and_upgrade/install/install_docker) Tarantool DB;
* приложение Docker Compose;
* исходные файлы примера `all_in_one`.

>[!NOTE]
> Есть два способа получить исходные файлы примера:
>
> * Архив с полной документацией Tarantool DB, полученный по почте или скачанный в [личном кабинете tarantool.io](https://www.tarantool.io/en/accounts/customer_zone/packages/tarantooldb/release/documentation).
>   Пример архива: `tarantooldb-documentation-3.1.1.tar.gz`.
>   Пример `all_in_one` расположен в таком архиве в директории `./doc/examples/all_in_one/`.
>
> * Отдельный архив с исходными файлами всех примеров нужной версии. Как скачать архив, см. в [README репозитория](../../README.md).
>   В архиве пример `all_in_one` расположен в директории `examples/all_in_one`.

## Запуск стенда

Перейдите в директорию примера `all_in_one`:

```shell
cd examples/all_in_one/
```

Запустите стенд:

```shell
make start
```

Запущенный стенд состоит из:

- кластера Tarantool DB из одного узла. Этот узел одновременно выполняет роль и роутера, и хранилища;
- кластера etcd из 3 узлов;
- одного узла [Tarantool Cluster Manager](https://www.tarantool.io/docs/tdb/ru/3_x/getting_started#getting_started-tcm) (TCM).

После запуска должны работать все контейнеры, кроме [init_host](../up_with_docker_compose/deploy_docker_compose.md#контейнер-init_host).

Также после запуска кластера становится доступен веб-интерфейс TCM.
Для входа в TCM откройте в браузере адрес [http://localhost:8081](http://localhost:8081).
Логин и пароль для входа:

- **Username**: `admin`
- **Password**: `secret`

После применения настроек кластер будет выглядеть так:

![](images/tcm-stateboard-1_node.png)

## Используемые файлы

В руководстве используются следующие файлы примера `all_in_one`:

* `cluster/` — директория с файлами для запуска кластера Tarantool DB:
  * `config.yml` — конфигурация и топология кластера;
  * `docker-compose.yml` — описание узлов кластера Tarantool DB;
  * `migrations/scenario` — директория, содержащая файлы с описанием миграций;
* `tools/` — директория с файлами для запуска кластера etcd и TCM:
  * `docker-compose.yml` — описание узлов кластера etcd;
  * `tcm.yml` — конфигурация для запуска [Tarantool Cluster Manager](https://www.tarantool.io/ru/doc/latest/reference/tooling/tcm/);
* `Makefile` — инструкции для утилиты `make` для запуска и остановки всего стенда.

## Остановка кластера

Остановить кластер можно так:

```shell
make stop
```
