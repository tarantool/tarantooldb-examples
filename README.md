# Примеры Tarantool DB

В этой ветке репозитория собраны запускаемые Docker-примеры для Tarantool DB 3.x. Каждый пример — это
самостоятельный стенд с файлами конфигурации, исходным кодом и файлом с пошаговой инструкцией.

Скачать исходные файлы всех примеров для Tarantool Database 3.1.1 можно единым архивом в формате `.zip`:
[tarantooldb-examples 3.1.1](https://github.com/tarantool/tarantooldb-examples/archive/refs/tags/3.1.1.zip).

В архиве каждый пример расположен в директории `examples/<имя примера>`.
Исходные файлы других версий доступны на странице [тегов](https://github.com/tarantool/tarantooldb-examples/tags) репозитория.

Чтобы запустить пример, перейдите в его директорию и выполните следующую команду:

```shell
make start
```

Для остановки стенда выполните команду ниже:

```shell
make stop
```

Подробности работы приведены в файле документации соответствующего примера. Для работы примеров требуются
установленный [Docker-образ](https://www.tarantool.io/docs/tdb/ru/3_x/install_and_upgrade/install/install_docker)
Tarantool DB и приложение Docker Compose; некоторые примеры дополнительно требуют
установленных Docker-образов Grafana и Prometheus,
утилиту [tt CLI](https://www.tarantool.io/docs/tdb/ru/3_x/install_and_upgrade/install_tt),
Go или Java.

## Список примеров

### Развертывание кластера

- [Запуск кластера из одного узла через Docker Compose](examples/all_in_one/deploy_one_node.md) — развертывание кластера Tarantool DB из одного узла с нестандартным способом начального запуска шардирования.
- [Запуск кластера через Docker Compose](examples/up_with_docker_compose/deploy_docker_compose.md) — запуск кластера Tarantool DB с помощью Docker Compose.
- [Запуск Tarantool DB вручную](examples/up_with_tt/deploy_tt.md) — локальное развертывание Tarantool DB с помощью утилиты tt CLI.
- [Запуск кластера без централизованной конфигурации](examples/up_without_etcd/up_without_etcd.md) — запуск кластера через Docker Compose без etcd.
- [Запуск кластера как централизованного хранилища конфигураций](examples/tdb_as_config_storage/tdb_as_config_storage.md) — развертывание кластера Tarantool DB в качестве централизованного хранилища конфигураций.

### Работа с данными

- [Запись и получение бинарных данных](examples/binary_data/binary_data.md) — запись и чтение бинарных данных в шардированном спейсе через модуль CRUD.
- [JSON-пути](examples/json_path/json_path.md) — обновление данных в спейсе через JSON-пути.
- [Использование спейсов на движке vinyl](examples/vinyl/vinyl.md) — работа со спейсами на движке vinyl.
- [Фильтрация и итерация в read view с помощью CRUD](examples/read_view/read_view_crud_select.md) — использование операций `select` и `pairs` в представлениях для чтения через модуль CRUD.

### Миграции и изменение схемы

- [Изменение схемы данных с помощью space:format()](examples/migrations/migrations_space_format.md) — изменение схемы данных типового приложения методом `space:format()`.
- [Миграция данных с помощью space:upgrade()](examples/space_upgrade/migrations_space_upgrade.md) — миграция данных, в том числе несовместимые изменения формата спейса.
- [Обновление схемы через tt CLI](examples/tt_schema_upgrade/tt_schema_upgrade.md) — обновление схемы Tarantool DB с помощью утилиты tt CLI.

### Модули и технологические роли

- [Архивация устаревших данных](examples/cooler/cooler_example.md) — перенос устаревших кортежей из спейса memtx в vinyl.
- [Автоматическое удаление устаревших кортежей](examples/expirationd/expirationd_example.md) — автоматическое удаление кортежей старше заданного времени через настройку конфигурации.
- [Проверка устаревших кортежей пользовательскими функциями](examples/expirationd_user_logic/expirationd_user_logic.md) — удаление устаревших кортежей с помощью пользовательских функций.
- [Запись и получение данных в словаре](examples/dictionary/dictionary_example.md) — запись данных в словарь и получение записей с обогащением из словаря.
- [Работа со словарём с ограниченными правами](examples/dictionary_user/dictionary_user_example.md) — работа со словарями через пользователя с минимально необходимыми правами.

### Мониторинг и диагностика

- [Создание пользовательской метрики](examples/custom_metrics/custom_metrics.md) — создание произвольной метрики и её просмотр в Grafana.
- [Проверка работоспособности кластера](examples/healthcheck/healthcheck.md) — проверка здоровья кластера с помощью роли `roles.healthcheck`.
- [Логирование медленных запросов](examples/slow_log/slow_log_example.md) — запись медленных запросов в журнал для функций и CRUD-запросов.
- [Трассировка с использованием Jaeger](examples/tracing/tracing_jaeger.md) — настройка трассировки функций и просмотр результатов в Jaeger.

### Отказоустойчивость и репликация

- [Использование координаторов отказоустойчивости](examples/failover_coordinator/failover_coordinator.md) — настройка внешних координаторов отказоустойчивости (supervised failover).
- [Использование синхронной репликации](examples/sync_replication/sync_replication.md) — запись данных в спейс с синхронной репликацией и мониторинг в Grafana.
- [Триггеры](examples/triggers/trigger.md) — конфигурация мастер-мастер и триггер для разрешения конфликтов репликации.
- [Запуск кластеров с TCF и настройка репликатора](examples/tarantool_clusters_federation/tarantool_clusters_federation.md) — запуск двух кластеров в связке с Tarantool Clusters Federation (TCF) и настройка репликатора.

### Коннекторы

- [Работа напрямую с экземпляром через Go-коннектор](examples/go_directly/connectors_go_directly.md) — выполнение операций напрямую с конкретным экземпляром через Go-коннектор.
- [Работа с кластером через CRUD с помощью Go-коннектора](examples/go_crud/connectors_go_crud.md) — запись и чтение кортежей через модуль CRUD с помощью Go-коннектора.
- [Балансировка запросов через Go-коннектор](examples/go_balancer/connectors_go_balancer.md) — балансировка запросов к роутерам через Go-коннектор под нагрузкой.
- [Замена автокодировщика в Go-коннекторе](examples/go_custom_encoder/connectors_go_custom_encoder.md) — замена автокодировщика MsgPack на собственный алгоритм в Go-коннекторе.
- [Работа напрямую с экземпляром через Java-коннектор](examples/java_directly/connectors_java_directly.md) — выполнение операций напрямую с конкретным экземпляром через Java-коннектор.
- [Работа с кластером через CRUD с помощью Java-коннектора](examples/java_crud/connectors_java_crud.md) — запись и проверка кортежей через модуль CRUD с помощью Java-коннектора.
- [Балансировка запросов через Java-коннектор](examples/java_balancer/connectors_java_balancer.md) — балансировка запросов к роутерам через Java-коннектор под нагрузкой.

### Безопасность

- [Шифрование трафика](examples/traffic_encryption/traffic_encryption.md) — настройка шифрования трафика для распределённой системы.

### Узлы-обработчики

- [Использование узлов-обработчиков](examples/tdb_worker/tdb_worker_example.md) — разработка Go-обработчиков для работы с кластером и централизованным хранилищем конфигурации.
