SHELL := /bin/bash
BASE_DIR := tt

ifneq ($(shell command -v docker-compose version),)
    DOCKER_COMPOSE = docker-compose
endif

ifneq ($(shell docker compose version 2>/dev/null),)
    DOCKER_COMPOSE = docker compose
endif

ifndef DOCKER_COMPOSE
    $(error "Не найден docker-compose или docker compose")
endif

.SILENT: start
start:
	bash certs/gen.sh
	docker network inspect tarantooldb_network >/dev/null 2>&1 || docker network create tarantooldb_network
	cd $(BASE_DIR)/tools \
		&& $(DOCKER_COMPOSE) up -d \
		&& $(DOCKER_COMPOSE) exec -T tcm-1 bash -c "\
			tools/client/wait_etcd_ready.sh 15 http://etcd1:2379 \
			&& tools/client/wait_etcd_ready.sh 15 http://etcd2:2379 \
			&& tools/client/wait_etcd_ready.sh 15 http://etcd3:2379 \
			&& tt cluster publish http://etcd1:2379/tdb config.yml --force \
			&& tools/client/wait_config_ready.sh 25 http://etcd1:2379/tdb \
			&& echo Load config done"
	cd $(BASE_DIR)/cluster && $(DOCKER_COMPOSE) up -d

stop:
	cd $(BASE_DIR)/cluster && $(DOCKER_COMPOSE) down
	cd $(BASE_DIR)/tools && $(DOCKER_COMPOSE) down
	docker container prune -f
	docker network prune -f
