# containerd/nri#363 reproducer

GitHub Actions workflow that:

1. installs CRI-O v1.37.4 (static bundle, default config, NRI enabled by default)
2. creates a single-node kubeadm v1.37 cluster
3. runs two NRI plugins on the host:
   - `netns-probe` (this repo): prints the `network` namespace entry for the
     pod sandbox and the container in `CreateContainer`, and whether the path
     is the host netns
   - `nri-logger` from containerd/nri v0.12.5: full dump of the same event
4. creates a `hostNetwork: true` pod and a `hostNetwork: false` pod

See the "Result" steps in the workflow run. Full logs are in the `logs` artifact.
