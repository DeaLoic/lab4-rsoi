#!/usr/bin/env bash
# Универсальный деплой приложения в kubernetes. Работает с любым кластером,
# на который указывает текущий контекст kubectl: managed (Yandex Cloud,
# DigitalOcean, GKE, EKS, ...).
#
#   ./scripts/deploy.sh <docker-user> [namespace]
#
# <docker-user> — префикс образов в registry (например, username в Docker Hub);
# образы <docker-user>/lab4-{cars,rental,payment,gateway}:latest должны быть
# уже собраны и запушены (см. `docker compose build --push`).
set -euo pipefail

user=${1:?usage: deploy.sh <docker-user> [namespace]}
namespace=${2:-test}

echo "=== Deploy to namespace '$namespace' (cluster: $(kubectl config current-context)) ==="

kubectl create namespace "$namespace" --dry-run=client -o yaml | kubectl apply -f -

echo "--- Postgres (один инстанс, три виртуальные базы) ---"
kubectl -n "$namespace" apply -f kube/postgres.yaml
kubectl -n "$namespace" rollout status deployment/postgres --timeout=180s

echo "--- Services (helm) ---"
for svc in cars rental payment gateway; do
  helm upgrade --install "$svc" charts/service \
    -f "values/$svc.yaml" \
    --set "image=$user/lab4-$svc:latest" \
    -n "$namespace"
done

echo "--- Waiting for all pods ---"
kubectl -n "$namespace" wait -l app.kubernetes.io/part-of=lab4-rsoi pod \
  --for=condition=Ready --timeout=180s

# Данные живут в PVC между прогонами. Если предыдущий прогон упал посреди
# сценария, машина могла остаться зарезервированной и первый же тест
# (available: true) завалится. Сброс делает каждый прогон детерминированным.
echo "--- Reset test data ---"
kubectl -n "$namespace" exec deployment/postgres -- \
  psql -U program -d cars -c "UPDATE cars SET availability = true" || true
kubectl -n "$namespace" exec deployment/postgres -- \
  psql -U program -d rentals -c "TRUNCATE rental" || true
kubectl -n "$namespace" exec deployment/postgres -- \
  psql -U program -d payments -c "TRUNCATE payment" || true

echo "--- Done. External URL: $(./scripts/ingress-url.sh) ---"
