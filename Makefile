.PHONY: build vet lint test test-unit test-integration run up down up-prod k8s-start k8s-tunnel k8s-up k8s-pods k8s-scale k8s-down k8s-stop logs-up logs-down logs-ui

build:
	cd backend && go build ./...

vet:
	cd backend && go vet ./...

lint:
	cd backend && golangci-lint run

test: test-unit test-integration

test-unit:
	cd backend && go test ./internal/... ./tests/unit/...

test-integration:
	cd backend && go test -tags integration ./tests/integration/...

run:
	cd backend && go run ./cmd/server

up:
	docker compose --env-file .env -f deploy/docker-compose.yml -f deploy/docker-compose.override.yml up --build

down:
	docker compose --env-file .env -f deploy/docker-compose.yml -f deploy/docker-compose.override.yml down

all-up: k8s-start k8s-up logs-up k8s-tunnel

all-down: logs-down k8s-down k8s-stop



NS ?= stage
REPLICAS ?= 3
IMAGE ?= mempalace:dev

k8s-start:
	minikube start
	minikube addons enable ingress
	kubectl wait --namespace ingress-nginx --for=condition=available deploy/ingress-nginx-controller --timeout=180s

k8s-tunnel:
	minikube tunnel

k8s-up:
	docker build -f deploy/Dockerfile -t $(IMAGE) .
	minikube image load $(IMAGE)
	kubectl apply -k deploy/k8s/overlays/$(NS)
	kubectl wait --for=condition=ready pod/postgres-0 -n $(NS) --timeout=180s
	kubectl wait --for=condition=complete job/migrate -n $(NS) --timeout=180s
	kubectl wait --for=condition=available deploy/app -n $(NS) --timeout=180s
	kubectl get pods -n $(NS)

k8s-pods:
	kubectl get pods -n $(NS)

k8s-scale:
	kubectl scale deploy/app -n $(NS) --replicas=$(REPLICAS)
	kubectl wait --for=condition=available deploy/app -n $(NS) --timeout=180s
	kubectl get pods -n $(NS)

k8s-down:
	kubectl delete -k deploy/k8s/overlays/$(NS)

k8s-stop:
	minikube stop

VLS_VERSION ?= 0.13.10
COLLECTOR_VERSION ?= 0.3.8

logs-up:
	kubectl apply -f deploy/k8s/logging/namespace.yaml
	helm upgrade --install vls vm/victoria-logs-single --version $(VLS_VERSION) --namespace logging --wait -f deploy/k8s/logging/vls-values.yaml
	helm upgrade --install collector vm/victoria-logs-collector --version $(COLLECTOR_VERSION) --namespace logging --wait -f deploy/k8s/logging/collector-values.yaml
	kubectl apply -f deploy/k8s/logging/ingress.yaml

logs-down:
	kubectl delete -f deploy/k8s/logging/ingress.yaml --ignore-not-found
	helm uninstall collector --namespace logging
	helm uninstall vls --namespace logging

logs-ui:
	kubectl -n logging port-forward svc/vls-victoria-logs-single-server 9428:9428
