# Docker and Kubernetes Deployment

This repository contains six independently packaged Kratos services:

| Service | HTTP | gRPC | Image |
| --- | --- | --- | --- |
| `gateway-service` | `8080` | `9000` | `kratos-demo/gateway-service:latest` |
| `user-service` | `8000` | `9100` | `kratos-demo/user-service:latest` |
| `gameapp-service` | `8088` | `9200` | `kratos-demo/gameapp-service:latest` |
| `gameuser-service` | `8110` | `9500` | `kratos-demo/gameuser-service:latest` |
| `device-service` | `8100` | `9400` | `kratos-demo/device-service:latest` |
| `accesslog-service` | `8003` | `9300` | `kratos-demo/accesslog-service:latest` |

## Build Images

Build all service images from the repository root:

```bash
make docker-build
```

Build only `user-service`:

```bash
make docker-build-user-service
```

If Docker Hub or your registry mirror is unavailable, build `user-service` with the offline Dockerfile. This uses a locally compiled Linux binary and does not pull a base image:

```bash
make docker-build-user-service-offline
```

If your shell is not using OrbStack's Docker CLI, pass it explicitly:

```bash
make docker-build-user-service-offline DOCKER=/Users/liwei/.orbstack/bin/docker
```

Run `user-service` locally against MySQL and Redis installed on your Mac:

```bash
make docker-run-user-service DOCKER=/Users/liwei/.orbstack/bin/docker
```

Build and redeploy `user-service` locally in one step:

```bash
make docker-deploy-user-service-offline DOCKER=/Users/liwei/.orbstack/bin/docker
```

Or use the helper script:

```bash
sh scripts/deploy-user-service-offline.sh
```

Use a real registry and tag when preparing images for a Kubernetes cluster:

```bash
make docker-build IMAGE_REGISTRY=registry.example.com/kratos-demo IMAGE_TAG=v1.0.0
make docker-push IMAGE_REGISTRY=registry.example.com/kratos-demo IMAGE_TAG=v1.0.0
```

For `user-service` only:

```bash
make docker-build-push-user-service IMAGE_REGISTRY=registry.example.com/kratos-demo IMAGE_TAG=v1.0.0
```

If your cluster CPU architecture is different, override `PLATFORM`:

```bash
make docker-build PLATFORM=linux/arm64
```

## Deploy to Kubernetes

Before deploying `gameuser-service`, initialize the supplied player tables and create the `gameuser-service-database` and `gameuser-service-auth` Secrets. The auth Secret supplies a separate `GAMEUSER_JWT_SECRET` of at least 32 bytes for player login tokens. Follow [the player service instructions](gameuser-service/README.md). Its default deployment uses one replica with node ID 0; every concurrent instance requires a different node ID. Gateway player login connects to `gameuser-service:9500`.

Apply the example manifests:

```bash
kubectl apply -k k8s
```

If the manifests are already deployed and you only need to update image tags:

```bash
make k8s-set-images IMAGE_REGISTRY=registry.example.com/kratos-demo IMAGE_TAG=v1.0.0
```

Update only the `user-service` image:

```bash
make k8s-set-image-user-service IMAGE_REGISTRY=registry.example.com/kratos-demo IMAGE_TAG=v1.0.0
```

Expose the gateway locally for a quick check:

```bash
kubectl -n kratos-demo port-forward svc/gateway-service 8080:8080
```

## External Dependencies

The Kubernetes configs expect these Service DNS names to exist in the cluster:

| Dependency | Expected address |
| --- | --- |
| MySQL | `mysql:3306` |
| Redis | `redis:6379` |
| RabbitMQ | `rabbitmq:5672` |

Do not use `127.0.0.1` for cross-service communication in Kubernetes. Inside a Pod, `127.0.0.1` points only to the same container.

For production, move database passwords, JWT secrets, and RabbitMQ credentials from ConfigMaps to Kubernetes Secrets.
