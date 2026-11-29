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
