#!/bin/bash
# --stop-signal SIGINT - принудительно передаём нужный для остановки сигнал. Необязательный параметр, т.к. SIGINT передаётся по умолчанию.
# --stop-grace-period 30s - даём контейнеру 30 секунд на graceful-остановку, если он повис или не успел остановиться - swarm подаст SIGKILL.
# --update-parallelism 1 - в один момент времени обновляем только один сервис, чтобы не вызвать повышенную нагрузку на остальные.
# --update-order stop-first - сначала останавливаем сервис, только после этого поднимаем новый экземпляр. Необязательный параметр, т.к. stop-first используется по умолчанию.
docker service update --force --stop-signal SIGINT --stop-grace-period 30s --update-parallelism 1 --update-order stop-first swarm-service-restart_goapp