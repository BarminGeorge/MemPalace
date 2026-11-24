.PHONY: build vet lint test test-unit test-integration run up down up-prod k8s-start k8s-tunnel k8s-up k8s-pods k8s-scale k8s-down k8s-stop logs-up logs-down logs-ui metrics-up metrics-down metrics-dashboard metrics-vmui telegram-secret helm-repos grafana-dashboards grafana-ui obs-repos obs-up obs-render obs-down obs-grafana-ui obs-prometheus-ui obs-loki-ui obs-tempo-ui demo-up demo-down demo-forward demo-logs demo-status demo-rolling demo-rolling-undo demo-bg demo-canary demo-ab demo-shadow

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

all-up: k8s-start k8s-up logs-up metrics-up k8s-tunnel

all-down: logs-down metrics-down k8s-down k8s-stop



NS ?= stage
REPLICAS ?= 3
IMAGE ?= mempalace:dev

k8s-start:
	minikube start
	minikube addons enable ingress
	kubectl wait --namespace ingress-nginx --for=condition=available deploy/ingress-nginx-controller --timeout=180s
	kubectl wait --namespace ingress-nginx --for=condition=ready pod -l app.kubernetes.io/component=controller --timeout=180s

k8s-tunnel:
	minikube tunnel

k8s-up:
	docker build -f deploy/Dockerfile -t $(IMAGE) .
	minikube image load $(IMAGE)
	kubectl wait --namespace ingress-nginx --for=condition=ready pod -l app.kubernetes.io/component=controller --timeout=180s
	kubectl apply -k deploy/k8s/overlays/$(NS) || (kubectl wait --namespace ingress-nginx --for=condition=ready pod -l app.kubernetes.io/component=controller --timeout=180s && kubectl apply -k deploy/k8s/overlays/$(NS))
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

helm-repos:
	helm repo add vm https://victoriametrics.github.io/helm-charts/ --force-update
	helm repo update vm

logs-up: helm-repos
	kubectl apply -f deploy/k8s/logging/namespace.yaml
	helm upgrade --install vls vm/victoria-logs-single --version $(VLS_VERSION) --namespace logging --wait -f deploy/k8s/logging/vls-values.yaml
	helm upgrade --install collector vm/victoria-logs-collector --version $(COLLECTOR_VERSION) --namespace logging --wait -f deploy/k8s/logging/collector-values.yaml
	kubectl apply -f deploy/k8s/logging/ingress.yaml

logs-down:
	kubectl delete -f deploy/k8s/logging/ingress.yaml --ignore-not-found
	helm uninstall collector --namespace logging
	helm uninstall vls --namespace logging

# http://logs.mempalace.local/select/vmui/
logs-ui:
	kubectl -n logging port-forward svc/vls-victoria-logs-single-server 9428:9428

MONITORING_NS ?= monitoring
VM_RELEASE ?= vm
VM_VERSION ?= 0.95.2
TELEGRAM_BOT_TOKEN ?=

metrics-up: helm-repos
	helm upgrade --install $(VM_RELEASE) vm/victoria-metrics-k8s-stack --version $(VM_VERSION) --namespace $(MONITORING_NS) --create-namespace --wait --timeout 10m -f deploy/k8s/monitoring/vm-values.yaml -f deploy/k8s/alerting/alertmanager-values.yaml
	$(MAKE) telegram-secret
	kubectl apply -n $(MONITORING_NS) -f deploy/k8s/monitoring/vmpodscrape.yaml
	kubectl apply -f deploy/k8s/monitoring/slo-prober.yaml
	kubectl apply -f deploy/k8s/alerting/vm-rule-business.yaml -f deploy/k8s/alerting/vm-rule-runtime.yaml
	$(MAKE) metrics-dashboard
	$(MAKE) grafana-dashboards

metrics-down:
	kubectl delete -f deploy/k8s/alerting/vm-rule-business.yaml -f deploy/k8s/alerting/vm-rule-runtime.yaml --ignore-not-found
	kubectl delete -f deploy/k8s/monitoring/slo-prober.yaml --ignore-not-found
	kubectl delete -n $(MONITORING_NS) -f deploy/k8s/monitoring/vmpodscrape.yaml --ignore-not-found
	kubectl -n $(MONITORING_NS) delete configmap mempalace-vmui-dashboards --ignore-not-found
	kubectl -n $(MONITORING_NS) delete configmap mempalace-grafana-dashboards --ignore-not-found
	helm uninstall $(VM_RELEASE) --namespace $(MONITORING_NS) --ignore-not-found

