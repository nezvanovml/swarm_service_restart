#!/bin/bash
docker build -f Dockerfile . --progress=plain -t goapp:latest
docker stack deploy --compose-file docker-compose-haproxy-swarm.yml swarm-service-restart