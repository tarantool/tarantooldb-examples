(upgrade_guide-schema-upgrade-tt)=
# Обновление схемы через tt CLI

В этом руководстве показано, как обновить cхему Tarantool DB с помощью утилиты tt CLI.


(upgrade_guide-schema-upgrade-tt-prereq)=
## Пререквизиты

Для выполнения примера требуются:

* установленные [Docker-образы](install_docker-image) Tarantool DB, Prometheus и Grafana;
* приложение Docker Compose;
* исходные файлы примера `tt_schema_upgrade`.

  ```{admonition} Примечание
  :class: note

  Есть два способа получить исходные файлы примера:

  * Архив с полной документацией Tarantool DB, полученный по почте или скачанный в [личном кабинете tarantool.io](https://www.tarantool.io/en/accounts/customer_zone/packages/tarantooldb/release/documentation).
    Пример архива: `tarantooldb-documentation-3.1.1.tar.gz`.
    Пример `tt_schema_upgrade` расположен в таком архиве в директории `./doc/examples/tt_schema_upgrade/`.
    
  * Отдельный архив с исходными файлами всех примеров нужной версии. Как скачать архив, см. в [README репозитория](../../README.md).
    В архиве пример `tt_schema_upgrade` расположен в директории `examples/tt_schema_upgrade`.
  ```

(upgrade_guide-schema-upgrade-tt-start_example)=
## Запуск стенда

Перейдите в директорию примера `tt_schema_upgrade`:

```shell
cd ./doc/examples/tt_schema_upgrade/
```

Запустите кластер Tarantool DB:

```shell
make start
```

Запущенный стенд состоит из:

- кластера Tarantool DB:
  - 2 роутера;
  - 2 набора реплик по 3 хранилища;
  - 1 [Tarantool Cluster Manager](getting_started-tcm) (TCM);
- кластера etcd из 3 узлов.

После запуска должны работать все контейнеры, кроме [init_host](admin_guide-deploy_docker_compose-init_host).
Также после запуска становится доступен веб-интерфейс TCM.

Для входа в TCM откройте в браузере адрес [http://localhost:8081](http://localhost:8081).
Логин и пароль для входа:

- **Username**: `admin`
- **Password**: `secret`

В TCM откройте вкладку **Stateboard**.

В кластере появится предупреждение о необходимости обновить схему БД:
![](/install_and_upgrade/images/warning.png)

(upgrade_guide-schema-upgrade-tt-upgrade)=
## Обновление схемы

Чтобы обновить схему через tt CLI, используйте команду `tt replicaset upgrade`.
Для этого:

1. Зайдите в контейнер `tarantool-router-msk`:

   ```shell
   docker exec  -it cluster-tarantool-router-msk-1 /bin/bash
   ```

2. Последовательно обновите схемы на нужных наборах реплик:

    ```shell
      tt replicaset upgrade admin:secret-cluster-cookie@tarantool-router-msk:3301
      tt replicaset upgrade admin:secret-cluster-cookie@tarantool-router-spb:3301
      tt replicaset upgrade admin:secret-cluster-cookie@tarantool-storage-1-msk:3301
      tt replicaset upgrade admin:secret-cluster-cookie@tarantool-storage-2-msk:3301
    ```

В параметрах команды можно указать адрес любого экземпляра в наборе реплик.
Предупреждение об устарешей схеме БД пропадет после успешного обновления схемы.

Обновление схемы также будет отражено в логах:

```
tarantool-router-msk-1  | 2025-10-09 08:44:55.876 [1] main/104/interactive/box.upgrade upgrade.lua:1591 I> Recovering snapshot with schema version 3.1.0
tarantool-router-msk-1  | 2025-10-09 08:44:55.901 [1] main/104/interactive/box.load_cfg load_cfg.lua:1229 W> Your schema version is 3.1.0 while Tarantool 3.4.0-0-gea61d3a20 requires a more recent schema version. Please, consider using box.schema.upgrade().
tarantool-router-msk-1  | 2025-10-09 08:44:55.928 [1] main/104/interactive/tarantool.config log.lua:74 W> The schema version 3.1.0 is outdated, the latest version is 3.3.0. Please, consider using box.schema.upgrade().
tarantool-router-msk-1  | 2025-10-09 08:44:55.928 [1] main/129/box.watcher/tarantool.config log.lua:74 W> The schema version 3.1.0 is outdated, the latest version is 3.3.0. Please, consider using box.schema.upgrade().
tarantool-router-msk-1  | 2025-10-09 08:46:10.299 [1] main/180/tt_migrations.executor/box.upgrade upgrade.lua:1632 I> set schema version to 3.3.0
```

Проверить, что схема успешно обновлена, можно с помощью вызова `box.info.schema_version`. После обновления схемы значение `schema_version` увеличится.

(upgrade_guide-schema-upgrade-tt-stop_example)=
## Остановка стенда

Остановить стенд можно так:

```shell
make stop
```
