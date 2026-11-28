#!/usr/bin/env bash
# Печатает внешний адрес ingress-контроллера в виде http://<ip|hostname>.
# Провайдеры назначают LoadBalancer'у либо IP (Yandex, DO), либо hostname
# (GKE, EKS) — поддержаны оба варианта. Ждёт назначения до 5 минут.
set -euo pipefail

svc="ingress-nginx-controller"

for _ in $(seq 1 60); do
  addr=$(kubectl -n ingress-nginx get svc "$svc" \
    -o jsonpath='{.status.loadBalancer.ingress[0].ip}' 2>/dev/null || true)
  if [[ -z $addr ]]; then
    addr=$(kubectl -n ingress-nginx get svc "$svc" \
      -o jsonpath='{.status.loadBalancer.ingress[0].hostname}' 2>/dev/null || true)
  fi
  if [[ -n $addr ]]; then
    echo "http://$addr"
    exit 0
  fi
  sleep 5
done

echo "error: ingress-nginx external address not assigned within 5m" >&2
exit 1
