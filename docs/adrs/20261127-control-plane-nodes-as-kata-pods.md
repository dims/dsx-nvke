# Control plane nodes as Kata pods

**Status:** proposed
**Date:** 2026-11-27

## Context

The [roadmap](../../ROADMAP.md) lists "Run control planes on virtual machines" as work in progress. Today the control plane follows the provider of its cluster (`CreateClusterControlPlaneConfig` in [`openapi.yaml`](../../controller/api/openapi.yaml)), and with NVIDIA Infra Controller (NICo) each control plane node is a dedicated bare-metal machine.

NVKE keeps its control plane lifecycle in the node agent and in the controller workflows. The agent runs kubeadm, and kubeadm runs the API server and etcd as static pods of the kubelet. By our count, 14 of the 53 RPCs in [`node_agent.proto`](../../agent/pkg/agent/proto/node_agent.proto) act on those static pods, so a form of hosting with no kubelet needs new code for them.

CI already runs control plane nodes as privileged containers, with [nico-sim](../../controller/nico-sim/README.md). A Kata pod runs such a container in a small virtual machine with its own kernel, the guest. A comment in [`spire-values.yaml`](../../cli/internal/bootstrap/controllerdeploy/manifests/spire-values.yaml) records that the control plane nodes of a site run Kata.

No provider in the tree can make such a pod. `infra` only accepts Cluster API manifests from the caller ([Infrastructure providers](../operate/infrastructure-providers.md)), and the [provisioned provider](../../cluster-api-provider-provisioned/README.md) cannot delete a machine that claimed a host. The proposed [composable architecture](20261105-capi-architecture.md) names infrastructure machines that join the workload cluster as control plane nodes as one possible hosting model.

We tested the form in a lab on two amd64 machines. The tests of the provider ran on one of them, with nested virtualization, where the cluster that ran the pods had three worker nodes, each a container. The lab scripts and the measurements are not part of this repository. With Kata Containers 4.4.0, Cloud Hypervisor and a prototype of the provider, one request to the NVKE API made a cluster with three control plane nodes in each of five creates. Delete, node replace, rollout, etcd encryption, key rotation, certificate renewal and an upgrade from Kubernetes 1.35.5 to 1.36.4 completed with the workflows that exist, after the agent fix that Consequences describes.

After the lab, the same flows ran from the branches of this work on two single machines, each with a kind cluster as the host cluster: an amd64 machine with Cloud Hypervisor, and an arm64 machine with QEMU, which is the hypervisor that the Rust runtime of Kata Containers 4.4.0 has for arm64. The arm64 machine has no nested virtualization. On both, one request made the cluster, and node replace, rollout, etcd encryption, an upgrade from Kubernetes 1.36.4 to 1.37.0, a rollout with a full host node and delete completed. On the arm64 machine they also completed in one pass from one state of the code.

## Decision

We will let NVKE run each control plane node of a workload cluster as one Kata pod on a host cluster, which is the Kubernetes cluster that runs the pods. The pod runs a node image with systemd, containerd, the kubelet and `nvke-agent`. NVKE uses the same node agent and the same controller workflows as on bare metal.

We will add a Cluster API infrastructure provider as a new module beside `cluster-api-provider-provisioned`. For each Machine, the provider makes the pod, its volumes and its bootstrap data, and it removes them when NVKE deletes the Machine. It makes a lost pod again with the same name, volumes and address. Until the provider has its own object in the REST API, a caller reaches it through `infra`.

The lab settled the following parts:

- **Node address.** Each pod has a fixed address on a second interface, on a network that reaches the other nodes with no NAT. The provider takes the address from a range in its cluster object and keeps it for the life of the Machine.
- **Endpoint.** The API servers of a cluster share one endpoint address, which forwards only to pods whose API server is ready. The caller gives the address to NVKE in a new optional field of the cluster create request, and NVKE configures no kube-vip for that cluster.
- **Storage.** Each pod has two raw block volumes, one for `/var` and one for the etcd data. A new Machine gets empty volumes.
- **Placement.** The provider publishes one failure domain for each host node, and it places each pod in the failure domain that NVKE chose.

The lab also tested the following two parts, with prototypes of the changes in the agent and in the controller:

- **Health gate.** The node agent gets a second way to withdraw a node before an operation, for an endpoint that the node does not run. The agent closes a gate that the health check of the load balancer reads, waits a settle time, closes the open connections of remote clients, and checks that no new connection arrives. With no gate configured, the agent behaves as today. For a pod, the health check is the readiness probe, so the probe runs a program in the guest that reads the gate.
- **Capacity signal.** An infrastructure machine reports the condition `Ready` as `False` with the reason `FailureDomainUnavailable` when its provider cannot place it in the failure domain of its Machine. The client for template-backed providers reads that reason, so the rule that moves a pending control plane node to another failure domain applies.

## Consequences

A workload cluster needs no dedicated bare-metal machines for its control plane, and NVKE keeps one control plane lifecycle. A replace or a rollout needs no spare host, because the provider makes a pod on demand. With fixed addresses, etcd runs with the kubeadm defaults, and pod traffic between the control plane nodes worked in 6 of 6 directions in the lab.

The decision makes the following parts harder:

