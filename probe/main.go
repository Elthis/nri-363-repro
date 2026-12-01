// netns-probe is a minimal NRI plugin. On CreateContainer it prints what the
// runtime reports about the network namespace of the pod sandbox and the
// container:
//   - Linux.Namespaces: the OCI spec entry, and whether its path is the host netns
//   - Linux.EffectiveNamespaces and IsHostNetwork(): the fields proposed in
//     containerd/nri#363 (klihub/nri devel/linux-namespace-info)
package main

import (
	"context"
	"fmt"
	"os"
	"syscall"

	"github.com/containerd/nri/pkg/api"
	"github.com/containerd/nri/pkg/stub"
)

const watchedNamespace = "nri-363"

type plugin struct{}

func (p *plugin) CreateContainer(_ context.Context, pod *api.PodSandbox, ctr *api.Container) (*api.ContainerAdjustment, []*api.ContainerUpdate, error) {
	if pod.GetNamespace() != watchedNamespace {
		return nil, nil, nil
	}
	podHost, podReported := pod.IsHostNetwork()
	ctrHost, ctrReported := ctr.IsHostNetwork()

	fmt.Printf("CreateContainer pod=%s container=%s\n", pod.GetName(), ctr.GetName())
	fmt.Printf("  PodSandbox.Linux.Namespaces[network]:          %s\n", describe(pod.GetLinux().GetNamespaces()))
	fmt.Printf("  PodSandbox.Linux.EffectiveNamespaces[network]: %s\n", describeInfo(pod.GetEffectiveNamespace(api.NamespaceTypeNetwork)))
	fmt.Printf("  PodSandbox.IsHostNetwork():                    host=%v reported=%v\n", podHost, podReported)
	fmt.Printf("  Container.Linux.Namespaces[network]:           %s\n", describe(ctr.GetLinux().GetNamespaces()))
	fmt.Printf("  Container.Linux.EffectiveNamespaces[network]:  %s\n", describeInfo(ctr.GetEffectiveNamespace(api.NamespaceTypeNetwork)))
	fmt.Printf("  Container.IsHostNetwork():                     host=%v reported=%v\n", ctrHost, ctrReported)
	return nil, nil, nil
}

func describe(namespaces []*api.LinuxNamespace) string {
	ns := api.FindNamespace(namespaces, api.NamespaceTypeNetwork)
	switch {
	case ns == nil:
		return "absent"
	case ns.GetPath() == "":
		return `present, path=""`
	default:
		return fmt.Sprintf("present, path=%s (host netns: %s)", ns.GetPath(), isHostNetns(ns.GetPath()))
	}
}

func describeInfo(info *api.LinuxNamespaceInfo) string {
	if info == nil {
		return "absent (not reported)"
	}
	s := fmt.Sprintf("mode=%s path=%q", info.GetMode(), info.GetPath())
	if info.GetPath() != "" {
		s += fmt.Sprintf(" (host netns: %s)", isHostNetns(info.GetPath()))
	}
	return s
}

func isHostNetns(path string) string {
	var host, other syscall.Stat_t
	if err := syscall.Stat("/proc/1/ns/net", &host); err != nil {
		return err.Error()
	}
	if err := syscall.Stat(path, &other); err != nil {
		return err.Error()
	}
	return fmt.Sprint(host.Dev == other.Dev && host.Ino == other.Ino)
}

func main() {
	s, err := stub.New(&plugin{}, stub.WithPluginName("netns-probe"), stub.WithPluginIdx("10"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := s.Run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
