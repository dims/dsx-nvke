# Try it: control plane nodes of an NVKE cluster as Kata pods

State of 2026-12-01. No step and no command of this guide changed on that day, and the section "Known obstacles" has one new entry. The guide did not run again after the runs of 2026-11-29. The two branches of the list below are at the same commits as on 2026-11-30. On 2026-11-30 five pull requests of this work merged into the main branch of the NVKE repository: [pull request 2509](https://github.com/dsx-ai-factory/nvke/pull/2509), [pull request 2510](https://github.com/dsx-ai-factory/nvke/pull/2510), [pull request 2511](https://github.com/dsx-ai-factory/nvke/pull/2511), [pull request 2514](https://github.com/dsx-ai-factory/nvke/pull/2514) and [pull request 2515](https://github.com/dsx-ai-factory/nvke/pull/2515). The NVKE branch of this guide is not built again on that main branch. It still has its own copies of those changes, in their form of 2026-11-29. [Pull request 2518](https://github.com/dsx-ai-factory/nvke/pull/2518) of that repository has the feature and is an open draft. Its tree differs from this branch now. "Which commits ran" and "A run with no person" say how.

State of 2026-11-29. The guide uses two public branches:

- `integration/control-plane-kata-pods` of `https://github.com/dims/dsx-nvke`, at [`154d00a01`](https://github.com/dims/dsx-nvke/commit/154d00a01121448335f96dfdf1274d981eddce48)
- `integration/control-plane-kata-pods` of `https://github.com/dims/kata-containers`, at [`264bac84b`](https://github.com/dims/kata-containers/commit/264bac84bd50406e1f4d7e9c4e01ae65eb4edf43)

**The whole guide passed in one pass on amd64 and on arm64, on 2026-11-29, from the tested pair: the NVKE commit [`4271f80f1`](https://github.com/dims/dsx-nvke/commit/4271f80f138243904d501fb6762d80c7fc94d063) and the Kata commit of the first lines.** Each run started from fresh clones and a clean machine: steps 1 to 13, the ten scenarios in the order of this guide and the clean up, each at its first try, with no change of a file of the product and no step by hand. On amd64 it took 2 hours, 7 minutes and 3 seconds from the first clone to the end of the clean up. On arm64 it took 2 hours, 32 minutes and 5 seconds. In scenario 9 the wait came two times on amd64 and three times on arm64, and each wait ended with a move of the node, as the pass rule of the scenario says. On arm64 no call of the loop on the API failed in the scenarios, in 4,495 calls. On amd64 2 of 5,100 calls failed, both in the upgrade. So each step and each scenario passed in one pass on both machines, but for one line of the pass rule of scenario 7 on amd64: the loop printed `FAIL` two times in the 760 calls of the upgrade. That line was not in this guide when the two runs ran. It is in the scenarios page of the tree, and in this guide now. Scenario 7 and "Known obstacles" say what is known of the cause.

**Which commits ran.** Both passes ran the NVKE commit [`4271f80f1`](https://github.com/dims/dsx-nvke/commit/4271f80f138243904d501fb6762d80c7fc94d063), which stays on the fork as the branch `lab/integration-pr-2280`. After them two fresh readers ran the NVKE commit [`e2a52db8e`](https://github.com/dims/dsx-nvke/commit/e2a52db8ed03db66a4c31f88310758688544cbb0), which stays on the fork as the branch `lab/integration-fresh-readers-e2a52db8e`. A fresh reader was a new agent with no knowledge of this work. It got the public NVKE branch and one machine, and it read the pages of the tree and not this guide. One reader ran on arm64 and one on amd64, on 2026-11-29. Each did the set up, the ten scenarios in their order and the clean up from the pages alone, and no command of the pages failed. So a reader with only the public branch can do the set up and the ten scenarios on both architectures. The limits of those two runs: on arm64 the tools were on the machine before the run. On amd64 the firewall of the machine was open for the Docker bridges before the run, so the first point of "Known obstacles" did not show. And on amd64 the same line of scenario 7 did not hold, with one `FAIL` in 741 calls. The NVKE commit of the first lines differs from [`4271f80f1`](https://github.com/dims/dsx-nvke/commit/4271f80f138243904d501fb6762d80c7fc94d063) in 10 markdown files and in 24 other files. Five of the other files have one change: the spec `controller/api/openapi.yaml`, its two generated files, `controller/internal/server/cluster_network.go` and its test. The NVKE controller now refuses a request whose `controlPlaneEndpoint` has a DNS name with a label of more than 63 characters as its host. The request of this guide has an IPv4 address as the host, so no step of this guide changes. Three files are the clock program of the node image, in `cluster-api-provider-podvm/node-image/clock/`. A fix for a build on macOS moved its Linux call into a file of its own and changed no line of it, and the Linux code compiles to the same instructions as before. Nine files came on 2026-11-29 with a CI lane for this path, `PodVM E2E`: the workflow `.github/workflows/podvm-e2e.yml`, the `Makefile`, the script of the lane `controller/hack/ci/podvm-e2e.sh`, `controller/hack/nico-provider/install-capnico.sh`, the four scripts `up.sh`, `down.sh`, `detach-loop.sh` and `kata-guest-source.sh` of `controller/hack/podvm-kind/`, and `hack/test_e2e_path_filter.py`. The commits of the lane change the set up scripts `up.sh`, `down.sh` and `install-capnico.sh` and the block of scenario 8 of the scenarios page, and no file that scenarios 4 to 7 and 9 use after the set up. Seven files came on 2026-11-30 with specs of the shared end to end suite of the repository for that lane, all under `controller/test/e2e`: a request builder for this kind of cluster with two JSON files and its test, an entry in the table of the suite with its test, and one more file of the suite. They change no file that a step or a scenario of this guide uses. The commit differs from [`e2a52db8e`](https://github.com/dims/dsx-nvke/commit/e2a52db8ed03db66a4c31f88310758688544cbb0) in the same 34 files. What ran with the commits of the lane: the script of the lane ran the set up of the kind host cluster page and scenarios 1, 2, 3, 8 and 10, with no person. It passed on arm64 in the tree of this branch, two times, at commits of the lane before the last ones. It passed on amd64 on a runner of the NVKE repository on 2026-11-29, in the tree of [pull request 2518](https://github.com/dsx-ai-factory/nvke/pull/2518) of that repository. Since 2026-11-30 the script also runs 16 specs of the shared suite after the scenarios, and it passed with them four times on that runner and one time on arm64, each time in the tree of that pull request. On 2026-11-30 this branch was equal to that tree in each file of the lane but one, `controller/test/e2e/internal/nvke/request.go`, where this branch has changes of other pull requests. On 2026-12-01 it is not equal any more. That pull request got more commits, and its tree has another form of the workflow, of the script of the lane, of `up.sh` and of `down.sh`. On this branch, with the commits for the suite, only four checks ran: `go vet` of the suite module, its compile with the `oidc_acceptance` tag, `make test` and `make lint`. The script with the suite did not run on this branch. What did not run with the commits of the lane: scenarios 4 to 7 and 9, and this guide as a reader runs it, block by block. So no pass of this guide used the commit of the first lines. Before the commits of the lane the docs checks, the coverage check and the checks of the provider module passed, and before the change of the clock program the API compatibility check, the lint and the tests of the controller passed too. The commit of before that change differs from [`4271f80f1`](https://github.com/dims/dsx-nvke/commit/4271f80f138243904d501fb6762d80c7fc94d063) in markdown only, and it stays on the fork as the branch `lab/integration-markdown-only-f66545d0b`. Of the command blocks of this guide, four did not run in the two passes in the form of now. The last command of the block of scenario 9, which prints the reason of each machine, ran in the run of the reader on arm64 and in no run on amd64. The download lines of the tools in "What you need" ran in the run of the reader on amd64, and on arm64 only the line of Go ran in that form. And the clone line of step 2 had the name of the work branch in the two passes. And the block of scenario 8 is the block of the scenarios page at the commit of the first lines, which takes the ID of one worker and the name of another worker from two commands. The commands of this block ran in the script of the CI lane, on linux/arm64 and on linux/amd64, on 2026-11-29. The form with two places to fill in by hand is the one that ran in the passes of a reader before the lane of that day.

**A run with no person.** At the commit of the first lines the tree has a script that runs the set up and scenarios 1, 2, 3, 8 and 10 of this guide by itself and then removes the host cluster: `make test-e2e-podvm-ci` from the root of the NVKE clone. The page `controller/hack/podvm-kind/README.md` has it in its section "The run with no person". The script stops at its first step when a kind cluster with the name `podvm` is there already, so do not start it beside a cluster of this guide. A CI lane of the NVKE repository runs that script on amd64, and it passed there on 2026-11-29 in 36 minutes and 25 seconds. Since 2026-11-30 the script also runs 16 specs of the shared end to end suite of the repository after the scenarios, on a cluster of its own, and the lane passed with them four times in a row, in 45 minutes and 56 seconds to 50 minutes and 22 seconds for the script. On 2026-12-01 the lane has five legs in the tree of [pull request 2518](https://github.com/dsx-ai-factory/nvke/pull/2518), each with its own specs of the shared suite, and the deploy path of that tree turns OIDC on. This branch has the lane in its form of 2026-11-30, with one leg and with OIDC off.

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
- Docker 28 or newer with `buildx`. A container must reach the internet. The user of the run must be able to call `docker` with no `sudo`. On Ubuntu 24.04 the packages `docker.io` and `docker-buildx` give the Docker of the image builds.
- `git`, `make`, a C compiler, `python3`, `curl`, `jq`, `tar` with `zstd`, Go 1.27, `kind`, `kubectl`, `helm`, `clusterctl`, and for the kernel build `yq`, `flex`, `bison`, `patch` and the headers of `libelf`. On Ubuntu 24.04 the packages `flex`, `bison` and `libelf-dev` give three of the tools of the kernel build. The package `yq` of Ubuntu 24.04 is another program than the one that the kernel build of Kata calls. Kata installs the `yq` of `github.com/mikefarah/yq` with its script `ci/install_yq.sh`, into `$GOPATH/bin`, which is `~/go/bin` by default. Put that folder on the search path.
- The NVKE tree pins the versions that it is tested with: `kind`, `kubectl`, `helm` and Cluster API (for `clusterctl`) in `make/tool-versions.mk`, and Go in `go.work`. The first run used these versions.
- No account and no secret. Each input is public.

One way to get Go, `kind`, `kubectl`, `clusterctl` and `helm` at the versions of the pins, on amd64:

```bash
curl -fsSL -o go.tgz https://go.dev/dl/go1.27.4.linux-amd64.tar.gz
tar -C <folder> -xzf go.tgz
curl -fsSL -o kind https://kind.sigs.k8s.io/dl/v0.32.0/kind-linux-amd64
curl -fsSL -o kubectl https://dl.k8s.io/release/v1.36.0/bin/linux/amd64/kubectl
curl -fsSL -o clusterctl https://github.com/kubernetes-sigs/cluster-api/releases/download/v1.13.6/clusterctl-linux-amd64
curl -fsSL -o helm.tgz https://get.helm.sh/helm-v4.2.4-linux-amd64.tar.gz
```

`<folder>` is a folder of your choice, and Go is then in `<folder>/go`. Make `kind`, `kubectl` and `clusterctl` runnable, take `helm` out of `helm.tgz`, and put the four programs and `<folder>/go/bin` on the search path. `make/tool-versions.mk` of the NVKE tree has the SHA-256 of `kind`, `kubectl` and `clusterctl` for both architectures. go.dev and get.helm.sh have the checksums of their files. If a pin moved, take its version in the place of the one of this block.

On arm64 write `arm64` in the place of `amd64` in each line. The line of Go ran in that form on arm64. The four other lines did not run in that form. A run on arm64 took the same versions for arm64 from the release pages.

The commands of this guide write to these places outside the two trees:

- `~/podvm-try`, the two trees and the files of the scenarios.
- `~/kata-kernel`, the build of the guest kernel.
- `~/.local/state/podvm-kind`, the guest kernel, the guest image and the files of `up.sh`.
- `/tmp/kata-out`, the output of the guest image build.
- `~/.kube/config`, where `kind` adds the context `kind-podvm`.
- `~/.config/nvkectl/config.yaml`, where `nvkectl` adds the site `podvm`.

The commands are written for a machine where this guide did not run before. If an earlier run left one of these folders, remove it first. The two files can hold the contexts and the sites of other clusters, so they stay. The README of the tree clones the Kata tree to `~/kata-containers`. This guide has it in `~/podvm-try`, from step 2.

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

- **See.** The device, a Docker version of 28 or more, a `buildx` version, and the last line, after a note of `wget` that it does not check TLS certificates.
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
- From this step on `kh get pv` prints 13 volumes under one header line: the twelve volumes of the class `podvm-block`, and one volume of the class `standard`, which the SPIRE server of the host cluster holds.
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
- **If not.** Look at the port forward of the README, section 7. It must still run, and `API_PORT` must be its local port. The port forward is a background job of the shell that started it, and "Clean up" says how to stop it.
- `nvkectl` gets its own token. `curl` needs `$TOKEN`. A token lasts one hour, so make a new one when a call answers `401`.

## Part 2, scenarios

Run them on one cluster, in the order of this guide, from 1 to 10. Scenario 9 comes last before the delete, because NVKE keeps a mark on a kind worker that was full for 3 hours after it, and a later rollout of the control plane can have more waits in that time. Scenarios 4 to 7 each replace control plane nodes, so they come before it. Each one names its pass rule. The numbers are those of the scenarios page of the repository, `controller/hack/podvm-kind/SCENARIOS.md`, which the NVKE branch of this guide has since 2026-11-29. Run reports from before 2026-11-29 01:30 use 8 for the upgrade, 9 for the workers and 7 for the full failure domain.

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

`nodes` lists each node of the cluster with its ID. `template` prints a patch with the machine template for one node image. The values of the patch are those of `cli/examples/podvm-cluster.yaml`, so only the image changes. `load` puts an image into the kind nodes.

The scenarios pull three images that Part 1 does not. They are `registry.k8s.io/e2e-test-images/agnhost:2.47` in scenario 2, `kindest/node:v1.37.0` in scenario 7 and `registry.k8s.io/pause:3.10` in scenario 9.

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

Wait for the status `Provisioned` before the last two commands. The status comes when the first control plane node is up. The other nodes join after that, so run the last command again until it shows four nodes.

- **Pass.** The Service `podvm-example-control-plane` has the external address `172.28.255.220`. Three pods run, each on another kind worker. The cluster has the status `Provisioned`. `kc get nodes` shows three control plane nodes and one worker, each Ready. No other step by hand is necessary.
- **Time.** In the first run the Service had its address after 11 s, the status `Provisioned` came after 3 min 29 s, and the last of the four nodes was Ready after 5 min 37 s. Two more clusters in the same run took 12 s, 3 min 21 s and 5 min 12 s, and 11 s, 3 min 26 s and 6 min 7 s.
- **If not.** `kh get podvmmachines --all-namespaces -o custom-columns='NAME:.metadata.name,POD:.status.podName,REASON:.status.conditions[?(@.type=="Ready")].reason'` shows the reason of the provider for each machine. For a pod that stays Pending, run `kh -n podvm-clusters describe pod <name>`. For a node that does not join, read `kh -n nvke-controller logs deployment/nvke-controller`.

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

- **Pass.** With four nodes, 16 lines for the pods and 4 lines for the Service, each with `ok`. The Service lines also prove the name service.
- **If not.** Lines that fail only between a control plane node and the worker mean that the tunnels of the pod network do not work between the two.

### Scenario 3, a lost pod comes back

**Ran in the first run of 2026-11-28.** The delete returned after 22 s. The new pod was ready and its node Ready 61 s after the delete.

```bash
kh -n podvm-clusters get pods -o wide
POD=$(kh -n podvm-clusters get pods -o name | head -n 1)
kh -n podvm-clusters delete $POD
kh -n podvm-clusters get pods -o wide --watch
```

The last command runs until Ctrl-C.

- **Pass.** A new pod comes with the same name, on the same kind worker. Its node is Ready again in `kc get nodes -o wide`, with the same name and the same address. No request to NVKE is necessary.
- **If not.** The command with `custom-columns` of the "If not" of scenario 1 shows the reason of the provider for each machine, and `kh -n podvm-clusters describe pod <name>` names the fault of a pod that stays Pending. The provider README, section "A lost pod and a reboot", says what the provider does.

### Scenario 4, replace a control plane node

**Ran in the first run of 2026-11-28.** `nvkectl` has no node command, so the delete is a direct call of the API. The oldest control plane node is the first line of `kc get nodes --sort-by=.metadata.creationTimestamp`, and `nodes` has its ID.

```bash
nvkectl patch cluster podvm-example --patch 'controlPlaneConfig: {desiredCount: 4}'
nodes                                        # wait for four control plane nodes with True
curl -X DELETE -H "Authorization: Bearer $TOKEN" "$API/api/nodes/<ID of the oldest control plane node>"
nodes                                        # wait: the old node is gone, a new one has True
nvkectl patch cluster podvm-example --patch 'controlPlaneConfig: {desiredCount: 3}'
```

- **Pass.** After the `DELETE` a new control plane node joins, and NVKE does it alone. At the end `kc get nodes` shows three control plane nodes that are Ready. Some minutes later `kh get pv` shows no volume with the status `Released`.
- **Why 4 first.** NVKE refuses the delete of a control plane node while only three are joined. The `DELETE` call prints nothing, and NVKE answers 202.
- **If not.** For a node that does not join, read `kh -n nvke-controller logs deployment/nvke-controller`. The provider README, section "Replace one node", has the rules of this request.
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

- **Pass.** NVKE replaces the three control plane nodes one after the other. `kh -n podvm-clusters get pods -o jsonpath='{.items[*].spec.containers[0].image}'` shows the new tag three times. The loop prints no `FAIL`. The status of the cluster is `Provisioned` for about the first one to two and a half minutes after the patch, and `Recycling` from then to the end of the rollout.
- **If not.** The command with `custom-columns` of the "If not" of scenario 1 shows the reason of the provider for each machine.
- **Time.** In the first run the rollout took 10 min 30 s, and 620 of 620 calls had an answer. The status `Provisioned` lasted about 145 s after the patch in the pass on amd64 from the tested pair, and 79 s in the pass on arm64. In an earlier one-pass run on amd64 it lasted 94 s.
- The provider README, section "Roll to a new image", has the rules of this request.

### Scenario 6, turn etcd encryption on

**Ran in the first run of 2026-11-28, at the second try and on a cluster that was made again.** The first try did not pass: the fork of this guide had no version tag then. "Known obstacles" has what you see with no tag.

```bash
nvkectl patch cluster podvm-example --patch 'enableEtcdEncryption: true'
nvkectl get clusters podvm-example
nvkectl get clusters podvm-example -o yaml | grep etcdEncrypted
```

When the status is `Provisioned` again, roll the control plane with the patch of scenario 5 and the tag `podvm-node:local`. A control plane node must still join after encryption:

```bash
template podvm-node:local | nvkectl patch cluster podvm-example --patch-file -
```

To see that a new Secret is stored encrypted, read it from etcd after the rollout has ended:

```bash
kc create secret generic enc-check --from-literal=k=v
N=$(kc get nodes -l node-role.kubernetes.io/control-plane -o name | head -n 1 | sed 's#node/##')
kc -n kube-system exec etcd-$N -- etcdctl --endpoints=https://127.0.0.1:2379 \
  --cacert=/etc/kubernetes/pki/etcd/ca.crt --cert=/etc/kubernetes/pki/etcd/server.crt --key=/etc/kubernetes/pki/etcd/server.key \
  get /registry/secrets/default/enc-check --print-value-only | head -c 21; echo
```

- **Pass.** The status goes to `Updating` and back to `Provisioned`. Then `etcdEncrypted` is `true`, and each node is Ready. The rollout after it ends with three new control plane nodes. The last block prints `k8s:enc:secretbox:v1:`, and `kc get secret enc-check -o jsonpath='{.data.k}' | base64 -d` still prints `v`. This is the pass rule of the scenarios page of the tree.
- **If not.** If the status stays `Updating` for more than 10 minutes, search the log of the controller: `kh -n nvke-controller logs deployment/nvke-controller --since=5m | grep 'Activity error'` shows the reason. A line `node agent version "<commit>" on control-plane node <name> is older than required version 0.1.26` means that the tree had no version tag at the build of the base image. The status then goes to `UpdateFailed` after 30 minutes, and `etcdEncrypted` stays `false`. "Known obstacles" has that case.
- **Time.** In the first run the change took 6 min 58 s, and the rollout after it 10 min 26 s. The first run used another tag for the rollout, because its cluster was new and ran `podvm-node:local`. The loop of scenario 5 on the API had an answer to each call in both.

### Scenario 7, upgrade the Kubernetes version

**Ran in the first run of 2026-11-28, on a cluster that was made again.** It was the first upgrade with a node image for 1.37.0 from the public scripts.

A node runs only the version that its image carries. So build a second pair of images first. The first command of the block is the second command of step 5, with `CAPD_KINDEST_NODE_IMAGE=cwe-capd-kindest-node:v1.37.0` in place of its image name and with `CAPD_KINDEST_NODE_TAG=v1.37.0` added. The block has it in full, as the section "A second Kubernetes version" of `cluster-api-provider-podvm/node-image/README.md` has it, so it runs from a new shell too. The files of the first command of step 5 are still in `controller/.local/podvm-bundles`. If the loop of scenario 5 does not run any more, start it again in a second shell before the block.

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

- **Pass.** NVKE replaces each control plane node. `kc get nodes` shows `v1.37.0` on the three control plane nodes, and the cluster is `Provisioned`. The worker keeps its version. The loop of scenario 5 prints no `FAIL` during the upgrade. In three of four runs on amd64 it printed `FAIL` one or two times in 741 to 807 calls, each time when etcd was slow on the one disk of the machine. No run on arm64 had one. "Known obstacles" has that case. This is the pass rule of the scenarios page of the tree.
- **If not.** `kh -n nvke-controller logs deployment/nvke-controller --since=5m | grep 'Activity error'` shows the reason of a step that fails. The provider README, section "Change the Kubernetes version", has the rules of this request.
- **Time.** In the first run the two image builds took 44 s and 24 s, the load 2 min 3 s, and the upgrade 12 min 44 s. A second run, with the fix of the gate around the last upgrade step, took 13 min 5 s.
- The loop of scenario 5 on the API had 740 of 742 calls with an answer at the first run. Two calls failed within 6 s, when NVKE ran the last upgrade step on the newest node and its etcd started again. The node agent now takes the node out of the shared address for that step. The second run had 768 of 768 calls with an answer. In the run on amd64 of 2026-11-29 the upgrade passed, and 2 of its 807 calls failed, 4 s apart. Both went to a node that was not the node of the upgrade step, while the etcd member of that node was behind for about 15 s. The node of the upgrade step was out of the shared address 7 s before, so the gate did its work. The times fit the clean of the two volumes of a deleted node on the same kind worker, which share one disk with the etcd volume in this set up. No log line proves that cause. In the pass on amd64 from the tested pair 2 of 5,100 calls failed, both in the upgrade, 4 s apart. They are 2 of the 760 calls of the upgrade. The leader of etcd sat on the kind worker where the provisioner cleaned the two volumes of the node that had just left, and it wrote a line `slow fdatasync` with 2.2 s. In the pass on arm64 no call failed. In the run of the fresh reader on amd64 one of 741 calls failed, 20 s after an old node began to delete, while one etcd member logged `apply request took too long`. The run of the fresh reader on arm64 had no failed call. "Known obstacles" has it.
- A load of a second node image takes 14 to 16 GB of disk in the four kind nodes.

### Scenario 8, workers from the simulator

**Ran in the first run of 2026-11-28, on a cluster that was made again.** Each worker has one network.

```bash
ID=$(nvkectl get clusters podvm-example -o json | jq -r '.[0].id')
sed "s/^clusterID: .*/clusterID: $ID/" $NVKE/cli/examples/podvm-nico-mock-nodepool.yaml | nvkectl create nodepool -f -
nvkectl patch nodepool extra-workers --cluster podvm-example --patch 'desiredNodeCount: 2'
nodes                                        # wait for three workers with True
GONE=$(nodes | awk -F'\t' '$4 == "false" {print $1; exit}')
curl -X DELETE -H "Authorization: Bearer $TOKEN" "$API/api/nodes/$GONE"
nodes                                        # wait: that worker is gone, and three workers have True
WORKER=$(nodes | awk -F'\t' '$4 == "false" && $5 == "True" {print $2; exit}')
kc get node $WORKER -o jsonpath='{.status.nodeInfo.bootID}{"\n"}'
kc label node $WORKER nvke.nvidia.com/reboot=try-1
```

`GONE` is the ID of the first worker of the list, and `WORKER` is the name of the first worker of the list that is ready after the delete. A line of `nodes` has `false` in its fourth place for a worker. The commands of this block ran in the script of the CI lane, on linux/arm64 and on linux/amd64, on 2026-11-29. The passes of a reader before the lane of that day ran a form with two places to fill in by hand.

- **Pass, add.** The new workers join and are Ready. `docker ps` shows one container for each worker.
- **Pass, remove.** The `DELETE` call prints nothing, and NVKE answers 202. The worker leaves the cluster, and its container is gone. NVKE makes a new worker, because the pool still asks for its count.
- **Pass, reboot.** The Node is not Ready for a short time. Then it is Ready with another boot ID.
- **If not.** The log of the simulator is `~/.local/state/podvm-kind/nico-sim/nico-sim.log`.
- **Time.** In the first run 57 s for the two new workers, 73 s for a delete with a new worker, and 12 s for a reboot. The run made the reboot request for a worker that had joined some seconds before.
- A worker of the simulator runs the Kubernetes version of its image, v1.36.4, also after scenario 7, where `nvkectl get nodepools --cluster podvm-example` shows 1.37.0 for the new pool.
- A lower count of a pool removes no node. Only a node delete does.
- The README has the label command, in its section "9. Add workers". The label is the reboot request of NVKE.

### Scenario 9, a full failure domain

**Ran in the first run of 2026-11-28, two times.** The first time it ran before scenario 7. The second time it ran in this place and with these commands, on a cluster that was made again. In the lab a worker that was a pod took the place. Here a plain pod does. Those runs had an earlier rule: NVKE deleted the node that waited after about 16 minutes and made a new one. With the commit of the first lines NVKE moves the node, and the scenario passed in that form in both passes of the first paragraph.

Run this scenario last before the delete. After it NVKE keeps a mark on each kind worker that was full for 3 hours, and a later rollout of the control plane can have more waits in that time.

Each kind worker is one failure domain. It has two volume places, and a control plane node holds one. Check with `kh -n podvm-clusters get pods -o wide` that `podvm-worker` runs one control plane pod. If it runs none or two, take a kind worker that runs one, and write its name in the place of `podvm-worker` in the line with `nodeSelector`. Give the node image that the control plane runs a second name, take the second place of that kind worker with a plain pod, then roll the control plane to the second name:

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
kh get podvmmachines --all-namespaces \
  -o custom-columns='NAME:.metadata.name,POD:.status.podName,REASON:.status.conditions[?(@.type=="Ready")].reason'
```

The last command prints the reason of each machine. Run it again from time to time.

- **Pass.** One machine shows the reason `FailureDomainUnavailable`, and its pod stays Pending. About 10 minutes later NVKE moves the node. Its grace period is 10 minutes by default. The machine is the same one. Its reason goes to `WaitingForPod` and then to `WaitingForNodeAgent`, and `kh -n podvm-clusters get pods -o wide` shows its pod, with the same name, on another kind worker. The rollout then ends with three new nodes. This is the pass rule of the scenarios page of the tree, `controller/hack/podvm-kind/SCENARIOS.md`.
- **If not.** If no machine shows the reason, the pod `blocker` does not hold the second place. `kh -n podvm-clusters get pods -o wide` must show it as Running on that kind worker. The provider README, section "A pod with no place", says what the provider and NVKE do. A machine that keeps the reason for much longer than the grace period, or that NVKE deletes, shows an NVKE controller without the move. The README, section "What this folder needs from NVKE", says what the controller must have.
- **The wait can come up to three times.** A new node of the rollout can start on a kind worker whose old node has not left yet, and that kind worker is full then. Each wait ends with a move after the grace period. The limit of three is from the code of NVKE. So give the scenario up to 75 minutes. In four runs the wait came one to three times, and each move came about 10 minutes after its report. In the pass on amd64 the wait came two times, each move came 607 s after its report, and the rollout ended 1,872 s after the patch. In the pass on arm64 it came three times, each move came 606 s after its report, the third move went to a kind worker with a mark, and the rollout ended 2,334 s after the patch. The fresh reader on arm64 had one wait and 1,149 s, and the fresh reader on amd64 had three waits and 2,446 s. How often the wait comes depends on where the control plane nodes run at the start and on the order in which NVKE replaces the old nodes, and not on the architecture. NVKE reads that order from its database with no order rule, so a reader cannot choose the count with the place of the blocker.
- **The limits of the move.** While no kind worker has room, a node moves again and again, one move after each grace period, and only room on a kind worker ends it. A move keeps the Machine, so the node keeps its SPIRE join token. The NVKE controller makes that token for 1 hour by default, the chart value `spiffe.spire.joinTokenTTL`. A node that waits and moves for longer can start with a token that is no longer valid. Both limits are from the provider README of the tree, and no run showed them.
- **What the status says.** The status of the cluster does not show the wait or the move. In two runs `nvkectl get clusters podvm-example` showed `Provisioned` in the whole first wait and `Recycling` after the first new node joined. Neither the API nor `nvkectl` names a failure domain or a mark. So read the reason of each machine of the provider, as the last command of the block does.
- **What stays.** Where the nodes run at the end differs from run to run. After a run with two waits one kind worker ran two control plane nodes and one ran none. After two runs with three waits each kind worker ran one. NVKE keeps a mark on the kind worker that was full for 3 hours. By its code a new node does not start there in that time. A move takes a kind worker with a mark again only when no other is left, as the third move of a run with three waits did. So a rollout in that time can have more waits of one grace period.
- **After it.** `kh -n podvm-clusters delete pod/blocker pvc/blocker-var pvc/blocker-etcd`.
- **Time.** In the first run 42 minutes with two waits of 16 minutes the first time, and 26 minutes with one wait the second time. The loop of scenario 5 on the API had an answer to each call, 2419 and 1522. In the one-pass run on amd64 the rollout took 44 minutes with two waits of 16 minutes, and each of the 2526 calls had an answer. In the run on amd64 of 2026-11-29 the scenario did not pass: it took 71 minutes, with two waits of 16 minutes and a third wait that the run ended after 30 minutes. Those times are from the earlier rule. With the move, from the patch to three new nodes: 31 minutes on amd64 with two waits and 39 minutes on arm64 with three waits in the two passes, and 19 minutes on arm64 with one wait and 41 minutes on amd64 with three waits in the runs of the two fresh readers.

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

- **Pass.** No cluster, no pod, no claim, no Service and no provider object is left. The twelve volumes of the class `podvm-block` have the status `Available` again, with no step by hand. `kh get pv` prints 13 volumes under one header line, because the volume of the class `standard` of the SPIRE server stays. `docker ps` shows the four kind nodes, and the build container of `buildx` if an image build made one.
- **If not.** For a cluster that stays, read `kh -n nvke-controller logs deployment/nvke-controller`. For a volume that does not get the status `Available`, read the logs of the pods in the namespace `local-static-provisioner`.
- **Time.** In the first run the delete ran two times. A cluster with one worker was gone from `nvkectl` after 100 s, and the twelve volumes were `Available` after 121 s. A cluster with three workers, right after scenario 9, took 48 s and 59 s.

## Not possible from public interfaces yet

- **A forced certificate renewal.** `nvkectl` and the API have no call for it. The product page starts a Temporal workflow from inside the management cluster.
- **A rotation of the etcd encryption key.** The same. Only a Temporal workflow starts it.
- **A reboot through the API or `nvkectl`.** The product page says that it is not available yet. Scenario 8 uses the label.
- **A control plane that cannot open a connection to the workers.** That needs a proxy between the two. Only a prototype exists.

## Known obstacles

- **A firewall that drops forwarded packets from a Docker bridge.** Then no container reaches the internet. A kind node cannot install D-Bus or pull an image, a new node cannot pull, and the build containers of Kata cannot download. Step 1 shows it. The guide has no way around it.
- **A resolver that a container cannot reach.** Docker gives a container the name servers of the machine. If the name server of the machine answers only on a VPN interface, step 1 fails with `bad address`, also when the firewall is open. Give the Docker daemon a name server that a container reaches, with its `dns` setting.
- **A Docker with no `buildx`.** The controller image and the provider image need it. Install the `buildx` plugin of Docker. On Ubuntu 24.04 it is the package `docker-buildx`.
- **A proxy.** Docker, the kind nodes and the nodes of the new cluster each need the proxy settings. This guide does not set them.
- **A download from GitHub that fails.** Since 2026-11-30 GitHub answers some downloads of charts and release files with `618 jwt:expired`. The cause is not known. Step 7, "Bring the host cluster up", downloads the chart of MetalLB, and step 12, "Install the management plane", downloads the charts of SPIRE and Temporal. No run of this guide met it. In step 7 wait a minute and run the step of `up.sh` that failed again, and again if needed. Each step of `up.sh` can run again alone, as step 7 says. In step 12 wait a minute and run the command that failed again, and again if needed.
- **`kind load docker-image` fails.** With the containerd image store of Docker, kind cannot import an image that has one platform. `install-capnico.sh` uses `kind load` for the CAPNICo image. If it fails, the script prints `kind load failed` and loads the image `cluster-api-provider-nico:local` into each kind node by itself. No step by hand is necessary. This way of the script is new with the commit of the first lines. It ran one time, on arm64, in a test of the script of the CI lane, and not on amd64.
- **A clone with no version tag.** The build of step 5 names the node agent of the image with `git describe --tags --match 'v*'`. In a clone with no such tag the name is a commit, as `nvke-agent --version` in a node shows. NVKE needs a node agent of the version 0.1.26 or newer to turn etcd encryption on, and it cannot read a commit as a version. In scenario 6 the status of the cluster then stays `Updating` for 30 minutes and goes to `UpdateFailed`. `etcdEncrypted` stays `false`, no node changes, and the log of the controller has the line `node agent version "<commit>" on control-plane node <name> is older than required version 0.1.26` each minute. NVKE takes the next request after that. The other scenarios do not need the version. The fork of this guide has one version tag since 2026-11-28. A fork or a shallow clone with no tag still meets this. `git describe --tags --match 'v*'` in the tree shows if a tag is there.
- **The subnet `172.28.0.0/16` is in use.** `up.sh network` then fails. The subnet is a constant of `up.sh`, of `metallb.yaml` and of the example request.
- **A restart of the machine or of a kind node.** The bridge and the loop devices are gone then. Run `up.sh` again.
- **One disk under each volume.** A volume of this host cluster is a loop device over a file, and each file is on the one disk of the machine. In three of four runs on amd64 calls of the API of the cluster failed during the upgrade of scenario 7: two calls in each of two runs, and one call in one run. In the two runs with two calls the etcd member of a node that served the API was slow for about 12 s to 15 s, and the provisioner cleaned the volumes of a deleted node on the same kind worker at that time. The times fit. In the second of these runs that member wrote `slow fdatasync`, with 2.2 s for one sync. In the run with one call one etcd member logged `apply request took too long` at that time. No log line proves that the clean is the cause. No run on arm64 had a failed call during the upgrade. It is a limit of this kind host cluster, where each volume place is a file on the one disk of the machine.
- **On arm64 with ACPI, a start of a container right after its end can fail one time.** The message is `The file is already locked`. The kubelet starts the container again, and no step by hand is necessary. In the test with ACPI one of five starts failed that way, 68 ms after the end of the old container, and the next try passed 13 s later.
- **On arm64 with a device tree guest, a container with a block volume does not start again in the same pod.** This is the form of the earlier pair, [`b2b27e33`](https://github.com/dims/dsx-nvke/commit/b2b27e332fc5eddf84ddb8f484b098c9f9a00dc2) with [`f59366956`](https://github.com/dims/kata-containers/commit/f59366956ad9aab754b169c4b81337813bf50087). The two commits of the first lines boot the guest with ACPI, where the point above holds. A Cloud Hypervisor guest on arm64 that boots with a device tree does not give a disk back when its container ends. The next start of that container in the same pod then fails with `The file is already locked`, and the pod stays in `CrashLoopBackOff`. A check after the one-pass run on arm64 showed it with a plain pod: the container ran one time, and each of six restarts failed. No step and no scenario of this guide starts a container again in place. NVKE and the provider make a new pod, and a new pod gets its disks. If a pod of your run shows this error, delete the pod, as scenario 3 does for a control plane pod. On amd64 the same check passed at the end of the one-pass run: the container came back each of three times, with its block volume.

## Clean up

```bash
nvkectl delete cluster podvm-example        # if it still exists, and wait until it is gone
$NVKE/controller/hack/podvm-kind/down.sh
```

If scenario 10 ran before, the cluster is gone, and the first command answers `not found`. `down.sh` stops the simulator, deletes the kind cluster, detaches the loop devices, deletes their files and removes the network `podvm-nodenet`.

Stop the port forward of step 13 too. It is a background job of the shell of that step. There `jobs` shows its number, and `kill %<number>` stops it. From another shell, `pkill -f 'port-forward service/nvke-controller'` stops it.

What stays on the machine:

- The kernel modules `vhost_vsock`, `vhost_net` and `openvswitch`, and the inotify limit, until the next restart.
- The Docker network `kind`, and each image that you built or pulled.
- Image names that no command of this guide has. `docker-build-local` also gives the controller image the names `$(IMG_NAME):<commit>` and `$(IMG_NAME):<version>`, with the `IMG_NAME` of `controller/Makefile`. The guest image build of Kata makes the images `build-kata-deploy`, `image-builder-osbuilder` and `ubuntu-rootfs-osbuilder`.
- The build cache of Docker, the build container of `buildx` with its volume, the cache of Helm, and the module cache and the build cache of Go.
- The folders `~/kata-kernel`, `~/.local/state/podvm-kind` and `/tmp/kata-out`.
- The folder `$TRY`, with the two trees and the files of the scenarios. In the NVKE tree, the folder `controller/.local` and the file `podvm.kubeconfig`.
- The site `podvm` in the settings of `nvkectl`, and its token cache.
