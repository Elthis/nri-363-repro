// netns-probe is a minimal NRI plugin. On CreateContainer it prints the
// network namespace entries NRI reports for the pod sandbox and the
// container, and whether a reported path resolves to the host netns.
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
	fmt.Printf("CreateContainer pod=%s container=%s\n", pod.GetName(), ctr.GetName())
	fmt.Printf("  PodSandbox.Linux.Namespaces[network]: %s\n", describe(pod.GetLinux().GetNamespaces()))
	fmt.Printf("  Container.Linux.Namespaces[network]:  %s\n", describe(ctr.GetLinux().GetNamespaces()))
	return nil, nil, nil
}

func describe(namespaces []*api.LinuxNamespace) string {
	for _, ns := range namespaces {
		if ns.GetType() != "network" {
			continue
		}
		if ns.GetPath() == "" {
			return `present, path=""`
		}
		return fmt.Sprintf("present, path=%s (host netns: %s)", ns.GetPath(), isHostNetns(ns.GetPath()))
	}
	return "absent"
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