TELEGRAM_SECRET_FILE ?= deploy/k8s/alerting/telegram-secret.yaml

telegram-secret:
ifeq ($(strip $(TELEGRAM_BOT_TOKEN)),)
	kubectl apply -f $(TELEGRAM_SECRET_FILE)
else
	kubectl create secret generic alertmanager-telegram -n $(MONITORING_NS) --from-literal=bot-token="$(TELEGRAM_BOT_TOKEN)" --dry-run=client -o yaml | kubectl apply -f -
endif

metrics-dashboard:
	kubectl -n $(MONITORING_NS) create configmap mempalace-vmui-dashboards --from-file=deploy/k8s/monitoring/vmui-dashboard.json --dry-run=client -o yaml | kubectl apply -f -

metrics-vmui:
	kubectl -n $(MONITORING_NS) port-forward svc/vmsingle-vm-victoria-metrics-k8s-stack 8428:8428

grafana-dashboards:
	kubectl -n $(MONITORING_NS) create configmap mempalace-grafana-dashboards --from-file=deploy/k8s/monitoring/grafana/dashboards --dry-run=client -o yaml | kubectl label --local -f - grafana_dashboard=1 -o yaml | kubectl apply -f -

#  URL: http://localhost:3000, Логин: admin
# пароль: kubectl -n monitoring get secret vm-grafana -o jsonpath="{.data.admin-password}" | % { [Text.Encoding]::UTF8.GetString([Convert]::FromBase64String($_)) }
grafana-ui:
	kubectl -n $(MONITORING_NS) port-forward svc/vm-grafana 3000:80

# Observability stack (LGTM): Prometheus, Loki, Tempo, Grafana Alloy, Grafana.
OBS_NS ?= monitoring
OBS_SH := deploy/observability/stack.sh
ifeq ($(OS),Windows_NT)
OBS_BASH := "C:/Program Files/Git/bin/bash.exe"
else
OBS_BASH := bash
endif

obs-repos:
	helm repo add prometheus-community https://prometheus-community.github.io/helm-charts --force-update
	helm repo add grafana https://grafana.github.io/helm-charts --force-update
	helm repo add grafana-community https://grafana-community.github.io/helm-charts --force-update
	helm repo update

obs-up: obs-repos
	$(OBS_BASH) $(OBS_SH) install $(OBS_NS)

obs-render: obs-repos
	$(OBS_BASH) $(OBS_SH) render $(OBS_NS)

obs-down:
	helm uninstall grafana --namespace $(OBS_NS) --ignore-not-found
	helm uninstall alloy --namespace $(OBS_NS) --ignore-not-found
	helm uninstall tempo --namespace $(OBS_NS) --ignore-not-found
	helm uninstall loki --namespace $(OBS_NS) --ignore-not-found
	helm uninstall prometheus --namespace $(OBS_NS) --ignore-not-found

# URL: http://localhost:3000, login admin / observability-course
obs-grafana-ui:
	kubectl -n $(OBS_NS) port-forward svc/grafana 3000:80

obs-prometheus-ui:
	kubectl -n $(OBS_NS) port-forward svc/prometheus 9090:80

obs-loki-ui:
	kubectl -n $(OBS_NS) port-forward svc/loki 3100:3100

obs-tempo-ui:
	kubectl -n $(OBS_NS) port-forward svc/tempo 3200:3200

# Deployment strategies demo: minikube + Envoy Gateway Gateway API.
DEMO_SH := deploy/k8s/strategies/demo.sh
ifeq ($(OS),Windows_NT)
DEMO_BASH := "C:/Program Files/Git/bin/bash.exe"
else
DEMO_BASH := bash
endif

demo-up demo-down demo-forward demo-logs demo-status demo-rolling demo-rolling-undo demo-bg demo-canary demo-ab demo-shadow:
	$(DEMO_BASH) $(DEMO_SH) $(patsubst demo-%,%,$@)

