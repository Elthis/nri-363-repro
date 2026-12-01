# containerd/nri#363 reproducer

GitHub Actions workflow. Each job creates a single-node kubeadm v1.37 cluster
with one runtime:

| Job | Runtime | NRI plugins built from |
|---|---|---|
| `crio-release` | CRI-O v1.37.4 (static bundle, default config) | containerd/nri v0.12.5 |
| `crio-klihub` | klihub/cri-o `devel/nri-linux-namespace-info` | klihub/nri `devel/linux-namespace-info` |
| `containerd-release` | containerd v2.3.4 (release tarball) | containerd/nri v0.12.5 |
| `containerd-klihub` | klihub/containerd `devel/nri-linux-namespace-info` | klihub/nri `devel/linux-namespace-info` |

Each job then:

1. runs NRI plugins on the host:
   - `netns-probe` (this repo): in `CreateContainer`, prints for the pod and the
     container the `network` entry of `Linux.Namespaces` (and whether its path
     is the host netns), the proposed `Linux.EffectiveNamespaces` entry, and
     `IsHostNetwork()`
   - `nri-logger`: full dump of the same event
2. creates a `hostNetwork: true` pod (`hostnet`) and a control pod (`podnet`)
3. injector case: runs the `network-device-injector` sample plugin and creates
   two annotated pods:
   - `netdev-hostnet` (`hostNetwork: true`, asks for host `dummy0` as `eth33`).
     The plugin should refuse it. With NRI v0.12.5 the plugin treats only an
     empty netns path as host network, so on CRI-O it does not refuse the pod
     and renames `dummy0` to `eth33` on the host itself.
   - `netdev-podnet` (`hostNetwork: false`, asks for `dummy1` as `eth34`):
     control, `dummy1` moves into the pod netns.

The run page shows a summary of all jobs. The "Result" steps have the details,
and full logs are in the `logs-<job>` artifacts.
