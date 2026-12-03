SERVICES := user-service gameapp-service gateway-service accesslog-service device-service gameuser-service

# 每个服务的 wire.go 所在目录（相对于服务目录）
WIRE_DIRS := \
	user-service:cmd/user-service \
	gameapp-service:cmd/gameapp-service \
	gateway-service:cmd/gateway-service \
	accesslog-service:cmd/accesslog-service \
	device-service:cmd/device.service \
	gameuser-service:cmd/gameuser-service

DOCKER ?= docker
IMAGE_REGISTRY ?= kratos-demo
IMAGE_TAG ?= latest
PLATFORM ?= linux/amd64
K8S_NAMESPACE ?= kratos-demo
USER_SERVICE_CONTAINER ?= user-service
GAMEAPP_SERVICE_CONTAINER ?= gameapp-service
GATEWAY_SERVICE_CONTAINER ?= gateway-service

# ---------------------------------------------------------------------------
# 代码生成：wire / proto / build
# ---------------------------------------------------------------------------

.PHONY: generate
generate:
	@set -e; \
	for pair in $(WIRE_DIRS); do \
		service=$${pair%%:*}; \
		wire_dir=$${pair#*:}; \
		echo "[wire] $$service -> $$wire_dir"; \
		(cd $$service/$$wire_dir && GOWORK=off wire); \
	done

.PHONY: api
api:
	@for service in $(SERVICES); do \
		echo "[api] $$service"; \
		$(MAKE) -C $$service api; \
	done

.PHONY: config
config:
	@for service in $(SERVICES); do \
		echo "[config] $$service"; \
		$(MAKE) -C $$service config; \
	done

.PHONY: generate-all
generate-all: api config generate
	@echo "✅ proto + wire 全部生成完成"

.PHONY: all
all: generate-all
	@for service in $(SERVICES); do \
		echo "[build] $$service"; \
		GOWORK=off $(MAKE) -C $$service build; \
	done
	@echo "✅ all 完成"

# ---------------------------------------------------------------------------
# Docker / K8s
# ---------------------------------------------------------------------------

.PHONY: docker-build
docker-build:
	@set -e; \
	for service in $(SERVICES); do \
		echo "Building $(IMAGE_REGISTRY)/$$service:$(IMAGE_TAG)"; \
		$(DOCKER) build --platform $(PLATFORM) -t $(IMAGE_REGISTRY)/$$service:$(IMAGE_TAG) ./$$service; \
	done

.PHONY: docker-build-user-service
docker-build-user-service:
	$(DOCKER) build --platform $(PLATFORM) -t $(IMAGE_REGISTRY)/user-service:$(IMAGE_TAG) ./user-service

.PHONY: docker-build-gameapp-service
docker-build-gameapp-service:
	$(DOCKER) build --platform $(PLATFORM) -t $(IMAGE_REGISTRY)/gameapp-service:$(IMAGE_TAG) ./gameapp-service

.PHONY: docker-build-gateway-service
docker-build-gateway-service:
	$(DOCKER) build --platform $(PLATFORM) -t $(IMAGE_REGISTRY)/gateway-service:$(IMAGE_TAG) ./gateway-service

.PHONY: docker-build-user-service-offline
docker-build-user-service-offline:
	$(MAKE) -C user-service build-linux-amd64
	$(DOCKER) build -f ./user-service/Dockerfile.offline -t $(IMAGE_REGISTRY)/user-service:$(IMAGE_TAG) ./user-service

.PHONY: docker-build-gameapp-service-offline
docker-build-gameapp-service-offline:
	$(MAKE) -C gameapp-service build-linux-amd64
	$(DOCKER) build -f ./gameapp-service/Dockerfile.offline -t $(IMAGE_REGISTRY)/gameapp-service:$(IMAGE_TAG) ./gameapp-service

.PHONY: docker-build-gateway-service-offline
docker-build-gateway-service-offline:
	$(MAKE) -C gateway-service build-linux-amd64
	$(DOCKER) build -f ./gateway-service/Dockerfile.offline -t $(IMAGE_REGISTRY)/gateway-service:$(IMAGE_TAG) ./gateway-service

.PHONY: docker-push
docker-push:
	@set -e; \
	for service in $(SERVICES); do \
		echo "Pushing $(IMAGE_REGISTRY)/$$service:$(IMAGE_TAG)"; \
		$(DOCKER) push $(IMAGE_REGISTRY)/$$service:$(IMAGE_TAG); \
	done

.PHONY: docker-push-user-service
docker-push-user-service:
	$(DOCKER) push $(IMAGE_REGISTRY)/user-service:$(IMAGE_TAG)

.PHONY: docker-push-gameapp-service
docker-push-gameapp-service:
	$(DOCKER) push $(IMAGE_REGISTRY)/gameapp-service:$(IMAGE_TAG)

.PHONY: docker-push-gateway-service
docker-push-gateway-service:
	$(DOCKER) push $(IMAGE_REGISTRY)/gateway-service:$(IMAGE_TAG)

.PHONY: docker-build-push
docker-build-push: docker-build docker-push

.PHONY: docker-build-push-user-service
docker-build-push-user-service: docker-build-user-service docker-push-user-service

.PHONY: docker-build-push-gameapp-service
docker-build-push-gameapp-service: docker-build-gameapp-service docker-push-gameapp-service

.PHONY: docker-run-user-service
docker-run-user-service:
	$(DOCKER) run -d --name $(USER_SERVICE_CONTAINER) \
		-p 8000:8000 \
		-p 9100:9100 \
		-v $(CURDIR)/user-service/configs/config.docker.yaml:/data/conf/config.yaml:ro \
		$(IMAGE_REGISTRY)/user-service:$(IMAGE_TAG)

.PHONY: docker-run-gameapp-service
docker-run-gameapp-service:
	$(DOCKER) run -d --name $(GAMEAPP_SERVICE_CONTAINER) \
		-p 8088:8088 \
		-p 9200:9200 \
		-v $(CURDIR)/gameapp-service/configs/config.docker.yaml:/data/conf/config.yaml:ro \
		$(IMAGE_REGISTRY)/gameapp-service:$(IMAGE_TAG)

.PHONY: docker-run-gateway-service
docker-run-gateway-service:
	$(DOCKER) run -d --name $(GATEWAY_SERVICE_CONTAINER) \
		-p 8080:8080 \
		-p 9000:9000 \
		-v $(CURDIR)/gateway-service/configs/config.docker.yaml:/data/conf/config.yaml:ro \
		$(IMAGE_REGISTRY)/gateway-service:$(IMAGE_TAG)

.PHONY: docker-deploy-user-service-offline
docker-deploy-user-service-offline: docker-build-user-service-offline
	-$(DOCKER) rm -f $(USER_SERVICE_CONTAINER)
	$(MAKE) docker-run-user-service DOCKER=$(DOCKER) IMAGE_REGISTRY=$(IMAGE_REGISTRY) IMAGE_TAG=$(IMAGE_TAG) USER_SERVICE_CONTAINER=$(USER_SERVICE_CONTAINER)

.PHONY: docker-deploy-gameapp-service-offline
docker-deploy-gameapp-service-offline: docker-build-gameapp-service-offline
	-$(DOCKER) rm -f $(GAMEAPP_SERVICE_CONTAINER)
	$(MAKE) docker-run-gameapp-service DOCKER=$(DOCKER) IMAGE_REGISTRY=$(IMAGE_REGISTRY) IMAGE_TAG=$(IMAGE_TAG) GAMEAPP_SERVICE_CONTAINER=$(GAMEAPP_SERVICE_CONTAINER)

.PHONY: docker-deploy-gateway-service-offline
docker-deploy-gateway-service-offline: docker-build-gateway-service-offline
	-$(DOCKER) rm -f $(GATEWAY_SERVICE_CONTAINER)
	$(MAKE) docker-run-gateway-service DOCKER=$(DOCKER) IMAGE_REGISTRY=$(IMAGE_REGISTRY) IMAGE_TAG=$(IMAGE_TAG) GATEWAY_SERVICE_CONTAINER=$(GATEWAY_SERVICE_CONTAINER)

.PHONY: k8s-apply
k8s-apply:
	kubectl apply -k k8s

.PHONY: k8s-delete
k8s-delete:
	kubectl delete -k k8s

.PHONY: k8s-set-images
k8s-set-images:
	kubectl -n $(K8S_NAMESPACE) set image deployment/user-service user-service=$(IMAGE_REGISTRY)/user-service:$(IMAGE_TAG)
	kubectl -n $(K8S_NAMESPACE) set image deployment/gameapp-service gameapp-service=$(IMAGE_REGISTRY)/gameapp-service:$(IMAGE_TAG)
	kubectl -n $(K8S_NAMESPACE) set image deployment/gateway-service gateway-service=$(IMAGE_REGISTRY)/gateway-service:$(IMAGE_TAG)
	kubectl -n $(K8S_NAMESPACE) set image deployment/accesslog-service accesslog-service=$(IMAGE_REGISTRY)/accesslog-service:$(IMAGE_TAG)
	kubectl -n $(K8S_NAMESPACE) set image deployment/gameuser-service gameuser-service=$(IMAGE_REGISTRY)/gameuser-service:$(IMAGE_TAG)

.PHONY: k8s-set-image-user-service
k8s-set-image-user-service:
	kubectl -n $(K8S_NAMESPACE) set image deployment/user-service user-service=$(IMAGE_REGISTRY)/user-service:$(IMAGE_TAG)
