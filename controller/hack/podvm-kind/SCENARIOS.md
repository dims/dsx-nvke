# Scenarios on the kind host cluster for the pod VM provider

[The README of this folder](README.md) brings up a host cluster and the NVKE
stack on one Linux machine. This page has ten scenarios for one cluster there,
`podvm-example`. Each scenario says what it shows. It has its commands, a pass
rule with the name "See", and a line "If not" for a fault.

The commands of this page are those of runs that passed on amd64 and on arm64.

## Before the first scenario

Run sections 1 to 6 of the README. Then run the commands of section 7 up to
`nvkectl config set-site`. Stop before `nvkectl create cluster`, because
scenario 1 makes the cluster.

Set these names in each shell that you use for the scenarios. Run the first
line in the repository root:

```bash
export NVKE="${PWD}"                                                # the repository root
export TRY=~/podvm-try                                              # a folder for the files of the scenarios
mkdir -p $TRY
export PATH=$NVKE/cli/bin:$PATH
kh() { kubectl --context kind-podvm "$@"; }                         # the host cluster
kc() { kubectl --kubeconfig $TRY/podvm-example.kubeconfig "$@"; }   # the new cluster
```

In the shell that has `API_PORT` of section 7, check `nvkectl` and get a token
for a direct call of the API:

```bash
nvkectl get clusters
export API=http://localhost:${API_PORT}
TOKEN=$(kh -n nke-clients create token nke-client --audience https://nke.tilt.local)
curl -s -o /dev/null -w '%{http_code}\n' -H "Authorization: Bearer $TOKEN" "$API/api/clusters"
```

- **See.** An empty list from `nvkectl`, with no authentication error, and
  `200` from `curl`.
- **If not.** Look at the port forward of section 7. It must still run, and
  `API_PORT` must be its local port.

`nvkectl` gets its own token. `curl` needs `$TOKEN`. A token lasts one hour, so
make a new one when a call answers `401`.

The scenarios use three helpers:

```bash
nodes() { curl -s -H "Authorization: Bearer $TOKEN" "$API/api/nodes?clusterName=podvm-example" \
  | jq -r '.nodes[] | [.id, .name, .ip, .controlPlane, .conditions.kubernetesReady.status] | @tsv'; }
template() { cat <<EOF
controlPlaneConfig:
  infra:
    machineTemplate:
      apiVersion: infrastructure.cluster.x-k8s.io/v1alpha1
      kind: PodVMMachineTemplate
      spec:
        template:
          spec:
            image: docker.io/library/$1
            imagePullPolicy: Never
            resources: {cpu: "2", memory: 6Gi}
            volumes:
              var: {storageClassName: podvm-block, size: 20Gi}
              etcd: {storageClassName: podvm-block, size: 8Gi}
EOF
}
load() { for n in $(kind get nodes --name podvm); do
  docker save --platform "linux/$(go env GOARCH)" "$1" | docker exec -i "$n" ctr -n k8s.io images import --digests -; done; }
```

`nodes` lists each node of the cluster with its ID. `template` prints a patch
with the machine template for one node image. The values of the patch are those
of `cli/examples/podvm-cluster.yaml`, so only the image changes. `load` puts an
image into the kind nodes.

## The order of the scenarios

Run the scenarios on one cluster, in the order of this page. Scenario 1 makes
the cluster, and scenario 10 deletes it.

Scenario 9, a full failure domain, is the last one before the delete. After it
NVKE keeps a mark on the kind worker that was full for 3 hours, and a later
rollout of the control plane can have more waits. Scenarios 4 to 7 each
replace control plane nodes, so they come before it.

## Scenario 1, one request makes the cluster

One request to NVKE makes the control plane Service, three control plane nodes
as pods and one worker of the simulator.

```bash
cd $NVKE
nvkectl create cluster -f cli/examples/podvm-cluster.yaml
kh -n podvm-clusters get service,pods -o wide
nvkectl get clusters podvm-example
nvkectl get kubeconfig podvm-example --output-file $TRY/podvm-example.kubeconfig
kc get nodes -o wide
```

