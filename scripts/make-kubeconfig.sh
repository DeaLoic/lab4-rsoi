#!/usr/bin/env bash
# Печатает kubeconfig со статичным токеном сервисного аккаунта ci-deployer
# — для секретa KUBE_CONFIG в GitHub Actions.
#
# Зачем: kubeconfig от `yc managed-kubernetes cluster get-credentials`
# авторизуется через yc (exec-плагин), которого нет на CI-раннере. Токен
# сервисного аккаунта кластера статичен и работает откуда угодно.
#
# Перед первым запуском один раз выполнить (создаёт SA + права + токен):
#   kubectl create serviceaccount ci-deployer -n kube-system
#   kubectl create clusterrolebinding ci-deployer \
#     --clusterrole=cluster-admin \
#     --serviceaccount=kube-system:ci-deployer
#   cat <<'EOF' | kubectl apply -f -
#   apiVersion: v1
#   kind: Secret
#   metadata:
#     name: ci-deployer-token
#     namespace: kube-system
#     annotations:
#       kubernetes.io/service-account.name: ci-deployer
#   type: kubernetes.io/service-account-token
#   EOF
#
# Использование (запускать локально при работающем kubectl):
#   ./scripts/make-kubeconfig.sh > ci-kubeconfig
#   base64 -w0 ci-kubeconfig          # результат — в секрет KUBE_CONFIG
set -euo pipefail

server=$(kubectl config view --minify -o jsonpath='{.clusters[0].cluster.server}')
ca=$(kubectl config view --minify --raw -o jsonpath='{.clusters[0].cluster.certificate-authority-data}' 2>/dev/null || true)
token=$(kubectl -n kube-system get secret ci-deployer-token \
  -o jsonpath='{.data.token}' | base64 -d)

echo "# CI kubeconfig for $server (service account ci-deployer)"
echo "apiVersion: v1"
echo "kind: Config"
echo "clusters:"
echo "- cluster:"
echo "    server: $server"
if [[ -n $ca ]]; then
  echo "    certificate-authority-data: $ca"
else
  echo "    insecure-skip-tls-verify: true"
fi
echo "  name: lab4"
echo "contexts:"
echo "- context:"
echo "    cluster: lab4"
echo "    user: ci-deployer"
echo "  name: ci-deployer"
echo "current-context: ci-deployer"
echo "users:"
echo "- name: ci-deployer"
echo "  user:"
echo "    token: $token"
