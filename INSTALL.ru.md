# Установка Kyvernetria

Kyvernetria — это сборка Kubernetes, поведение которой построено на исследованиях о средних различиях между женщинами и мужчинами. Её control plane — мозаика: на каждой ноде лежат две сборки kube-apiserver из двух минорных релизов, и при первой загрузке нода случайно выбирает одну из них, уже навсегда. Эти изменения сделаны внутри самого Kubernetes, поэтому добавить Kyvernetria в работающий кластер нельзя: каждый способ на этой странице создаёт новый.

## Что можно установить

| Приложение | Что оно делает | Cozystack | Любой Kubernetes | Свой компьютер |
| --- | --- | --- | --- | --- |
| Kyvernetria | Отдельный кластер, по умолчанию из трёх нод control plane и одной рабочей | да, на виртуальных машинах | да, с помощью Helm, если в кластере есть KubeVirt | да, в Docker с помощью kind |
| Kyvernetria Handbook | Документация в виде сайта | да | да, с помощью Helm | [на сайте](https://tym83.github.io/kyvernetria/) |
| Kyvernetria Lab | Шесть упражнений в браузере | да | да, с помощью Helm | [на сайте](https://tym83.github.io/kyvernetria/lab/) |
| Kyvernetria Workbench | Всё перечисленное выше одним заказом | да | нет: ему нужны Flux и каталог Cozystack; установите чарты | нет |
| `kyvctl` | Командная строка: `kubectl` с несколькими дополнительными командами | нет, это программа | нет, это программа | да, в Linux, macOS и Windows |

Быстрее всего познакомиться с Kyvernetria [в kind на своём компьютере](#на-своём-компьютере). Установка на собственные серверы описана в разделе [«На своих машинах»](#на-своих-машинах).

## В Cozystack

[Cozystack](https://cozystack.io) — платформа для построения облаков. Её администратор подключает каталоги приложений, а тенанты заказывают из них.

### Что понадобится

- Cozystack 1.7.1 или новее: более ранние версии не умеют подключать каталог таким способом. Команды на этой странице выполнены на версии 1.8.1.
- Для подключения каталога — kubeconfig администратора платформы. Для заказа — kubeconfig тенанта или роль `super-admin` в нём. Роли `admin` доступны только приложения из состава Cozystack.
- Для кластера — виртуализация: Cozystack должен быть установлен с KubeVirt, как это и происходит по умолчанию. Документации и упражнениям она не нужна.
- Ресурсы для приложений: кластер обычного размера занимает четыре виртуальные машины, у каждой 2 vCPU, 4 ГиБ памяти и диск на 20 ГиБ. Самой маленькой мозаике нужно по 2 ГиБ памяти на каждую из трёх нод control plane, 1,5 ГиБ на рабочую ноду и по 15 ГиБ диска на каждую ноду. Документация и упражнения занимают по 16 МиБ.
- Ноды скачивают релиз с GitHub, поэтому машинам тенанта нужен доступ в интернет.

### Как получить cozypkg и flux

Понадобятся `cozypkg`, менеджер пакетов Cozystack, и программа `flux`, с помощью которой `cozypkg` скачивает каталог. Берите `cozypkg` из последнего релиза Cozystack, даже если сама платформа старше. Команды ниже кладут обе программы в `~/.local/bin`.

Linux (для процессора ARM укажите `ARCH=arm64`):

```bash
ARCH=amd64
mkdir -p ~/.local/bin && cd "$(mktemp -d)"
curl -fsSLO https://github.com/cozystack/cozystack/releases/download/v1.8.1/cozypkg-linux-$ARCH.tar.gz
curl -fsSLO https://github.com/cozystack/cozystack/releases/download/v1.8.1/cozypkg-checksums.txt
sha256sum --check --ignore-missing cozypkg-checksums.txt
tar -xzf cozypkg-linux-$ARCH.tar.gz -C ~/.local/bin cozypkg
curl -fsSLO https://github.com/fluxcd/flux2/releases/download/v2.10.2/flux_2.10.2_linux_$ARCH.tar.gz
curl -fsSLO https://github.com/fluxcd/flux2/releases/download/v2.10.2/flux_2.10.2_checksums.txt
sha256sum --check --ignore-missing flux_2.10.2_checksums.txt
tar -xzf flux_2.10.2_linux_$ARCH.tar.gz -C ~/.local/bin flux
cd - && export PATH="$HOME/.local/bin:$PATH"
```

macOS (для компьютера Mac с процессором Intel укажите `ARCH=amd64`):

```bash
ARCH=arm64
mkdir -p ~/.local/bin && cd "$(mktemp -d)"
curl -fsSLO https://github.com/cozystack/cozystack/releases/download/v1.8.1/cozypkg-darwin-$ARCH.tar.gz
curl -fsSLO https://github.com/cozystack/cozystack/releases/download/v1.8.1/cozypkg-checksums.txt
shasum -a 256 --check --ignore-missing cozypkg-checksums.txt
tar -xzf cozypkg-darwin-$ARCH.tar.gz -C ~/.local/bin cozypkg
curl -fsSLO https://github.com/fluxcd/flux2/releases/download/v2.10.2/flux_2.10.2_darwin_$ARCH.tar.gz
curl -fsSLO https://github.com/fluxcd/flux2/releases/download/v2.10.2/flux_2.10.2_checksums.txt
shasum -a 256 --check --ignore-missing flux_2.10.2_checksums.txt
tar -xzf flux_2.10.2_darwin_$ARCH.tar.gz -C ~/.local/bin flux
cd - && export PATH="$HOME/.local/bin:$PATH"
```

Каждая проверка должна вывести `OK`. После этого `cozypkg --version` выводит `cozypkg version v1.8.1`, а `flux --version` — `flux version 2.10.2`.

### Администратору: подключить каталог

Это делают один раз для всей платформы, с kubeconfig её администратора:

```bash
cozypkg tap oci://ghcr.io/tym83/kyvernetria/catalog:v0.1.3
```

```text
Tapped oci://ghcr.io/tym83/kyvernetria/catalog:v0.1.3
  OCIRepository/tap-kyvernetria-catalog
  PackageSource/kyvernetria.apps
Tapping installs nothing. Install an app with:
  cozypkg add kyvernetria.apps
A privileged install component is not installed until you confirm it with 'cozypkg add --allow-privileged'.
```

Теперь платформа знает о каталоге, но тенанты его ещё не видят. Приложения становятся доступны им, когда создан объект `Package`:

```bash
kubectl apply -f - <<EOF
apiVersion: cozystack.io/v1alpha1
kind: Package
metadata:
  name: kyvernetria.apps
spec:
  variant: default
EOF
kubectl wait package/kyvernetria.apps --for=condition=Ready --timeout=5m
```

После этого API-сервер Cozystack перезапускается, чтобы узнать о новых видах объектов. Это занимает до трёх минут. Дождитесь, пока новые виды появятся в списке и перезапуск закончится:

```bash
until kubectl api-resources --api-group=apps.cozystack.io 2>/dev/null | grep kyvernetria; do sleep 5; done
kubectl -n cozy-system rollout status deployment/cozystack-api
```

```text
kyvernetriahandbooks        apps.cozystack.io/v1alpha1   true   KyvernetriaHandbook
kyvernetrialabs             apps.cozystack.io/v1alpha1   true   KyvernetriaLab
kyvernetrias                apps.cozystack.io/v1alpha1   true   Kyvernetria
kyvernetriaworkbenches      apps.cozystack.io/v1alpha1   true   KyvernetriaWorkbench
```

**Не нажимайте Enter в ответ на все вопросы `cozypkg add`.** В выводе команды `tap` предлагается выполнить `cozypkg add kyvernetria.apps`: эта команда создаёт такой же `Package`. Но в версии 1.8.1 она сначала спрашивает, какой вариант выбрать для каждого пакета платформы, который упомянут где-либо в зависимостях и не установлен, даже если каталогу он не нужен:

```text
PackageSource: cozystack.keycloak
Available variants:
  1. default
Select variant [1]:
```

Enter здесь означает согласие. На платформе без OIDC так установятся Keycloak, его оператор и пакет `cozystack.cozyplane-cilium-crds`, который относится к другому сетевому плагину. Если вы увидели такой вопрос, нажмите Ctrl-C: пока вы не ответили на последний вопрос, ничего не создаётся. Затем воспользуйтесь манифестом.

Команда `tap` не проверяет подписи. Каталог подписан тем процессом GitHub Actions, который его собрал, и до подключения подпись можно проверить программой [cosign](https://docs.sigstore.dev/cosign/system_config/installation/):

```bash
cosign verify ghcr.io/tym83/kyvernetria/catalog:v0.1.3 \
  --certificate-identity https://github.com/tym83/kyvernetria/.github/workflows/publish.yml@refs/heads/main \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

Версия каталога, v0.1.3, не совпадает с версией дистрибутива: этот каталог устанавливает Kyvernetria v0.3.0.

### Тенанту: заказать приложения

Откройте в панели управления маркетплейс своего тенанта и выберите Kyvernetria. У всех настроек есть значения по умолчанию; чтобы подключаться к кластеру со своего компьютера, включите `external`. То же самое манифестами, для тенанта `example`:

```bash
kubectl apply -f - <<EOF
apiVersion: apps.cozystack.io/v1alpha1
kind: Kyvernetria
metadata:
  name: demo
  namespace: tenant-example
spec:
  controlPlane:
    replicas: 3
  workers:
    replicas: 1
  external: true
---
apiVersion: apps.cozystack.io/v1alpha1
kind: KyvernetriaHandbook
metadata:
  name: demo
  namespace: tenant-example
spec: {}
---
apiVersion: apps.cozystack.io/v1alpha1
kind: KyvernetriaLab
metadata:
  name: demo
  namespace: tenant-example
spec: {}
EOF
kubectl -n tenant-example get kyvernetrias,kyvernetriahandbooks,kyvernetrialabs
```

**Если не задать `storageClass`, нода теряет диск вместе с данными etcd, когда её виртуальную машину перезапускают снаружи.** Если данные кластера важны, укажите в этой настройке класс хранения платформы до того, как создадите кластер.

В столбце `READY` значение `True` появляется сразу, как только заказаны машины. После этого они устанавливаются сами; это занимает несколько минут и зависит от скорости вашего соединения с GitHub.

### Подключиться к кластеру

Kubeconfig лежит в объекте Secret `kyvernetria-<имя>-admin-kubeconfig`:

```bash
kubectl -n tenant-example get tenantsecret kyvernetria-demo-admin-kubeconfig \
  -o go-template='{{index .data "admin.svc" | base64decode}}' > kyvernetria.kubeconfig
```

Адрес в этом файле действует только внутри Cozystack. Благодаря `external: true` у API есть и внешний адрес. Запишите его в файл и дождитесь нод:

```bash
IP=$(kubectl -n tenant-example get service kyvernetria-demo -o jsonpath='{.status.loadBalancer.ingress[0].ip}')
kubectl --kubeconfig kyvernetria.kubeconfig config set-cluster kyvernetria-demo \
  --server "https://$IP:6443" --tls-server-name kyvernetria-demo.tenant-example.svc
kubectl --kubeconfig kyvernetria.kubeconfig get nodes
kyvctl --kubeconfig kyvernetria.kubeconfig mosaic
```

Последняя команда показывает, какую сборку выбрала каждая нода. Откуда взять `kyvctl`, написано в разделе [«Установить kyvctl»](#установить-kyvctl).

### Открыть документацию и упражнения

Дайте сайту собственное имя, которое указывает на ingress вашего тенанта. Какие имена подходят, знает администратор:

```bash
kubectl -n tenant-example patch kyvernetrialabs demo --type merge -p '{"spec":{"host":"lab.example.org","ingressClassName":"tenant-root"}}'
```

В `ingressClassName` указывают имя тенанта, ingress которого вы используете, чаще всего это `tenant-root`. После этого сайт открывается по адресу <http://lab.example.org>. Для документации обе настройки задают так же.

Без имени сайт может открыть только администратор платформы, потому что ролям тенанта не разрешено перенаправлять порты:

```bash
kubectl -n tenant-example port-forward service/kyvernetria-lab-demo 8080:80
```

Тогда страница доступна по адресу <http://localhost:8080>. Service документации называется `kyvernetria-handbook-demo`.

### Обновить

Возьмите актуальную версию `cozypkg`, выполните `tap` с новым тегом и посмотрите, какую ревизию скачала платформа:

```bash
kubectl -n cozy-system get ocirepository tap-kyvernetria-catalog \
  -o jsonpath='{.spec.ref.tag}{"\n"}{.status.artifact.revision}{"\n"}'
```

```text
v0.1.3
sha256:…
```

Сразу после `tap` во второй строке может оставаться прежний digest. Повторяйте команду, пока он не изменится; в нашей проверке на это ушло несколько секунд. Заказы тенантов после этого обновляются сами, добавлять каталог заново не нужно.

Обновление каталога не меняет уже установленные ноды. Обновляйте их по одной, как описано в документе [Operations](docs/OPERATIONS.md) (на английском).

### Удалить

Сначала тенанты удаляют свои заказы:

```bash
kubectl -n tenant-example delete kyvernetrias demo
kubectl -n tenant-example delete kyvernetriahandbooks demo
kubectl -n tenant-example delete kyvernetrialabs demo
```

Затем администратор удаляет пакет и отключает каталог. Команда `cozypkg del` попросит подтверждения:

```bash
cozypkg del kyvernetria.apps
cozypkg untap kyvernetria.apps
```

Вместе с заказом Kyvernetria удаляются её машины, их диски и kubeconfig, а с ними и всё, что хранилось в кластере. Если удалить пакет, пока заказы существуют, они продолжат работать, но увидеть или удалить их через `apps.cozystack.io` уже никто не сможет.

## В любом Kubernetes

Понадобятся `kubectl` и [Helm](https://helm.sh/docs/intro/install/) 3.8 или новее. Cozystack и Flux не нужны.

### Установить документацию и упражнения

```bash
helm install handbook oci://ghcr.io/tym83/charts/kyvernetria-handbook --version 0.1.3 \
  --namespace kyvernetria-docs --create-namespace --wait
helm install lab oci://ghcr.io/tym83/charts/kyvernetria-lab --version 0.1.3 \
  --namespace kyvernetria-docs --wait
kubectl -n kyvernetria-docs port-forward service/lab 8080:80
```

Откройте <http://localhost:8080>. Документация доступна через `service/handbook`. Чтобы опубликовать сайт, добавьте `--set host=lab.example.org`: чарт создаст Ingress, и сайт будет открываться по HTTP.

### Установить KubeVirt

Кластер Kyvernetria работает на виртуальных машинах, а в Kubernetes их запускает [KubeVirt](https://kubevirt.io). Если `kubectl get kubevirt --all-namespaces` показывает установку в состоянии `Deployed`, пропустите этот шаг.

Нодам вашего кластера нужна аппаратная виртуализация: на них должно быть устройство `/dev/kvm`. На арендованных виртуальных машинах это называется вложенной виртуализацией и часто выключено. Сеть кластера должна давать каждому поду адрес, к которому могут маршрутизировать трафик остальные. Calico это делает, а сеть, которую kind ставит по умолчанию, — нет, и ноды не находят друг друга. Чтобы попробовать в kind, создайте кластер с `disableDefaultCNI: true` и установите Calico.

```bash
kubectl apply --server-side -f https://github.com/kubevirt/kubevirt/releases/download/v1.10.0/kubevirt-operator.yaml
kubectl apply -f https://github.com/kubevirt/kubevirt/releases/download/v1.10.0/kubevirt-cr.yaml
kubectl -n kubevirt wait kubevirt/kubevirt --for=condition=Available --timeout=15m
```

Ключ `--server-side` обязателен. Без него kubectl отклоняет одно из определений с ошибкой `metadata.annotations: Too long`.

### Создать кластер на виртуальных машинах

Так создаётся самый маленький кластер, с одной нодой control plane и одной рабочей. Ему нужно 3,5 ГиБ памяти и не больше 40 ГиБ на диске:

```bash
helm install demo oci://ghcr.io/tym83/charts/kyvernetria --version 0.1.3 \
  --namespace kyvernetria --create-namespace \
  --set controlPlane.replicas=1,controlPlane.memory=2Gi,workers.memory=1536Mi
kubectl -n kyvernetria get virtualmachineinstances
```

Через несколько секунд в списке появятся две виртуальные машины; если он ещё пуст, повторите последнюю команду. Для мозаики укажите `controlPlane.replicas=3`. После запуска машины устанавливаются сами. В наших проверках это занимало от 6 до 16 минут, и бо́льшая часть времени уходила на загрузку релиза с GitHub.

Дождитесь control plane и запустите под, который передаёт ему соединения. Одной команды `kubectl port-forward` недостаточно, потому что она не может подключиться внутрь виртуальной машины:

```bash
kubectl -n kyvernetria wait virtualmachine/demo-cp-0 --for=condition=Ready --timeout=30m
kubectl -n kyvernetria run tunnel --image=docker.io/alpine/socat:1.8.0.3 --port=6443 \
  -- TCP-LISTEN:6443,fork,reuseaddr TCP:demo:6443
kubectl -n kyvernetria wait pod/tunnel --for=condition=Ready
kubectl -n kyvernetria port-forward pod/tunnel 6443:6443
```

Последняя команда должна продолжать работать. В другом терминале возьмите kubeconfig из объекта Secret, укажите в нём перенаправленный порт и посмотрите на ноды:

```bash
kubectl -n kyvernetria get secret demo-admin-kubeconfig \
  -o go-template='{{index .data "admin.svc" | base64decode}}' > kyvernetria.kubeconfig
kubectl --kubeconfig kyvernetria.kubeconfig config set-cluster demo \
  --server https://localhost:6443 --tls-server-name demo.kyvernetria.svc
kubectl --kubeconfig kyvernetria.kubeconfig get nodes
```

```text
NAME            STATUS   ROLES           AGE   VERSION
demo-cp-0       Ready    control-plane   28s   v1.37.4-kyvernetria.0
demo-worker-0   Ready    <none>          15s   v1.37.4-kyvernetria.0
```

**Если не задать `storageClass`, нода теряет диск вместе с данными etcd, когда её виртуальную машину перезапускают снаружи.** Если данные кластера важны, укажите в этой настройке один из классов хранения вашего кластера до того, как создадите кластер Kyvernetria.

### Удалить

```bash
helm uninstall demo --namespace kyvernetria
helm uninstall handbook lab --namespace kyvernetria-docs
kubectl delete namespace kyvernetria kyvernetria-docs
```

Первая команда удаляет машины и всё, что хранилось в этом кластере. KubeVirt остаётся; [как его удалить](https://kubevirt.io/user-guide/cluster_admin/updating_and_deletion/#deleting-kubevirt), написано в его документации.

## На своём компьютере

### Создать мозаику в kind

[kind](https://kind.sigs.k8s.io/) запускает кластер в контейнерах Docker. Четырём нодам на одном компьютере нужно, чтобы у Docker было около 8 ГБ памяти. В Linux сначала увеличьте два ограничения, иначе часть нод не запустится:

```bash
sudo sysctl fs.inotify.max_user_instances=512 fs.inotify.max_user_watches=524288
```

Затем создайте кластер. Образ ноды открыт, и в нём лежат обе сборки:

```bash
curl -fsSLO https://github.com/tym83/kyvernetria/releases/download/v0.3.0/mosaic.yaml
kind create cluster --config mosaic.yaml --image ghcr.io/tym83/kyvernetria/node:v1.38.0-kyvernetria.0
kubectl --context kind-kyvernetria get nodes
```

Этот кластер подходит только для знакомства: его etcd не дожидается записи на диск. Чтобы удалить его, выполните `kind delete cluster --name kyvernetria`.

### Установить kyvctl

`kyvctl` — это `kubectl` с командами Kyvernetria, например `mosaic`. Укажите в `OS` значение `linux` или `darwin`, а в `ARCH` — `amd64` или `arm64`:

```bash
OS=linux ARCH=amd64
cd "$(mktemp -d)"
curl -fsSLO https://github.com/tym83/kyvernetria/releases/download/v0.3.0/kyvctl-v0.3.0-$OS-$ARCH.tar.gz
curl -fsSLO https://github.com/tym83/kyvernetria/releases/download/v0.3.0/SHA256SUMS
sha256sum --check --ignore-missing SHA256SUMS   # on macOS: shasum -a 256 --check --ignore-missing
mkdir -p ~/.local/bin && tar -xzf kyvctl-v0.3.0-$OS-$ARCH.tar.gz -C ~/.local/bin kyvctl
cd - && export PATH="$HOME/.local/bin:$PATH"
kyvctl --context kind-kyvernetria mosaic
```

Проверка должна вывести `OK`. Для Windows в том же [релизе](https://github.com/tym83/kyvernetria/releases/tag/v0.3.0) есть файл `kyvctl-v0.3.0-windows-amd64.tar.gz`. Чтобы удалить `kyvctl`, удалите файл `~/.local/bin/kyvctl`.

## На своих машинах

Kyvernetria устанавливается на Ubuntu 24.04, на виртуальные машины или на физические серверы, у каждой ноды должно быть 2 vCPU и 4 ГБ памяти. Всё, что нужно ноде, лежит в архивах `kyvernetria-v0.3.0-linux-amd64.tar.gz` и `kyvernetria-v0.3.0-linux-arm64.tar.gz` в [релизе](https://github.com/tym83/kyvernetria/releases/tag/v0.3.0). Шаги установки описаны в README, в разделе [On virtual machines](README.md#on-virtual-machines-the-real-thing), а обновление — в документе [Operations](docs/OPERATIONS.md); обе страницы на английском.

## Если что-то не работает

**`cozypkg tap` завершается с ошибкой `exec: "flux": executable file not found in $PATH`.** `cozypkg` скачивает каталоги с помощью программы `flux`. Установите её, как описано в разделе [«Как получить cozypkg и flux»](#как-получить-cozypkg-и-flux).

**`cozypkg add` спрашивает о Keycloak или другом пакете, который вы не заказывали.** Нажмите Ctrl-C и создайте `Package` из манифеста, приведённого выше. Если вы уже ответили на вопросы, посмотрите, что создано, командой `kubectl get packages` и удалите то, чего на платформе раньше не было, например:

```bash
kubectl delete packages.cozystack.io cozystack.keycloak-operator cozystack.keycloak
```

Не используйте для этого `cozypkg del`. Вместе с Keycloak эта команда удаляет все пакеты, у которых он указан в зависимостях, а среди них `cozystack.cozystack-engine` — ядро платформы.

**Каталог подключён, но приложения не появляются.** Посмотрите на загрузку, каталог и пакет в таком порядке:

```bash
kubectl -n cozy-system get ocirepository tap-kyvernetria-catalog
kubectl get packagesource kyvernetria.apps
kubectl get package kyvernetria.apps
```

У первого, у которого в столбце `READY` стоит не `True`, причина написана в столбце `STATUS`. Если пакета нет, значит, выполнена только команда `tap`: создайте `Package`.

**`kubectl apply` отвечает `no matches for kind` или `the backend attempted to redirect this request`.** API-сервер Cozystack перезапускается; это происходит каждый раз, когда приложения добавляют или убирают. Повторите команду через несколько минут.

**Заказ отклонён с ошибкой `Forbidden`.** Вашей роли в тенанте недостаточно. Роли `admin` доступны только приложения из состава Cozystack; попросите роль `super-admin` или используйте kubeconfig тенанта.


**Чарт завершается с ошибкой `no matches for kind "VirtualMachine"`.** В кластере нет KubeVirt. [Установите его](#установить-kubevirt) или воспользуйтесь [kind](#на-своём-компьютере).

**Машины работают, но ноды не появляются.** Установка ещё идёт. Сначала посмотрите на машины, затем прочитайте журнал на одной из них. Для этого нужны [virtctl](https://kubevirt.io/user-guide/user_workloads/virtctl_client_tool/) и ваш открытый ключ, заданный в `sshKeys` при создании кластера:

```bash
kubectl -n kyvernetria get virtualmachineinstances
virtctl -n kyvernetria ssh ubuntu@vmi/demo-cp-0 -c 'journalctl -u kyvernetria-bootstrap'
```

В Cozystack имена начинаются с `kyvernetria-`, например `kyvernetria-demo-cp-0`. Неудавшаяся установка повторяется, пока не завершится успешно.

**Рабочая нода не присоединяется, а в её журнале написано `waiting for a control plane node`.** Машины не могут связаться друг с другом по сети подов. Так бывает в kind с сетью по умолчанию; что с этим делать, написано в разделе [«Установить KubeVirt»](#установить-kubevirt).

**`kubectl port-forward service/demo` завершается с ошибкой `connection refused`.** Эта команда не может подключиться внутрь виртуальной машины. Используйте под `tunnel` из раздела [«Создать кластер на виртуальных машинах»](#создать-кластер-на-виртуальных-машинах).

**Машина остаётся в состоянии `Scheduling`.** Ни на одном хосте нет для неё места или ни на одном нет `/dev/kvm`:

```bash
kubectl -n kyvernetria describe pods -l kubevirt.io=virt-launcher
```

Если в сообщении написано `Insufficient memory`, выберите ноды поменьше или укажите в `controlPlane.memoryRequest` и `workers.memoryRequest` только часть того, что задано в `memory`. Если написано `Insufficient devices.kubevirt.io/kvm`, включите виртуализацию на хостах.

**`kubectl` сообщает об ошибке сертификата.** В kubeconfig указан адрес, которого нет в сертификате: сертификат выписан на имя Service. Задайте `--tls-server-name`, как показано выше.

**Кластер отклоняет поды сетевого плагина, драйвера хранилища или мониторинга.** Плагин Immunity в Kyvernetria защищает от подов с широкими правами. Отметьте пространство имён со своей инфраструктурой командой `kubectl label namespace monitoring kyvernetria.io/self=true`.

**Helm или под не может скачать образ с ghcr.io.** Всё, что здесь используется, открыто и не требует входа. Но если на вашем компьютере сохранился просроченный вход, реестр ответит отказом. Удалите его командами `helm registry logout ghcr.io` и `docker logout ghcr.io`.

**`kubectl port-forward` сообщает, что адрес уже используется.** Порт 8080 на вашем компьютере занят другой программой. Возьмите другой, например `18080:80`, и откройте <http://localhost:18080>.