Wait for the status `Provisioned` before the last two commands. The status
comes when the first control plane node is up. The other nodes join after
that, so run the last command again until it shows four nodes.

- **See.** The Service `podvm-example-control-plane` has the external address
  `172.28.255.220`. Three pods run, each on another kind worker. The cluster
  has the status `Provisioned`. `kc get nodes` shows three control plane nodes
  and one worker, each Ready. No other step by hand is necessary.
- **If not.**
  `kh get podvmmachines --all-namespaces -o custom-columns='NAME:.metadata.name,POD:.status.podName,REASON:.status.conditions[?(@.type=="Ready")].reason'`
  shows the reason of the provider for each machine. For a pod that stays
  Pending, run `kh -n podvm-clusters describe pod <name>`. For a node that
  does not join, read `kh -n nvke-controller logs deployment/nvke-controller`.

## Scenario 2, pod traffic between the nodes

A pod on each node reaches a pod on each other node, and a Service by its
name. NVKE does not check the pod network of a new cluster, so this scenario
does.

```bash
kc apply -f - <<'EOF'
apiVersion: apps/v1
kind: DaemonSet
metadata: {name: web}
spec:
  selector: {matchLabels: {app: web}}
  template:
    metadata: {labels: {app: web}}
    spec:
      tolerations: [{operator: Exists}]
      containers:
        - name: web
          image: registry.k8s.io/e2e-test-images/agnhost:2.47
          args: [netexec, --http-port=8080]
---
apiVersion: v1
kind: Service
metadata: {name: web}
spec: {selector: {app: web}, ports: [{port: 8080}]}
EOF
kc rollout status daemonset/web
for p in $(kc get pods -l app=web -o name); do
  for ip in $(kc get pods -l app=web -o jsonpath='{.items[*].status.podIP}'); do
    kc exec $p -- /agnhost connect $ip:8080 --timeout=3s && echo "$p to $ip ok"
  done
  kc exec $p -- /agnhost connect web:8080 --timeout=3s && echo "$p to the Service ok"
done
```

- **See.** With four nodes, 16 lines for the pods and 4 lines for the Service,
  each with `ok`. The Service lines also prove the name service.
- **If not.** Lines that fail only between a control plane node and the worker
  mean that the tunnels of the pod network do not work between the two.

## Scenario 3, a lost pod comes back

The provider makes a control plane pod again when the pod is gone. The node
keeps its name and its address.

```bash
kh -n podvm-clusters get pods -o wide
POD=$(kh -n podvm-clusters get pods -o name | head -n 1)
kh -n podvm-clusters delete $POD
kh -n podvm-clusters get pods -o wide --watch
```

The last command runs until Ctrl-C.

- **See.** A new pod comes with the same name, on the same kind worker. Its
  node is Ready again in `kc get nodes -o wide`, with the same name and the
  same address. No request to NVKE is necessary.