- **Host cluster.** The host cluster must supply a secondary network that gives a pod an interface with the address and the hardware address from the pod specification, a storage driver that gives a new raw block volume to each claim, and a load balancer for the endpoint. The lab used lab parts for all three. The workers of the cluster must also reach that secondary network, and the pods must reach the workers, with no address translation, because each control plane pod is a node of the pod network. With that path each API server reached the workers directly in the lab. A prototype with Konnectivity carried logs, exec and port forward to workers that the pods could not reach, and the pod network between the two stayed broken.
- **Guest kernel.** The stock Kata guest kernel has no Open vSwitch and no Geneve, so the kernel datapath of the pod network needs a guest kernel build for each Kata release. The guest kernel of the lab also had no socket diagnostics, so `ss -K`, which the agent uses to close the connections of remote clients, closed nothing and reported no error until the kernel got those options. Upstream Kata does not test a kubelet in the guest, and the lab needed two changes to the Kata agent.
- **Node image.** The pods need a node image of their own: the container node image of the repository ([`capd-kindest-node`](../../controller/hack/capd-kindest-node)) plus the files that start a node in a pod. `os-image/` builds a QCOW2 only, so we will build the image in the provider module. No workflow builds or publishes it, and each Kubernetes version needs one image.
- **Agent.** The agent can no longer assume that the node address is on the interface of the default route. Today it gives kubeadm a config for the `upload-certs` phase only on the node that ran `kubeadm init`, so with the node address on a second interface no new control plane node can join after that node is gone.
- **Identity.** A pod has no TPM, so its node gets its SPIRE identity from a join token. The attestation method is one setting of the NVKE controller, and the cluster API has no field for it, so a request cannot choose a join token for the pods and a TPM identity for bare-metal workers. The lab used join tokens for all nodes.
- **Reboot.** NVKE first tries a reboot from inside the node. In a pod that gives no new boot ID, and NVKE waits up to 30 minutes before it asks the provider. A reboot passed in the lab with `NODE_REBOOT_SOFT_REBOOT_ENABLED=false`, which is also one setting for all nodes of a deployment.
- **Operations on a node.** A pod has no kube-vip, so the kube-vip guard does nothing, and an operation that stops etcd or the API server on a node does not move client connections away first. In the lab, 6 of 593 calls to the endpoint failed during a forced certificate renewal, and a worker node was not ready two times. With the health gate, 510 of 510 calls passed and the worker stayed ready. The gate adds about 40 s to the guard of each node, and the readiness probe becomes a program that runs in the guest every 2 s. The last step of a Kubernetes upgrade, `kubeadm upgrade apply` on one node, restarts etcd of that node. In two test runs with no gate around that step, 2 of 742 and 1 of 481 calls to the endpoint failed. With the gate around it, 768 of 768 and 732 of 732 calls passed.
- **Rollout.** A rollout puts its surge node in the failure domain of the node that it replaces. When that host node has no room and the provider gives no signal, the surge node waits with no end, and an upgrade in the lab waited 1006 s until an operator made room. With the capacity signal, the rule that exists moved the node to another failure domain after its 15 minutes, and the rollout ended by itself with two control plane nodes on one host node. Nothing moves a node back. The controller avoids a failure domain for 3 hours after it gave up on a node there, and nothing clears that mark when the host node has room again. In a test run, after it gave up on nodes in two failure domains, a later rollout waited with no message.

The decision gives up the following:

- The control plane fails with its host cluster. Nothing moves a pod after the loss of a host node.
- Each control plane node carries a node userspace, a kubelet and a second container runtime, which a hosted control plane with no kubelet does not need.
- The tests exist only in the lab above and in the test runs on two single machines after it. No test ran in CI or on a site. On arm64 the pods ran on QEMU, because Kata Containers 4.4.0 has Cloud Hypervisor with its Rust runtime for amd64 only.
- Workers on bare metal in the same cluster are shown only with the NICo simulator. In the lab, one request on the `infra` path made a cluster with the control plane in pods and two workers that [nico-sim](../../controller/nico-sim/README.md) made as containers, through the NICo provider for Cluster API and with no change to NVKE. Pod traffic between the two kinds of node, the calls of each API server to the workers, a worker reboot and a delete passed. A pool on the `infra` path has none of the functions of the `nico` request object, and no test ran with real hardware.

## Options considered

- **A node as a Kata pod, through a new infrastructure provider (chosen):** keeps the node agent and the workflows, and adds no virtual machine operator to the host cluster.
- **Full virtual machines on the host cluster:** keeps the lifecycle too, but adds a virtual machine operator with its own API and controllers to the host cluster.
- **A hosted control plane with no kubelet:** has the smallest guest, but needs new agent code for the RPCs that act on static pods and gives NVKE a second lifecycle.
- **The provisioned provider with pods that exist before the request:** made a cluster in the lab with no change to NVKE, but NVKE cannot delete that cluster, replace a node or roll out.
- **A LoadBalancer address for each pod as the node address:** needs no secondary network and no kernel build, but pod traffic between the control plane nodes failed in 6 of 6 directions and etcd needed two special settings.
- **A readiness gate that the provider sets when the controller asks:** needs a new contract between the controller and each provider, and does not cover the withdrawals that the agent starts by itself.
