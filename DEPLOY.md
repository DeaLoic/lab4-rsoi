# Деплой в managed kubernetes-кластер

Настройка провайдер-агностична: подойдёт любой Managed Kubernetes (Yandex Cloud,
DigitalOcean, GKE, EKS и т.п.) — кластер подключается одним секретом с kubeconfig,
всё остальное (ingress, postgres, helm-деплой сервисов) делается одинаково.

## Что нужно от кластера

- 2–3 worker-ноды 2 GB / 1 CPU;
- класс StorageClass по умолчанию (есть у всех managed-провайдеров, PVC postgres
  создаётся без явного `storageClassName`);
- возможность создать LoadBalancer (ingress-nginx создаст его сам).

## Настройка (один раз)

1. Создать кластер у провайдера и скачать kubeconfig:

   | Провайдер | Команда |
   |---|---|
   | Yandex Cloud | `yc managed-kubernetes cluster get-credentials <cluster> --external` |
   | DigitalOcean | `doctl kubernetes cluster kubeconfig save <cluster>` |
   | GKE | `gcloud container clusters get-credentials <cluster>` |
   | EKS | `aws eks update-kubeconfig --name <cluster>` |

2. Проверить доступ: `kubectl cluster-info`.

3. Задать секреты в Settings → Secrets and variables → Actions репозитория:

   | Секрет | Значение |
   |---|---|
   | `DOCKER_USERNAME` | логин в Docker Hub |
   | `DOCKER_PASSWORD` | пароль или Access Token |
   | `KUBE_CONFIG` | `base64` содержимого `~/.kube/config` |

   ```shell
   base64 -w0 ~/.kube/config   # результат положить в секрет KUBE_CONFIG
   ```

4. Запушить в `master` — CI соберёт образы, опубликует их в Docker Hub и
   задеплоит всё в кластер (см. `.github/workflows/classroom.yml`).

## Что делает CI

1. `go vet` / `go test` / `go build`;
2. `docker compose build --push` — образы `<DOCKER_USERNAME>/lab4-*:latest`;
3. подключается к кластеру по `KUBE_CONFIG`;
4. если в кластере ещё нет ingress-контроллера — ставит `ingress-nginx`
   (создаётся LoadBalancer, провайдер выдаёт ему внешний IP/hostname);
5. `scripts/deploy.sh` — postgres (`kube/postgres.yaml`) + 4 helm-релиза
   (`charts/service` + `values/*.yaml`);
6. подставляет внешний адрес ingress в `v3/postman/environment.json`
   (поле `baseUrl`);
7. запускает autograding: `./scripts/test-script.sh v3 payment test`
   (глушит и поднимает deployment `payment`).

## Ручной деплой (без CI)

Если kubectl уже указывает на кластер, а образы запушены:

```shell
./scripts/deploy.sh <docker-username> test          # namespace test
./scripts/ingress-url.sh                            # http://<внешний адрес>
```

Ingress-контроллер вручную (обычно ставит CI, шаг идемпотентный):

```shell
helm repo add ingress-nginx https://kubernetes.github.io/ingress-nginx
helm upgrade --install ingress-nginx ingress-nginx/ingress-nginx \
  -n ingress-nginx --create-namespace
```

## Kubeconfig для CI (Yandex Cloud)

Kubeconfig от `yc managed-kubernetes cluster get-credentials` авторизуется
через `yc` (exec-плагин) — на CI-раннере его нет. Для секрета `KUBE_CONFIG`
нужен токен сервисного аккаунта кластера (один раз, локально):

```shell
kubectl create serviceaccount ci-deployer -n kube-system
kubectl create clusterrolebinding ci-deployer \
  --clusterrole=cluster-admin \
  --serviceaccount=kube-system:ci-deployer
cat <<'EOF' | kubectl apply -f -
apiVersion: v1
kind: Secret
metadata:
  name: ci-deployer-token
  namespace: kube-system
  annotations:
    kubernetes.io/service-account.name: ci-deployer
type: kubernetes.io/service-account-token
EOF

./scripts/make-kubeconfig.sh > ci-kubeconfig
base64 -w0 ci-kubeconfig    # результат — в секрет KUBE_CONFIG
```

### Группа безопасности узлов

В Яндекс Облаке действует принцип «всё, что не разрешено, — запрещено».
Балансировщик ingress-nginx доставляет трафик на узлы через NodePort, поэтому
в группе безопасности **группы узлов** нужно правило: входящий TCP `30000-32767`
от `0.0.0.0/0`. Без него внешний адрес выдастся, но приложение не ответит.

```shell
NG=<имя группы узлов>      # yc managed-kubernetes node-group list
for sg in $(yc managed-kubernetes node-group get "$NG" --format json \
    | jq -r '[.. | .security_group_ids? // empty | .[]] | unique | .[]'); do
  yc vpc security-group update-rules "$sg" --add-rule \
    "description=lab4-nodeports,direction=ingress,protocol=tcp,from-port=30000,to-port=32767,v4-cidrs=[0.0.0.0/0]"
done
```

## Заметки по провайдерам

- **Yandex Cloud / DigitalOcean** — kubeconfig содержит встроенные креды,
  работает из CI как есть. Рекомендуются как самый простой вариант.
- **GKE** — стандартный kubeconfig вызывает `gke-gcloud-auth-plugin`, которого
  нет на CI-раннере. Проще сгенерировать kubeconfig для service account'а
  (например, через `gcloud container clusters get-credentials` + сервисный ключ
  exec-плагин) либо выбрать другого провайдера.
- **EKS** — на раннере должны стоять `aws` CLI и `AWS_ACCESS_KEY_ID` /
  `AWS_SECRET_ACCESS_KEY`, либо использовать kubeconfig со статическим токеном.

После каждого пуша в `master` helm делает `upgrade --install`, поэтому деплой
идемпотентен: тот же кластер можно переиспользовать между прогонами.

