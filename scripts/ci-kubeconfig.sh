#!/usr/bin/env bash
# Готовит kubeconfig на CI-раннере: читает переменную окружения KUBE_CONFIG
# (base64-строка либо готовый YAML — результат scripts/make-kubeconfig.sh)
# и записывает его в $HOME/.kube/config.
#
# В workflow секрет передаётся через env, а не вставляется в тело команды:
#
#   - name: Setup kubectl
#     env:
#       KUBE_CONFIG: ${{ secrets.KUBE_CONFIG }}
#     run: ./scripts/ci-kubeconfig.sh
set -euo pipefail

: "${KUBE_CONFIG:?переменная KUBE_CONFIG не задана}"

looks_like_kubeconfig() {
  grep -q '^apiVersion:' <<<"$1"
}

cfg=$(printf '%s' "$KUBE_CONFIG" | base64 -d 2>/dev/null || true)
if ! looks_like_kubeconfig "$cfg"; then
  cfg=$KUBE_CONFIG # секрет хранит не base64, а сам kubeconfig
fi
if ! looks_like_kubeconfig "$cfg"; then
  echo "KUBE_CONFIG не похож на kubeconfig: нет строки 'apiVersion:'" >&2
  exit 1
fi

mkdir -p "$HOME/.kube"
printf '%s\n' "$cfg" > "$HOME/.kube/config"
chmod 600 "$HOME/.kube/config"

kubectl cluster-info
