# swarm_service_restart
Пример бесшовного обновления сервисов в docker swarm

Для запуска необходимо исправить:
* tank/load.yaml - phantom.address на имя хоста, на котором будет запускаться docker stack

Порядок запуска:
1) Внести правки
2) Запустить стек `./start_docker_swarm.sh`
3) Убедиться, что все поднялось в дашборде HAProxy. Адрес из текущего примера - http://docker-swarm-leader.local:8404/health, эндпоинт GO-приложения -  http://docker-swarm-leader.local/
4) Нагрузить стек с помощью YandexTank `./start_load.sh`
5) Запустить обновление сервиса GO-приложения `./update_service.sh`

