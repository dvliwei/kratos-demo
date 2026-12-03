#!/usr/bin/env sh
set -eu

ROOT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
DOCKER_BIN=${DOCKER:-/Users/liwei/.orbstack/bin/docker}
IMAGE_REGISTRY=${IMAGE_REGISTRY:-kratos-demo}
IMAGE_TAG=${IMAGE_TAG:-latest}
USER_SERVICE_CONTAINER=${USER_SERVICE_CONTAINER:-user-service}

make -C "$ROOT_DIR" docker-deploy-user-service-offline \
  DOCKER="$DOCKER_BIN" \
  IMAGE_REGISTRY="$IMAGE_REGISTRY" \
  IMAGE_TAG="$IMAGE_TAG" \
  USER_SERVICE_CONTAINER="$USER_SERVICE_CONTAINER"