- **If not.**
  `kh get podvmmachines --all-namespaces -o custom-columns='NAME:.metadata.name,POD:.status.podName,REASON:.status.conditions[?(@.type=="Ready")].reason'`
  shows the reason of the provider for each machine, and
  `kh -n podvm-clusters describe pod <name>` names the fault of a pod that
  stays Pending.
  [A lost pod and a reboot](../../../cluster-api-provider-podvm/README.md#a-lost-pod-and-a-reboot)
  says what the provider does.

## Scenario 4, replace a control plane node

NVKE replaces one control plane node after a delete of that node through the
API. `nvkectl` has no node command, so the delete is a direct call. The oldest
control plane node is the first line of
`kc get nodes --sort-by=.metadata.creationTimestamp`, and `nodes` has its ID.

```bash
nvkectl patch cluster podvm-example --patch 'controlPlaneConfig: {desiredCount: 4}'
nodes                                        # wait for four control plane nodes with True
curl -X DELETE -H "Authorization: Bearer $TOKEN" "$API/api/nodes/<ID of the oldest control plane node>"
nodes                                        # wait: the old node is gone, a new one has True
nvkectl patch cluster podvm-example --patch 'controlPlaneConfig: {desiredCount: 3}'
```

The scenario goes to four nodes first, because NVKE refuses the delete of a
control plane node while only three are joined. The `DELETE` call prints
nothing, and NVKE answers 202.

- **See.** After the `DELETE` a new control plane node joins, and NVKE does it
  alone. At the end `kc get nodes` shows three control plane nodes that are
  Ready. Some minutes later `kh get pv` shows no volume with the status
  `Released`.
- **If not.** For a node that does not join, read
  `kh -n nvke-controller logs deployment/nvke-controller`.
  [Replace one node](../../../cluster-api-provider-podvm/README.md#replace-one-node)
  has the rules of this request.

## Scenario 5, roll the control plane to a new image

NVKE replaces each control plane node when the machine template names another
node image, and the API of the cluster answers during the whole rollout. The
new image here is the same image with a second tag.

```bash
docker tag podvm-node:local podvm-node:local-b && load podvm-node:local-b
template podvm-node:local-b | nvkectl patch cluster podvm-example --patch-file -
```

In a second shell, call the API of the cluster each second until the rollout
ends:

```bash
while sleep 1; do kc get --raw /readyz --request-timeout=3s >/dev/null && echo ok || echo FAIL; done
```

- **See.** NVKE replaces the three control plane nodes one after the other.
  `kh -n podvm-clusters get pods -o jsonpath='{.items[*].spec.containers[0].image}'`
  shows the new tag three times. The loop prints no `FAIL`. The status of the
  cluster is `Provisioned` for about the first one to two and a half minutes
  after the patch, and `Recycling` from then to the end of the rollout.
- **If not.**
  `kh get podvmmachines --all-namespaces -o custom-columns='NAME:.metadata.name,POD:.status.podName,REASON:.status.conditions[?(@.type=="Ready")].reason'`
  shows the reason of the provider for each machine.
  [Roll to a new image](../../../cluster-api-provider-podvm/README.md#roll-to-a-new-image)
  has the rules of this request.

## Scenario 6, turn etcd encryption on

NVKE turns etcd encryption on for a cluster whose control plane nodes are
pods, and a control plane node still joins after that.

```bash
nvkectl patch cluster podvm-example --patch 'enableEtcdEncryption: true'
nvkectl get clusters podvm-example
nvkectl get clusters podvm-example -o yaml | grep etcdEncrypted
```

When the status is `Provisioned` again, roll the control plane with the patch
of scenario 5 and the tag `podvm-node:local`:

```bash
template podvm-node:local | nvkectl patch cluster podvm-example --patch-file -
```

To see that a new Secret is stored encrypted, read it from etcd after the
rollout has ended:

```bash
kc create secret generic enc-check --from-literal=k=v
N=$(kc get nodes -l node-role.kubernetes.io/control-plane -o name | head -n 1 | sed 's#node/##')
kc -n kube-system exec etcd-$N -- etcdctl --endpoints=https://127.0.0.1:2379 \
  --cacert=/etc/kubernetes/pki/etcd/ca.crt --cert=/etc/kubernetes/pki/etcd/server.crt --key=/etc/kubernetes/pki/etcd/server.key \
  get /registry/secrets/default/enc-check --print-value-only | head -c 21; echo
```

- **See.** The status goes to `Updating` and back to `Provisioned`. Then
  `etcdEncrypted` is `true`, and each node is Ready. The rollout after it ends
  with three new control plane nodes. The last block prints
  `k8s:enc:secretbox:v1:`, and
  `kc get secret enc-check -o jsonpath='{.data.k}' | base64 -d` still prints
  `v`.
- **If not.** If the status stays `Updating` for more than 10 minutes, search
  the log of the controller.
  `kh -n nvke-controller logs deployment/nvke-controller --since=5m | grep 'Activity error'`
  shows the reason. A line `node agent version "<commit>" on control-plane node
  <name> is older than required version 0.1.26` means that the tree had no
  version tag at the build of the base image. The status then goes to
  `UpdateFailed` after 30 minutes, and `etcdEncrypted` stays `false`.
  [The base image](../../../cluster-api-provider-podvm/node-image/README.md#the-base-image)
  says how to check the version in the image.

## Scenario 7, upgrade the Kubernetes version

NVKE upgrades the control plane to a new Kubernetes version. A node runs only
the version that its image carries, so the scenario builds a second pair of
images first.

[A second Kubernetes version](../../../cluster-api-provider-podvm/node-image/README.md#a-second-kubernetes-version)
of the node image README has the command for the base image
`cwe-capd-kindest-node:v1.37.0`. Run that command, up to its line `cd ..`.
If the loop of scenario 5 does not run any more, start it again in a second
shell. Then:

```bash
cd $NVKE
BASE_IMAGE=cwe-capd-kindest-node:v1.37.0 IMAGE=podvm-node:v1.37.0 cluster-api-provider-podvm/node-image/build-image.sh
load podvm-node:v1.37.0
{ echo 'controlPlaneKubernetesVersion: "1.37.0"'; template podvm-node:v1.37.0; } | nvkectl patch cluster podvm-example --patch-file -
```

- **See.** NVKE replaces each control plane node. `kc get nodes` shows
  `v1.37.0` on the three control plane nodes, and the cluster is
  `Provisioned`. The worker keeps its version. The loop of scenario 5 prints
  no `FAIL` during the upgrade. In three of four runs on amd64 it printed
  `FAIL` one or two times in 741 to 807 calls, each time when etcd was slow on
  the one disk of the machine. No run on arm64 had one.
  [Known obstacles](README.md#known-obstacles) of the README has that case.
- **If not.**
  `kh -n nvke-controller logs deployment/nvke-controller --since=5m | grep 'Activity error'`
  shows the reason of a step that fails.
  [Change the Kubernetes version](../../../cluster-api-provider-podvm/README.md#change-the-kubernetes-version)
  has the rules of this request.

The load of a second node image takes 14 to 16 G of disk in the four kind
nodes.

## Scenario 8, workers from the simulator

NVKE adds a pool of workers to the cluster, makes a new worker after the
delete of one, and reboots a worker. Each worker is a container of the
simulator.

```bash
ID=$(nvkectl get clusters podvm-example -o json | jq -r '.[0].id')
sed "s/^clusterID: .*/clusterID: $ID/" $NVKE/cli/examples/podvm-nico-mock-nodepool.yaml | nvkectl create nodepool -f -
nvkectl patch nodepool extra-workers --cluster podvm-example --patch 'desiredNodeCount: 2'
nodes                                        # wait for three workers with True
curl -X DELETE -H "Authorization: Bearer $TOKEN" "$API/api/nodes/<ID of one worker>"
kc get node <name of another worker> -o jsonpath='{.status.nodeInfo.bootID}{"\n"}'
kc label node <name of that worker> nvke.nvidia.com/reboot=try-1
```

- **See, add.** The new workers join and are Ready. `docker ps` shows one
  container for each worker.
- **See, remove.** The `DELETE` call prints nothing, and NVKE answers 202. The
  worker leaves the cluster, and its container is gone. NVKE makes a new
  worker, because the pool still asks for its count.
- **See, reboot.** The Node is not Ready for a short time. Then it is Ready
  with another boot ID.
- **If not.** The log of the simulator is
  `~/.local/state/podvm-kind/nico-sim/nico-sim.log`.

A worker of the simulator runs the Kubernetes version of its image, v1.36.4,
also after scenario 7, where `nvkectl get nodepools --cluster podvm-example`
shows 1.37.0 for the new pool. A lower count of a pool removes no node. Only a
node delete does. The label is the reboot request of NVKE.
