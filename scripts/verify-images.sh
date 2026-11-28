#!/usr/bin/env bash
# Проверяет, что образы <docker-user>/lab4-<сервис>:<tag> реально опубликованы
# в Docker Hub и скачиваются АНОНИМНО — именно так их тянут узлы кластера.
# Для образов, которые анонимно не отдаются, различает «приватный» и «отсутствует»
# (для этого нужны рабочие креды Docker Hub в `docker login`).
#
#   ./scripts/verify-images.sh <docker-user> [tag]
#
# Список сервисов можно переопределить: SERVICES="flight bonus ticket gateway"
set -euo pipefail

user=${1:?usage: verify-images.sh <docker-user> [tag]}
tag=${2:-latest}
services=${SERVICES:-cars rental payment gateway}

# kubelet запрашивает manifest ровно так: анонимный pull-токен + GET manifest.
accept='application/vnd.docker.distribution.manifest.list.v2+json, application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.v2+json'
status=0

for svc in $services; do
  repo="$user/lab4-$svc"

  token=$(curl -fsSL --max-time 30 \
    "https://auth.docker.io/token?service=registry.docker.io&scope=repository:$repo:pull" \
    2>/dev/null | jq -r '.token // empty' 2>/dev/null || true)
  if [[ -z $token ]]; then
    echo "ERROR     $repo:$tag — Docker Hub не выдал pull-токен (недоступен?)"
    status=1
    continue
  fi

  code=$(curl -s -o /dev/null -w '%{http_code}' --max-time 30 \
    -H "Authorization: Bearer $token" -H "Accept: $accept" \
    "https://registry-1.docker.io/v2/$repo/manifests/$tag")

  if [[ $code == 200 ]]; then
    echo "OK        $repo:$tag — публичный, кластер скачает"
    continue
  fi

  # Анонимно не отдаётся: выясняем, существует ли образ вообще.
  if docker manifest inspect "$repo:$tag" > /dev/null 2>&1; then
    echo "PRIVATE   $repo:$tag — образ существует, но репозиторий приватный."
    echo "          Кластер скачает его только anonymously: сделайте репозиторий публичным"
    echo "          (Docker Hub → репозиторий → Settings → Visibility → Public)."
  else
    echo "MISSING   $repo:$tag — образа нет в Docker Hub (анонимный ответ registry: HTTP $code)."
    echo "          Проверьте имя образа в логе шага сборки и секрет DOCKER_USERNAME."
  fi
  status=1
done

exit $status
