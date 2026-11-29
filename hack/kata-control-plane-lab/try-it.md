# Try it: control plane nodes of an NVKE cluster as Kata pods

State of 2026-11-29. The guide uses two public branches:

- `integration/control-plane-kata-pods` of `https://github.com/dims/dsx-nvke`, at [`e2a52db8e`](https://github.com/dims/dsx-nvke/commit/e2a52db8ed03db66a4c31f88310758688544cbb0)
- `integration/control-plane-kata-pods` of `https://github.com/dims/kata-containers`, at [`264bac84b`](https://github.com/dims/kata-containers/commit/264bac84bd50406e1f4d7e9c4e01ae65eb4edf43)

**The whole guide passed in one pass on amd64 and on arm64, on 2026-11-29, from the tested pair: the NVKE commit [`4271f80f1`](https://github.com/dims/dsx-nvke/commit/4271f80f138243904d501fb6762d80c7fc94d063) and the Kata commit of the first lines.** The NVKE commit of the first lines differs from [`4271f80f1`](https://github.com/dims/dsx-nvke/commit/4271f80f138243904d501fb6762d80c7fc94d063) in six markdown files and in no other file, and no run used it yet. [`4271f80f1`](https://github.com/dims/dsx-nvke/commit/4271f80f138243904d501fb6762d80c7fc94d063) stays on the fork as the branch `lab/integration-pr-2280`. Each run started from fresh clones and a clean machine: steps 1 to 13, the ten scenarios in the order of this guide and the clean up, each at its first try, with no change of a file of the product and no step by hand. On amd64 it took 2 hours, 7 minutes and 3 seconds from the first clone to the end of the clean up. On arm64 it took 2 hours, 32 minutes and 5 seconds. In scenario 9 the wait came two times on amd64 and three times on arm64, and each wait ended with a move of the node, as the pass rule of the scenario says. On arm64 no call of the loop on the API failed in the scenarios, in 4,495 calls. On amd64 2 of 5,100 calls failed, both in the upgrade. So each step and each scenario passed in one pass on both machines, but for one line of the pass rule of scenario 7 on amd64: the loop printed `FAIL` two times in the 760 calls of the upgrade. That line was not in this guide when the two runs ran. It is in the scenarios page of the tree, and in this guide now. Scenario 7 and "Known obstacles" say what is known of the cause. Two things differ between those two runs and this guide. The clone line of step 2 had the name of the work branch then. And the commit of the first lines has six markdown files in a newer form than the tested commit.

**On arm64 the guest boots with ACPI.** The node image waits for a right clock there before systemd starts, and the Kata agent needs its two changes and no third one for arm64. The pass on arm64 of the first paragraph had this form. "On arm64" has the facts and one limit.

**Earlier runs.** An earlier pair of commits passed the whole guide in one pass on both machines too, on 2026-11-28 and 2026-11-29: NVKE [`b2b27e33`](https://github.com/dims/dsx-nvke/commit/b2b27e332fc5eddf84ddb8f484b098c9f9a00dc2) and Kata [`f59366956`](https://github.com/dims/kata-containers/commit/f59366956ad9aab754b169c4b81337813bf50087). Both stay on the forks, as the branch `lab/integration-proven-b2b27e33` of the NVKE fork and the branch `lab/integration-arm64-device-tree` of the Kata fork. That pair had a guest that boots with a device tree on arm64, and another rule for a full failure domain: NVKE deleted a node that waited and made a new one. Between the two pairs, two runs from the NVKE commit [`aac1eebd5`](https://github.com/dims/dsx-nvke/commit/aac1eebd5037e99db4129305768254622526584c) did not pass. Scenarios 1 to 8 passed on both machines, and scenario 9 did not: with the rule of that commit a rollout could come to a third wait with no way on. That commit stays on the fork as the branch `lab/integration-guide-aac1eebd5`. With the commit of the first lines NVKE moves the node that waits to another kind worker, and that stop is gone. Against the earlier pair the NVKE branch also has this: the request field `controlPlaneEndpoint` is an object, the READMEs say more, the scenarios have a page of their own in the tree, and on arm64 the guest boots with ACPI.

**Before that, each step and each scenario of this path passed on 2026-11-28, on an amd64 machine and on an arm64 machine, but not in one pass.** On amd64 four steps needed a fix of the branch first (7, 11, 12 and the port of 13). A second pass at the end ran steps 7 to 13 in one go from the public tip, and each passed. Each of the ten scenarios passed. Scenario 6 passed at its second try, on a cluster that was made again: "Known obstacles" has why. The tips moved during those runs, as the fixes came in. A third run then passed the whole path in one pass on the arm64 machine, with QEMU as the hypervisor there: each step, each scenario and the clean up at the first try, in 2 hours and 12 minutes. After that arm64 moved to Cloud Hypervisor, which amd64 has from the start, and both branches moved to the pair [`b2b27e33`](https://github.com/dims/dsx-nvke/commit/b2b27e332fc5eddf84ddb8f484b098c9f9a00dc2) and [`f59366956`](https://github.com/dims/kata-containers/commit/f59366956ad9aab754b169c4b81337813bf50087), which then passed the whole guide in one pass on both machines. A mark on each step and each scenario says how it ran. Expect to find faults, and tell us where.

## What the feature is

- NVIDIA Kubernetes Engine (NVKE) makes Kubernetes clusters. A control plane node of such a cluster is normally a machine.
- With this feature each control plane node is a pod of the cluster that runs NVKE, which this guide calls the host cluster. The pod is a small virtual machine that Kata Containers starts.
- A new Cluster API provider, `cluster-api-provider-podvm`, makes one pod, two block volumes and one fixed address for each node. It also makes one Service with a fixed address in front of the API servers.
- NVKE drives the node in the pod as it drives a machine. Its node agent runs `kubeadm` there.
- Workers stay machines. In this guide they are containers of the NICo simulator of the repository.

## What you need

- One Linux machine on amd64 or arm64 with `/dev/kvm`. In a virtual machine, nested virtualization must be on. Each step and each scenario passed on amd64 and on arm64. The tested path is Cloud Hypervisor on both. "On arm64" has what differs there and what ran.
- 16 CPUs, 48 GB of memory and 130 GB of free disk. The first run, on a machine with 64 CPUs, measured both. Memory: 18 GB for Part 1 with a cluster of three control plane nodes and one worker, and 25 GB at the highest point, a rollout with three workers. Disk: 87 to 92 GB for Part 1 and the first cluster, and 118 to 121 GB at the fullest, in scenario 9, with the second image pair of scenario 7 and the workers of scenario 8. Each of the two ranges is from two earlier one-pass runs, one on amd64 and one on arm64. The pass on arm64 from the tested pair measured 121.5 GB at the fullest. The first run measured about 110 GB at the fullest. The one-pass run on amd64 measured 86.9 GB for Part 1 and the first cluster and 117.6 GB at the fullest, and 25.4 GB of memory above the machine with nothing of the run. The one-pass run on arm64 measured 92.3 GB and 121.3 GB of disk above its start, and 22 GB of memory above the machine with nothing of the run. Each is under the 130 GB of free disk and the 48 GB of memory of this line. A smaller machine never ran.
- `sudo` rights, for `modprobe`, `sysctl` and `losetup`.
- Docker 28 or newer with `buildx`. A container must reach the internet. The user of the run must be able to call `docker` with no `sudo`.
- `git`, `make`, a C compiler, `python3`, `curl`, `jq`, `tar` with `zstd`, Go 1.27, `kind`, `kubectl`, `helm`, `clusterctl`, and for the kernel build `yq`, `flex`, `bison`, `patch` and the headers of `libelf`.
- The NVKE tree pins the versions that it is tested with: `kind`, `kubectl`, `helm` and Cluster API (for `clusterctl`) in `make/tool-versions.mk`, and Go in `go.work`. The first run used these versions.
- No account and no secret. Each input is public.

## On arm64

State of 2026-11-29. On arm64 the tested path is Cloud Hypervisor, as on amd64, with a guest that boots with ACPI. The whole guide passed there in one pass on 2026-11-29, on one arm64 machine with `/dev/kvm`, from the tested pair of the first paragraph. The lines below say what differs on arm64, and which run a number is from.

- The commands are the same on both architectures, but for one more build on arm64 in step 4. The README and the scripts take the architecture from the machine.
- The hypervisor is the same: Cloud Hypervisor with the Rust runtime of Kata. Kata Containers 4.4.0 has both for arm64, in its kata-deploy image. What it lacks there is one configuration file, and its chart lists the runtime for amd64 only. So on arm64 step 4 builds a kata-deploy image with that file, `podvm-kata-deploy:4.4.0`, and `up.sh` loads it into the kind nodes. The build compiles nothing. In the pass it took 38 s, with the pull of the image of Kata. It can go when a Kata release has the file for arm64.
- The guest boots with ACPI on arm64. Kata gives a block volume to a guest as a disk that comes after the boot. A Cloud Hypervisor guest on arm64 that boots with a device tree gets no event for such a disk, and it does not give the disk back when its container ends. With ACPI the Kata agent finds the disk, and a container with a block volume starts again in the same pod. Two kernel parameters turn ACPI on, `acpi=on acpi=nospcr`. They are in the arm64 values file of the kind host cluster, `controller/hack/podvm-kind/kata-deploy-values-arm64.yaml`, so this guide has no new step for them. The NVKE commit of the first lines has them.
- The node image waits for a right clock on arm64. A guest with ACPI on arm64 has no clock device. Its clock is wrong for the first seconds after the boot, until the time service of the guest sets it. So a small program of the node image, `wait-for-clock`, waits for a right clock before systemd starts. In the test it waited 6.3 s, 6.8 s and 28.6 s in the three first control plane nodes, and 31.1 s in a pod that came back. After 60 s with no right clock the program stops, and the node does not start. The program does not wait where the kernel has a start value for its clock: on each amd64 machine, with or without a clock device, and on an arm64 machine with a clock device. Its first form waited on amd64 too. The clock of an amd64 guest is right from its boot and never counts as synchronized, so a fresh run on amd64 stopped in scenario 1 with that form. The NVKE commit of the first lines has the corrected program. In the run on amd64 of 2026-11-29 that went on after the fix, each of the 14 control plane pods that were read had the line of the program with no wait. On arm64 an earlier run of 2026-11-29 read 30 starts of a control plane node: 22 with a wait near 28.6 s, 7 with a wait near 7 s, and the start again in the same pod with no wait.
- The Kata agent needs two changes, and no third one for arm64. The two are those of step 4. With a device tree guest the agent needed a third change, because it looked for a new disk in the place that QEMU has. The Kata commit [`f59366956`](https://github.com/dims/kata-containers/commit/f59366956ad9aab754b169c4b81337813bf50087) has that change, and the two earlier one-pass runs used it. Without it a control plane pod does not start in a device tree guest on arm64, because it has two block volumes. The Kata commit of the first lines does not have it, and it does not need it, because the NVKE commit of the first lines boots the guest with ACPI. The earlier pair, [`b2b27e33`](https://github.com/dims/dsx-nvke/commit/b2b27e332fc5eddf84ddb8f484b098c9f9a00dc2) with [`f59366956`](https://github.com/dims/kata-containers/commit/f59366956ad9aab754b169c4b81337813bf50087), is the device tree form.
- What ran with ACPI in a first test, on 2026-11-29, on the same arm64 machine. Steps 7 to 13 passed in 10 minutes. One request made a cluster with three control plane nodes and one worker, as scenario 1 has it, and the four nodes were Ready after 258 s. The container of a control plane node started again in the same pod five times, on three nodes, with both block volumes each time. A lost pod came back, as scenario 3 has it, and the delete of scenario 10 passed. The guest image of that test had a Kata agent with the two changes only. The NVKE tree of that test was the earlier commit [`b2b27e33`](https://github.com/dims/dsx-nvke/commit/b2b27e332fc5eddf84ddb8f484b098c9f9a00dc2) with three patches on top. The NVKE commit of the first lines has the three changes of that test, with the corrected clock program, and both passes of the first paragraph ran with them.
- The pass on arm64 from the tested pair, on 2026-11-29. Steps 1 to 13 passed in 38 minutes and 49 seconds, and the ten scenarios and the clean up passed, each at its first try, in 2 hours, 32 minutes and 5 seconds in all. No call of the loop on the API failed in the scenarios, in 4,495 calls. In scenario 1 the Service had its address after 8 s, the status was `Provisioned` after 161 s, and each of the four nodes was Ready after 238 s. In scenario 3 the node was Ready again after 75 s. In scenario 4 the fourth node took 78 s and the new node after the delete 192 s. The rollout of scenario 5 took 513 s. In scenario 9 the wait came three times, each wait ended with a move 606 s after its report, and the rollout ended 2,334 s after the patch. After scenario 9 one control plane node started again in its pod: the same pod, Ready again after 122 s. The pass used up to 21.8 GB of memory above the machine with nothing of the run, and 121.5 GB of disk above its start.
- An earlier run with ACPI, on 2026-11-29, from the NVKE commit [`aac1eebd5`](https://github.com/dims/dsx-nvke/commit/aac1eebd5037e99db4129305768254622526584c): steps 1 to 13 and scenarios 1 to 8 passed, with no failed API call in 6,211 calls, and scenario 9 did not pass with the rule of that commit.
- One limit with ACPI. A start of a container right after its end can fail one time with `The file is already locked`, and the kubelet starts the container again. In the test four of the five starts passed at the first try. One failed that way, 68 ms after the end of the old container, and passed at the second try 13 s later. "Known obstacles" has it.
- The form before ACPI, with a guest that boots with a device tree and a third change of the Kata agent, passed the whole guide too. It stays on the two forks, as the two branches that "Earlier runs" names.
- The guest kernel, the name of the runtime class and each other step are the same as on amd64. A kind node needs no larger `/dev/shm` any more: Cloud Hypervisor does not keep the memory of a guest there.
- One pass on arm64 on Cloud Hypervisor, on 2026-11-28, with the device tree guest, from fresh clones of the earlier pair, [`b2b27e33`](https://github.com/dims/dsx-nvke/commit/b2b27e332fc5eddf84ddb8f484b098c9f9a00dc2) and [`f59366956`](https://github.com/dims/kata-containers/commit/f59366956ad9aab754b169c4b81337813bf50087): steps 1 to 13, the ten scenarios in the order of this guide and the clean up, each at its first try, with no change of a file of the product and no step by hand. It took 2 hours and 10 minutes from the first clone to the end of the clean up, and 39 minutes to the end of Part 1. No call of the loop on the API failed in any scenario. The pass used up to 31.5 GB of memory on the machine and 121 GB of disk above its start.
- The steps of that pass. Step 3 took 98 s. Step 4 took 11 minutes and 51 seconds, and the base image of step 5 has 1.1 GB. `up.sh` of step 7 ran in one go in 5 minutes and 56 seconds. The pod of step 8 ran on Cloud Hypervisor and printed the same kernel version as on amd64. The image load of step 9 took 5 minutes and 16 seconds.
- The scenarios of that pass. In scenario 1 the Service had its address after 4 s, the status was `Provisioned` after 148 s, and each of the four nodes was Ready after 214 s. In scenario 3 the node was Ready again after 40 s. In scenario 4 the fourth node took 97 s and the new node after the delete 176 s, with 324 calls and no failure. The rollout of scenario 5 took 466 s, with 429 calls and no failure. In scenario 6 the change took 339 s and the rollout after it 525 s, with no failed call, and each of the three new nodes joined at its first attempt. The upgrade of scenario 7 took 624 s, and each of the 581 calls had an answer. In scenario 8 three workers were Ready after 76 s, a delete with a new worker took 69 s and a reboot 18 s. In scenario 9 one wait of 16 minutes was enough: the rollout ended 1480 s after the patch, and each of the 1350 calls had an answer. In scenario 10 the cluster was gone after 53 s, and the twelve volumes were free after 65 s. The clean up left no cluster, no container, no network and no loop device of the run.
- A check after that pass showed the limit of the device tree guest: a container with a block volume did not start again in the same pod. "Known obstacles" has it. No step and no scenario of this guide needs such a start. On amd64 the same check passed.
- Each mark of a step or a scenario below, with its times and numbers, is from amd64.
- Before the pass, an experiment on the same machine ran scenarios 1, 3, 4, 5 and 10 on Cloud Hypervisor, with an image and a copy of the scripts that were made by hand.
- Earlier on 2026-11-28 the pods ran on QEMU on arm64. In that form each step and each scenario passed on the same machine, and the whole guide passed in one pass in 2 hours and 12 minutes. Those runs are history now, because the scripts of the tree have no QEMU path for arm64 any more.

## The marks

- **Ran in the first run of 2026-11-28.** The step or the scenario passed as this guide has it, in the first run of the guide on the amd64 machine. The mark has its times, and what a first try showed where a second try was necessary. Each step and each scenario with this mark also passed in the two one-pass runs of the first paragraph, but for one line of the pass rule of scenario 7 on amd64: on the arm64 machine on Cloud Hypervisor on the same day, and on the amd64 machine in the run that ended on 2026-11-29.

Each step and each scenario has this mark now. A mark has the times of amd64 only, and "On arm64" has the times of the arm64 pass. A mark says nothing about this path as a whole. The whole path passed in one pass on the arm64 machine and on the amd64 machine, from the two commits of the first paragraph.

## Part 1, set up

Set these names in each shell that you use for the guide:

```bash
export TRY=~/podvm-try
export NVKE=$TRY/dsx-nvke KATA_SRC=$TRY/kata-containers
export KATA_GUEST_DIR=~/.local/state/podvm-kind/kata-guest
export PATH=$NVKE/cli/bin:$PATH
kh() { kubectl --context kind-podvm "$@"; }                         # the host cluster
kc() { kubectl --kubeconfig $TRY/podvm-example.kubeconfig "$@"; }   # the new cluster
```

The run follows `controller/hack/podvm-kind/README.md` of the NVKE tree. This guide calls it the README. Where a step says "README, section", run the commands of that section as they are.

### 1. Check the machine

**Ran in the first run of 2026-11-28.**

```bash
ls -l /dev/kvm
docker version --format '{{.Server.Version}}' && docker buildx version
docker run --rm busybox:1.36 wget -q -O /dev/null https://github.com && echo "a container reaches the internet"
```

- **See.** The device, a Docker version of 28 or more, a `buildx` version, and the last line.
- **If not.** Read "Known obstacles" at the end before you go on.

### 2. Get the two trees

**Ran in the first run of 2026-11-28.**

```bash
mkdir -p $TRY && cd $TRY
git clone --branch integration/control-plane-kata-pods https://github.com/dims/dsx-nvke.git
git clone --branch integration/control-plane-kata-pods https://github.com/dims/kata-containers.git
```

- **See.** `git -C $NVKE log -1 --format=%h` and `git -C $KATA_SRC log -1 --format=%h` print the two commits of the first lines, or newer ones.

### 3. Build the guest kernel

**Ran in the first run of 2026-11-28.** The build took 68 s on 64 CPUs.

Run the commands of `cluster-api-provider-podvm/node-image/README.md`, section "The guest kernel", from `$NVKE`. Then:

```bash
mkdir -p $KATA_GUEST_DIR
cp ~/kata-kernel/out/opt/kata/share/kata-containers/vmlinux-6.18.62-211 $KATA_GUEST_DIR/vmlinux
grep -c -E '^CONFIG_(OPENVSWITCH|INET_DIAG_DESTROY)=y' ~/kata-kernel/out/opt/kata/share/kata-containers/config-6.18.62-211
```

- **See.** The last command prints `2`.
- **If not.** The two option files were not in `tools/packaging/kernel/configs/fragments/common/` at the `setup` step. Copy them and build again.

### 4. Build the guest image

**Ran in the first run of 2026-11-28.** The build took 6 min 24 s. Scenario 1 showed the first of the two changes in the agent of the image: a pod that runs systemd takes an exec probe. The second, a stop in seconds, shows when a pod stops, from scenario 3 on.

Run the block of the README, section "1. Build the guest kernel and the guest image", that starts with `USE_CACHE=no`. It builds `kata-containers.img`. Do not run the block before it, which sets `KATA_SRC` to a folder in the home folder and clones the Kata tree a second time. `KATA_SRC` is the Kata tree of step 2, which has the two agent changes.

On arm64 run one more command of that section, from `$NVKE`:

```bash
KATA_SRC="${KATA_SRC}" controller/hack/podvm-kind/kata-deploy-image.sh
```

It builds `podvm-kata-deploy:4.4.0`: the kata-deploy image of Kata Containers 4.4.0 with the one configuration file that Cloud Hypervisor needs on arm64. Step 7 loads it. This command was not in the first run, which was on amd64. It ran in the one-pass run on arm64, in 38 s with the pull of the image of Kata. The Kata tree of the two earlier one-pass runs also had a third agent change, which a block volume needs on arm64 when the guest boots with a device tree. The tip of the Kata branch does not have it any more, because a guest with ACPI does not need it. "On arm64" has why. On amd64 the command does nothing.

- **See.** `ls -lh $KATA_GUEST_DIR/kata-containers.img` shows a file of about 100 MB. On arm64 `docker image inspect podvm-kata-deploy:4.4.0 --format '{{.Architecture}}'` prints `arm64`.
- **If not.** The build runs in containers and downloads a Rust toolchain and packages. A failed download is the usual cause.

### 5. Build the base node image

**Ran in the first run of 2026-11-28.** The two commands took 3 min 22 s.

Run the two commands of `cluster-api-provider-podvm/node-image/README.md`, section "The base image".

- **See.** `docker image inspect cwe-capd-kindest-node:local --format '{{.Size}}'` prints a size of about 1.2 GB.

### 6. Build the other images and nvkectl

**Ran in the first run of 2026-11-28.** The README had five commands then, and they took 1 min 54 s. The sixth command, the build of the image of the profiles, came into the README during the run. It ran in step 12 of that run and makes an image of 4 MB.

Run the commands of the README, section "2. Build the images and nvkectl", from `$NVKE`.

- **See.** `docker image inspect podvm-node:local nvke-controller:local cluster-api-provider-podvm:latest docker.local/cwe-profiles:tilt --format '{{.RepoTags}}'` prints four lines, and `nvkectl version` prints a version.
- The node image of this tree ran in a pod for the first time in scenario 1 of the first run.

### 7. Bring the host cluster up

**Ran in the first run of 2026-11-28.** The first try stopped at the step `kata`, and the fix is in the public branch. A second pass at the end of the run ran the script in one go from the public tip: 3 min 9 s, and each check below passed.

```bash
$NVKE/controller/hack/podvm-kind/up.sh
```

The script runs eight steps. Each can run again alone, for example `up.sh kata`.

| Step | What it makes | Mark |
|---|---|---|
| `host` | The kernel modules of Kata and a higher inotify limit | Ran in the first run |
| `network` | The Docker network `podvm-nodenet`, `172.28.0.0/16` | Ran in the first run |
| `cluster` | The kind cluster `podvm` with one control plane node and three workers | Ran in the first run |
| `nodes` | In each kind node: D-Bus, loop device nodes, the bridge `br-nodenet`, two CNI plugins | Ran in the first run |
| `multus` | Multus, the namespace `podvm-clusters` and its network attachment | Ran in the first run |
| `kata` | Kata Containers 4.4.0 with the runtime class `kata-podvm`. On arm64 from the image of step 4, which the step loads into the kind nodes first | Ran in the first run, at the second try. The load for arm64 ran in the one-pass run on arm64 |
| `metallb` | MetalLB with a pool on the node network | Ran in the first run. It answers on the node network: scenario 1 |
| `storage` | Loop devices and the local static provisioner in block mode | Ran in the first run |

```bash
kh get nodes
kh get runtimeclass kata-podvm
kh -n podvm-clusters get network-attachment-definitions
kh -n metallb-system get pods
kh get pv
```

- **See.** Four nodes that are Ready. The runtime class. The attachment `nodenet`. MetalLB pods that run. Twelve volumes with the status `Available` and the class `podvm-block`, six of 20Gi and six of 8Gi.
- **If not.** The script stops at the first fault and names the step. Correct the cause and run that step again. With fewer than twelve volumes, read the logs of the pods in the namespace `local-static-provisioner`. On arm64 the message `no image podvm-kata-deploy:4.4.0` at the step `kata` means that the last command of step 4 did not run.

### 8. Check Kata

**Ran in the first run of 2026-11-28.**

```bash
kh run kata-check --image=busybox:1.36 --restart=Never --overrides='{"spec":{"runtimeClassName":"kata-podvm"}}' -- sleep 3600
kh wait --for=condition=Ready pod/kata-check --timeout=120s
kh exec kata-check -- uname -r
kh delete pod kata-check
```

- **See.** `uname -r` prints `6.18.62`, which is the guest kernel and not the kernel of the machine.
- **If not.** `kh describe pod kata-check` names the fault. A message about the kernel or the image file means that step 3 or 4 did not give the file that `up.sh kata` copied.

### 9. Load the images into the kind nodes

**Ran in the first run of 2026-11-28.** The load of the three large images took 2 min 22 s. The fourth, the image of the profiles, came into the loop during the run and went into the nodes in step 12.

Run the loop of the README, section "3. Bring the host cluster up".

- **See.** `docker exec podvm-worker crictl images | grep -c -E 'podvm-node|nvke-controller|cluster-api-provider-podvm|cwe-profiles'` prints `4`.

### 10. Install Cluster API and the provider

**Ran in the first run of 2026-11-28.** It took 18 s.

Run the commands of the README, section "4. Install Cluster API and the provider", from `$NVKE`.

- **See.** `kh -n podvm-system rollout status deployment/podvm-controller-manager` ends with "successfully rolled out".

### 11. Install CAPNICo and start the simulator

**Ran in the first run of 2026-11-28.** The first try stopped, because the README called `install-capnico.sh` by its path and the script has no execute bit. The fix is in the public branch. A second pass at the end of the run passed from the public tip, in 1 min 12 s.

Run the commands of the README, section "5. Install CAPNICo and start the simulator", from `$NVKE`. They get the CAPNICo source as a Go module, build CAPNICo from it and start the simulator.

- **See.** `kh -n capnico-system get pods` shows a manager that runs. `up.sh sim` ends with no error. It waits for the answer of the simulator itself.
- **If not.** The log of the simulator is `~/.local/state/podvm-kind/nico-sim/nico-sim.log`. For a fault of `kind load`, read "Known obstacles".
- A worker of the simulator is a privileged container on the kernel of your machine. `up.sh sim` loads the kernel module `openvswitch` for it.

### 12. Install the management plane

**Ran in the first run of 2026-11-28.** The first try stopped, because the README had no step for the image of the profiles fixture. The fix is in the public branch: steps 6 and 9 now build and load four images. A second pass at the end of the run passed from the public tip, in 1 min 55 s.

Run the commands of the README, section "6. Install the management plane", from `$NVKE`.

```bash
helm --kube-context kind-podvm list --all-namespaces
kh -n nvke-controller get pods
kh get clusterrole nvke-controller-podvm
```

- **See.** The five releases of this step with the status `deployed`: `postgresql`, `spire-crds`, `temporal`, `spire` and `nvke-controller`. The list also has the four releases of the steps before. A controller pod that runs. The ClusterRole.
- From this step on `kh get pv` prints 13 lines: the twelve volumes of the class `podvm-block`, and one volume of the class `standard`, which the SPIRE server of the host cluster holds.
- **If not.** The script prints the item that failed. `kh get pods --all-namespaces | grep -v -E 'Running|Completed'` shows what does not start.

### 13. Point nvkectl at the API

**Ran in the first run of 2026-11-28.**

Run the commands of the README, section "7. Create a cluster", up to `nvkectl config set-site`. Stop before `nvkectl create cluster`. The first line sets `API_PORT`, the local port of the port forward. Take another free port there when something on the machine listens on 8080.

```bash
nvkectl get clusters
export API=http://localhost:${API_PORT}
TOKEN=$(kh -n nke-clients create token nke-client --audience https://nke.tilt.local)
curl -s -o /dev/null -w '%{http_code}\n' -H "Authorization: Bearer $TOKEN" "$API/api/clusters"
```

- **See.** An empty list from `nvkectl`, with no authentication error, and `200` from `curl`.
- `nvkectl` gets its own token. `curl` needs `$TOKEN`. A token lasts one hour, so make a new one when a call answers `401`.

## Part 2, scenarios

Run them on one cluster, in the order of this guide, from 1 to 10. Scenario 9 comes last before the delete, because NVKE keeps a mark on a kind worker that was full for 3 hours after it, and a later rollout of the control plane can have more waits in that time. Each one names its pass rule. The numbers are those of the scenarios page of the repository, `controller/hack/podvm-kind/SCENARIOS.md`, which the NVKE branch of this guide has since 2026-11-29. Run reports from before 2026-11-29 01:30 use 8 for the upgrade, 9 for the workers and 7 for the full failure domain.

Three helpers for the scenarios:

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

`nodes` lists each node of the cluster with its ID. `template` prints a patch with the machine template for one node image. `load` puts an image into the kind nodes.

### Scenario 1, one request makes the cluster

**Ran in the first run of 2026-11-28.** It was the first cluster with the Service that the provider makes, and the first run of the node image of this tree in a pod.

```bash
cd $NVKE
nvkectl create cluster -f cli/examples/podvm-cluster.yaml
kh -n podvm-clusters get service,pods -o wide
nvkectl get clusters podvm-example
nvkectl get kubeconfig podvm-example --output-file $TRY/podvm-example.kubeconfig
kc get nodes -o wide
```

- **Pass.** The Service `podvm-example-control-plane` has the external address `172.28.255.220`. Three pods run, each on another kind worker. The cluster has the status `Provisioned`. `kc get nodes` shows three control plane nodes and one worker, each Ready. No other step by hand. The status `Provisioned` comes when the first control plane node is up. The other nodes join after that, so run the last command again until it shows four nodes.
- **Time.** In the first run the Service had its address after 11 s, the status `Provisioned` came after 3 min 29 s, and the last of the four nodes was Ready after 5 min 37 s. Two more clusters in the same run took 12 s, 3 min 21 s and 5 min 12 s, and 11 s, 3 min 26 s and 6 min 7 s.
- **If not.** `kh -n nvke-system get podvmclusters,podvmmachines` shows the reason of the provider. For a pod that stays Pending, run `kh -n podvm-clusters describe pod <name>`. For a node that does not join, read `kh -n nvke-controller logs deployment/nvke-controller`.

### Scenario 2, pod traffic between the nodes

**Ran in the first run of 2026-11-28.** The block took 10 s. It was the first run with a worker on the one node network.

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

- **Pass.** With four nodes: 16 lines for the pods and 4 lines for the Service, each with `ok`. The Service lines also prove the name service.
- **If not.** Lines that fail only between a control plane node and the worker mean that the tunnels of the pod network do not work between the two.

### Scenario 3, a lost pod comes back

**Ran in the first run of 2026-11-28.** The delete returned after 22 s. The new pod was ready and its node Ready 61 s after the delete.

```bash
kh -n podvm-clusters get pods -o wide
POD=$(kh -n podvm-clusters get pods -o name | head -n 1)
kh -n podvm-clusters delete $POD
kh -n podvm-clusters get pods -o wide --watch
```

- **Pass.** A new pod comes with the same name, on the same kind worker. Its node is Ready again in `kc get nodes -o wide`, with the same name and the same address. No request to NVKE.

### Scenario 4, replace a control plane node

**Ran in the first run of 2026-11-28.** The oldest control plane node is the first line of `kc get nodes --sort-by=.metadata.creationTimestamp`.

```bash
nvkectl patch cluster podvm-example --patch 'controlPlaneConfig: {desiredCount: 4}'
nodes                                        # wait for four control plane nodes with True
curl -X DELETE -H "Authorization: Bearer $TOKEN" "$API/api/nodes/<ID of the oldest control plane node>"
nodes                                        # wait: the old node is gone, a new one has True
nvkectl patch cluster podvm-example --patch 'controlPlaneConfig: {desiredCount: 3}'
```

- **Pass.** After the DELETE a new control plane node joins, and NVKE does it alone. At the end `kc get nodes` shows three control plane nodes that are Ready. Some minutes later `kh get pv` shows no volume with the status `Released`.
- **Why 4 first.** NVKE refuses the delete of a control plane node while only three are joined.
- **Time.** In the first run the fourth node took 2 min 21 s, and the new node after the delete 4 min 15 s. After the last patch NVKE removed one node in 73 s. The volumes of each removed node were `Available` again in under 30 s.

### Scenario 5, roll the control plane to a new image

**Ran in the first run of 2026-11-28.** The load of the tag took 1 min 45 s.

```bash
docker tag podvm-node:local podvm-node:local-b && load podvm-node:local-b
template podvm-node:local-b | nvkectl patch cluster podvm-example --patch-file -
```

In a second shell, call the API of the new cluster each second until the rollout ends:

```bash
while sleep 1; do kc get --raw /readyz --request-timeout=3s >/dev/null && echo ok || echo FAIL; done
```

- **Pass.** NVKE replaces the three control plane nodes one after the other. `kh -n podvm-clusters get pods -o jsonpath='{.items[*].spec.containers[0].image}'` shows the new tag three times. The loop prints no `FAIL`. The status of the cluster is `Provisioned` for about one to two and a half minutes after the patch, and `Recycling` from then to the end of the rollout.
- **Time.** In the first run the rollout took 10 min 30 s, and 620 of 620 calls had an answer. The status `Provisioned` lasted about 145 s after the patch in the pass on amd64 from the tested pair, and 79 s in the pass on arm64. In an earlier one-pass run on amd64 it lasted 94 s.
- The provider README, section "Roll to a new image", has the rules of this request.

### Scenario 6, turn etcd encryption on

**Ran in the first run of 2026-11-28, at the second try and on a cluster that was made again.** The first try did not pass: the fork of this guide had no version tag then. "Known obstacles" has what you see with no tag.

```bash
nvkectl patch cluster podvm-example --patch 'enableEtcdEncryption: true'
nvkectl get clusters podvm-example
nvkectl get clusters podvm-example -o yaml | grep etcdEncrypted
```

- **Pass.** The status goes to `Updating` and back to `Provisioned`. Then `etcdEncrypted` is `true`, and each node is Ready. Then run the patch of scenario 5 with the tag `podvm-node:local`: a control plane node must still join after encryption. The rollout after it ends with three new control plane nodes. The last block of this scenario prints `k8s:enc:secretbox:v1:`, and `kc get secret enc-check -o jsonpath='{.data.k}' | base64 -d` still prints `v`. This is the pass rule of the scenarios page of the tree. The first run used another tag for it, because its cluster was new and ran `podvm-node:local`.
- **If not.** If the status stays `Updating` for more than 10 minutes, search the log of the controller: `kh -n nvke-controller logs deployment/nvke-controller --since=5m | grep 'Activity error'` shows the reason.
- **Time.** In the first run the change took 6 min 58 s, and the rollout after it 10 min 26 s. The loop of scenario 5 on the API had an answer to each call in both.

To see that a new Secret is stored encrypted, read it from etcd:

```bash
kc create secret generic enc-check --from-literal=k=v
N=$(kc get nodes -l node-role.kubernetes.io/control-plane -o name | head -n 1 | sed 's#node/##')
kc -n kube-system exec etcd-$N -- etcdctl --endpoints=https://127.0.0.1:2379 \
  --cacert=/etc/kubernetes/pki/etcd/ca.crt --cert=/etc/kubernetes/pki/etcd/server.crt --key=/etc/kubernetes/pki/etcd/server.key \
  get /registry/secrets/default/enc-check --print-value-only | head -c 21; echo
```

- **See.** `k8s:enc:secretbox:v1:`. `kc get secret enc-check -o jsonpath='{.data.k}' | base64 -d` still prints `v`.

### Scenario 7, upgrade the Kubernetes version

**Ran in the first run of 2026-11-28, on a cluster that was made again.** It was the first upgrade with a node image for 1.37.0 from the public scripts.

A node runs only the version that its image carries. So build a second pair of images first. The first command of the block is the second command of step 5, with `CAPD_KINDEST_NODE_IMAGE=cwe-capd-kindest-node:v1.37.0` in place of its image name and with `CAPD_KINDEST_NODE_TAG=v1.37.0` added. The block has it in full, as the section "A second Kubernetes version" of `cluster-api-provider-podvm/node-image/README.md` has it, so it runs from a new shell too. The files of the first command of step 5 are still in `controller/.local/podvm-bundles`.

```bash
cd $NVKE
cd controller
bundles="$PWD/.local/podvm-bundles"
arch="$(go env GOARCH)"
CAPD_KINDEST_NODE_TAG=v1.37.0 \
CAPD_KINDEST_NODE_IMAGE=cwe-capd-kindest-node:v1.37.0 \
CAPD_SPIRE_ATTESTATION_METHOD=joinToken \
CAPD_NODE_AGENT_LOCAL_BUILD=true \
SPIRE_AGENT_BUNDLE_PATH="$bundles/spire-agent.tgz" \
CAPD_CNI_CHARTS_DEB_PATH="$bundles/nvke-cni-ovn-charts-2.4.2_2.4.2_${arch}.deb" \
CAPD_CNI_IMAGES_DEB_PATH="$bundles/nvke-cni-ovn-images-2.4.2_2.4.2_${arch}.deb" \
CAPD_HELM_DEB_PATH="$bundles/nke-e2e-helm.deb" \
  bash hack/capd-kindest-node/build-image.sh
cd ..
BASE_IMAGE=cwe-capd-kindest-node:v1.37.0 IMAGE=podvm-node:v1.37.0 cluster-api-provider-podvm/node-image/build-image.sh
load podvm-node:v1.37.0
{ echo 'controlPlaneKubernetesVersion: "1.37.0"'; template podvm-node:v1.37.0; } | nvkectl patch cluster podvm-example --patch-file -
```

- **Pass.** NVKE replaces each control plane node. `kc get nodes` shows `v1.37.0` on the three control plane nodes, and the cluster is `Provisioned`. The worker keeps its version. The loop of scenario 5 prints no `FAIL` during the upgrade, so start that loop in a second shell before the patch. In one run on amd64 it printed `FAIL` two times in 760 calls, at a time when etcd was slow on the one disk of the machine. "Known obstacles" has that case. This is the pass rule of the scenarios page of the tree.
- **Time.** In the first run the two image builds took 44 s and 24 s, the load 2 min 3 s, and the upgrade 12 min 44 s. A second run, with the fix of the gate around the last upgrade step, took 13 min 5 s.
- The loop of scenario 5 on the API had 740 of 742 calls with an answer at the first run. Two calls failed within 6 s, when NVKE ran the last upgrade step on the newest node and its etcd started again. The node agent now takes the node out of the shared address for that step. The second run had 768 of 768 calls with an answer. In the run on amd64 of 2026-11-29 the upgrade passed, and 2 of its 807 calls failed, 4 s apart. Both went to a node that was not the node of the upgrade step, while the etcd member of that node was behind for about 15 s. The node of the upgrade step was out of the shared address 7 s before, so the gate did its work. The times fit the clean of the two volumes of a deleted node on the same kind worker, which share one disk with the etcd volume in this set up. No log line proves that cause. In the pass on amd64 from the tested pair 2 of 5,100 calls failed, both in the upgrade, 4 s apart. They are 2 of the 760 calls of the upgrade. The leader of etcd sat on the kind worker where the provisioner cleaned the two volumes of the node that had just left, and it wrote a line `slow fdatasync` with 2.2 s. In the pass on arm64 no call failed. "Known obstacles" has it.
- A load of a second node image takes 14 to 16 GB of disk in the four kind nodes.

### Scenario 8, workers from the simulator

**Ran in the first run of 2026-11-28, on a cluster that was made again.** Each worker has one network.

```bash
ID=$(nvkectl get clusters podvm-example -o json | jq -r '.[0].id')
sed "s/^clusterID: .*/clusterID: $ID/" $NVKE/cli/examples/podvm-nico-mock-nodepool.yaml | nvkectl create nodepool -f -
nvkectl patch nodepool extra-workers --cluster podvm-example --patch 'desiredNodeCount: 2'
nodes                                        # wait for three workers with True
curl -X DELETE -H "Authorization: Bearer $TOKEN" "$API/api/nodes/<ID of one worker>"
kc get node <name of another worker> -o jsonpath='{.status.nodeInfo.bootID}{"\n"}'
kc label node <name of that worker> nvke.nvidia.com/reboot=try-1
```

- **Pass, add.** The new workers join and are Ready. `docker ps` shows one container for each worker.
- **Pass, remove.** The worker leaves the cluster, its container is gone, and NVKE makes a new one because the pool still asks for its count.
- **Pass, reboot.** The Node is not Ready for a short time. Then it is Ready with another boot ID.
- **Time.** In the first run 57 s for the two new workers, 73 s for a delete with a new worker, and 12 s for a reboot. The run made the reboot request for a worker that had joined some seconds before.
- A worker of the simulator runs the Kubernetes version of its image, v1.36.4, also after scenario 7, where `nvkectl get nodepools --cluster podvm-example` shows 1.37.0 for the new pool.
- A lower count of a pool removes no node. Only a node delete does.
- The README has the label command, in its section "9. Add workers". The label is the reboot request of NVKE.

### Scenario 9, a full failure domain

**Ran in the first run of 2026-11-28, two times.** The first time it ran before scenario 7. The second time it ran in this place and with these commands, on a cluster that was made again. In the lab a worker that was a pod took the place. Here a plain pod does. Those runs had an earlier rule: NVKE deleted the node that waited after about 16 minutes and made a new one. With the commit of the first lines NVKE moves the node, and the scenario passed in that form in both passes of the first paragraph.

Run this scenario last before the delete. After it NVKE keeps a mark on each kind worker that was full for 3 hours, and a later rollout of the control plane can have more waits in that time.

Each kind worker has two volume places, and a control plane node holds one. Check with `kh -n podvm-clusters get pods -o wide` that `podvm-worker` runs one control plane pod. Give the node image that the control plane runs a second name, take the second place of `podvm-worker`, then roll the control plane to the second name:

```bash
NOW=$(kh -n podvm-clusters get pods -l cluster.x-k8s.io/control-plane -o jsonpath='{.items[0].spec.containers[0].image}' | sed 's#.*/##')
docker tag $NOW $NOW-x && load $NOW-x
kh -n podvm-clusters apply -f - <<'EOF'
apiVersion: v1
kind: PersistentVolumeClaim
metadata: {name: blocker-var}
spec: {storageClassName: podvm-block, volumeMode: Block, accessModes: [ReadWriteOnce], resources: {requests: {storage: 20Gi}}}
---
apiVersion: v1
kind: PersistentVolumeClaim
metadata: {name: blocker-etcd}
spec: {storageClassName: podvm-block, volumeMode: Block, accessModes: [ReadWriteOnce], resources: {requests: {storage: 8Gi}}}
---
apiVersion: v1
kind: Pod
metadata: {name: blocker}
spec:
  nodeSelector: {kubernetes.io/hostname: podvm-worker}
  containers:
    - name: pause
      image: registry.k8s.io/pause:3.10
      volumeDevices: [{name: var, devicePath: /dev/blocker-var}, {name: etcd, devicePath: /dev/blocker-etcd}]
  volumes:
    - {name: var, persistentVolumeClaim: {claimName: blocker-var}}
    - {name: etcd, persistentVolumeClaim: {claimName: blocker-etcd}}
EOF
template $NOW-x | nvkectl patch cluster podvm-example --patch-file -
kh -n nvke-system get podvmmachines --watch
```

- **Pass.** One machine shows the reason `FailureDomainUnavailable`, and its pod stays Pending. About 10 minutes later NVKE moves the node. Its grace period is 10 minutes by default. The machine is the same one. Its reason goes to `WaitingForPod` and then to `WaitingForNodeAgent`, and `kh -n podvm-clusters get pods -o wide` shows its pod, with the same name, on another kind worker. The rollout then ends with three new nodes. This is the pass rule of the scenarios page of the tree, `controller/hack/podvm-kind/SCENARIOS.md`.
- **If not.** If no machine shows the reason, the pod `blocker` does not hold the second place. `kh -n podvm-clusters get pods -o wide` must show it as Running on `podvm-worker`. The provider README, section "A pod with no place", says what the provider and NVKE do. A machine that keeps the reason for much longer than the grace period, or that NVKE deletes, shows an NVKE controller without the move. The README, section "What this folder needs from NVKE", says what the controller must have.
- **The wait can come up to three times.** A new node of the rollout can start on a kind worker whose old node has not left yet, and that kind worker is full then. Each wait ends with a move after the grace period. So give the scenario up to 75 minutes. In the pass on amd64 the wait came two times, each move came 607 s after its report, and the rollout ended 1,872 s after the patch. In the pass on arm64 it came three times, each move came 606 s after its report, the third move went to a kind worker with a mark, and the rollout ended 2,334 s after the patch. How many times it comes depends on the order in which NVKE replaces the old nodes. NVKE reads that order from its database with no order rule, so a reader cannot choose it with the place of the blocker.
- **The limits of the move.** While no kind worker has room, a node moves again and again, one move after each grace period, and only room on a kind worker ends it. A move keeps the Machine, so the node keeps its SPIRE join token. The NVKE controller makes that token for 1 hour by default, the chart value `spiffe.spire.joinTokenTTL`. A node that waits and moves for longer can start with a token that is no longer valid. Both limits are from the provider README of the tree, and no run showed them.
- **What the status says.** The status of the cluster does not show the wait or the move. `nvkectl get clusters podvm-example` shows `Recycling` in the whole wait, as in a rollout with no wait. Neither the API nor `nvkectl` names a failure domain or a mark. So watch the machines of the provider, as the last line of the block does.
- **What stays.** At the end a kind worker can run two control plane nodes and another one none. NVKE keeps a mark on each kind worker that was full for 3 hours. A new node does not start there in that time, and a move takes a kind worker with a mark again only when no other is left. So a rollout in that time can have more waits of one grace period.
- **After it.** `kh -n podvm-clusters delete pod/blocker pvc/blocker-var pvc/blocker-etcd`.
- **Time.** In the first run 42 minutes with two waits of 16 minutes the first time, and 26 minutes with one wait the second time. The loop of scenario 5 on the API had an answer to each call, 2419 and 1522. In the one-pass run on amd64 the rollout took 44 minutes with two waits of 16 minutes, and each of the 2526 calls had an answer. In the run on amd64 of 2026-11-29 the scenario did not pass: it took 71 minutes, with two waits of 16 minutes and a third wait that the run ended after 30 minutes. Those times are from the earlier rule. With the commit of the first lines, from the patch to three new nodes: 31 minutes on amd64 with two waits, and 39 minutes on arm64 with three waits.

### Scenario 10, delete the cluster

**Ran in the first run of 2026-11-28.**

```bash
nvkectl delete cluster podvm-example
nvkectl get clusters
kh -n podvm-clusters get pods,pvc,service
kh -n nvke-system get podvmclusters,podvmmachines
kh get pv
docker ps --format '{{.Names}}'
```

- **Pass.** No cluster, no pod, no claim, no Service and no provider object. Twelve volumes of the class `podvm-block` with the status `Available` again, with no step by hand. `kh get pv` prints a thirteenth line, the volume of the class `standard` of step 12, which stays `Bound`. In `docker ps` only the four kind nodes, and the build container of `buildx` if step 6 made one.
- **Time.** In the first run the delete ran two times. A cluster with one worker was gone from `nvkectl` after 100 s, and the twelve volumes were `Available` after 121 s. A cluster with three workers, right after scenario 9, took 48 s and 59 s.

## Not possible from public interfaces yet

- **A forced certificate renewal.** `nvkectl` and the API have no call for it. The product page starts a Temporal workflow from inside the management cluster.
- **A rotation of the etcd encryption key.** The same. Only a Temporal workflow starts it.
- **A reboot through the API or `nvkectl`.** The product page says that it is not available yet. Scenario 8 uses the label.
- **A control plane that cannot open a connection to the workers.** That needs a proxy between the two. Only a prototype exists.

## Known obstacles

- **A firewall that drops forwarded packets from a Docker bridge.** Then no container reaches the internet. A kind node cannot install D-Bus or pull an image, a new node cannot pull, and the build containers of Kata cannot download. Step 1 shows it. The guide has no way around it.
- **A resolver that a container cannot reach.** Docker gives a container the name servers of the machine. If the name server of the machine answers only on a VPN interface, step 1 fails with `bad address`, also when the firewall is open. Give the Docker daemon a name server that a container reaches, with its `dns` setting.
- **A Docker with no `buildx`.** The controller image and the provider image need it. Install the `buildx` plugin of Docker.
- **A proxy.** Docker, the kind nodes and the nodes of the new cluster each need the proxy settings. This guide does not set them.
- **`kind load docker-image` fails.** With the containerd image store of Docker, kind cannot import an image that has one platform. `install-capnico.sh` uses `kind load` for the CAPNICo image. If it fails, the image `cluster-api-provider-nico:local` is built and not loaded. Load it with the `load` helper of Part 2. Then run the `install-capnico.sh` line of the README again with `KIND_BIN=true` in front, so that the script skips its own load.
- **A clone with no version tag.** The build of step 5 names the node agent of the image with `git describe --tags --match 'v*'`. In a clone with no such tag the name is a commit, as `nvke-agent --version` in a node shows. NVKE needs a node agent of the version 0.1.26 or newer to turn etcd encryption on, and it cannot read a commit as a version. In scenario 6 the status of the cluster then stays `Updating` for 30 minutes and goes to `UpdateFailed`. `etcdEncrypted` stays `false`, no node changes, and the log of the controller has the line `node agent version "<commit>" on control-plane node <name> is older than required version 0.1.26` each minute. NVKE takes the next request after that. The other scenarios do not need the version. The fork of this guide has one version tag since 2026-11-28. A fork or a shallow clone with no tag still meets this. `git describe --tags --match 'v*'` in the tree shows if a tag is there.
- **The subnet `172.28.0.0/16` is in use.** `up.sh network` then fails. The subnet is a constant of `up.sh`, of `metallb.yaml` and of the example request.
- **A restart of the machine or of a kind node.** The bridge and the loop devices are gone then. Run `up.sh` again.
- **One disk under each volume.** The volume places are loop devices over files on the one disk of the machine. While the provisioner cleans the volumes of a node that left, etcd of a node on the same kind worker can be slow for some seconds. In the pass on amd64 2 of 5,100 calls of the loop on the API failed in such a moment, in the upgrade of scenario 7. It is a limit of this kind host cluster, where each volume place is a file on the one disk of the machine.
- **On arm64 with ACPI, a start of a container right after its end can fail one time.** The message is `The file is already locked`. The kubelet starts the container again, and no step by hand is necessary. In the test with ACPI one of five starts failed that way, 68 ms after the end of the old container, and the next try passed 13 s later.
- **On arm64 with a device tree guest, a container with a block volume does not start again in the same pod.** This is the form of the earlier pair, [`b2b27e33`](https://github.com/dims/dsx-nvke/commit/b2b27e332fc5eddf84ddb8f484b098c9f9a00dc2) with [`f59366956`](https://github.com/dims/kata-containers/commit/f59366956ad9aab754b169c4b81337813bf50087). The two commits of the first lines boot the guest with ACPI, where the point above holds. A Cloud Hypervisor guest on arm64 that boots with a device tree does not give a disk back when its container ends. The next start of that container in the same pod then fails with `The file is already locked`, and the pod stays in `CrashLoopBackOff`. A check after the one-pass run on arm64 showed it with a plain pod: the container ran one time, and each of six restarts failed. No step and no scenario of this guide starts a container again in place. NVKE and the provider make a new pod, and a new pod gets its disks. If a pod of your run shows this error, delete the pod, as scenario 3 does for a control plane pod. On amd64 the same check passed at the end of the one-pass run: the container came back each of three times, with its block volume.

## Clean up

```bash
nvkectl delete cluster podvm-example        # if it still exists, and wait until it is gone
$NVKE/controller/hack/podvm-kind/down.sh
```

`down.sh` stops the simulator, deletes the kind cluster, detaches the loop devices, deletes their files and removes the network `podvm-nodenet`. Stop the port forward of step 13 too.

What stays on the machine:

- The kernel modules `vhost_vsock`, `vhost_net` and `openvswitch`, and the inotify limit, until the next restart.
- The Docker network `kind`, and each image that you built or pulled.
- The folders `$TRY`, `~/kata-kernel`, `~/.local/state/podvm-kind` and `/tmp/kata-out`.
- The site `podvm` in the settings of `nvkectl`, and its token cache.
