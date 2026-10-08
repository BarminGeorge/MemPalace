.PHONY: build vet test test-unit test-integration run up down up-prod k8s-start k8s-tunnel k8s-up k8s-pods k8s-scale k8s-down k8s-stop

build:
	cd backend && go build ./...

vet:
	cd backend && go vet ./...

test: test-unit test-integration

test-unit:
	cd backend && go test ./tests/unit/...

test-integration:
	cd backend && go test ./tests/integration/...

run:
	cd backend && go run ./cmd/server

up:
	docker compose --env-file .env -f deploy/docker-compose.yml -f deploy/docker-compose.override.yml up --build

down:
	docker compose --env-file .env -f deploy/docker-compose.yml -f deploy/docker-compose.override.yml down




NS ?= stage
REPLICAS ?= 3
IMAGE ?= mempalace:dev

k8s-start:
	minikube start
	minikube addons enable ingress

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
