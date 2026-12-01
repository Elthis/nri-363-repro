#!/usr/bin/env bash
# Warn when a plugin could not tell host network correctly.
# Reads netns-probe.log and the host interfaces. Prints GitHub warning
# annotations and adds them to the job summary. Never fails the job.
set -uo pipefail

job=$1
warnings=0

warn() {
	echo "::warning title=$job::$*"
	echo "- :warning: $*" >>"${GITHUB_STEP_SUMMARY:-/dev/null}"
	warnings=$((warnings + 1))
}

# probe_line POD FIELD: the value printed by netns-probe for that pod and field
probe_line() {
	grep -A6 "^CreateContainer pod=$1 " netns-probe.log | grep -F "$2" | head -1 | sed 's/^[^:]*: *//'
}

check_pod() {
	local pod=$1 expected=$2 who line host reported spec guess

	if ! grep -q "^CreateContainer pod=$pod " netns-probe.log; then
		warn "$pod: no CreateContainer event seen by netns-probe"
		return
	fi

	for who in PodSandbox Container; do
		line=$(probe_line "$pod" "$who.IsHostNetwork():")
		host=$(sed -n 's/.*host=\([a-z]*\).*/\1/p' <<<"$line")
		reported=$(sed -n 's/.*reported=\([a-z]*\).*/\1/p' <<<"$line")
		if [ "$reported" != true ]; then
			warn "$pod: $who.IsHostNetwork() not reported by the runtime, plugins can only guess"
		elif [ "$host" != "$expected" ]; then
			warn "$pod: $who.IsHostNetwork() says host=$host, expected $expected"
		fi
	done

	# Without a reported mode, a plugin can only guess from Linux.Namespaces
	# (empty path = host network), like the network-device-injector does.
	if grep -q "reported=true" <<<"$(probe_line "$pod" "PodSandbox.IsHostNetwork():")"; then
		return
	fi
	spec=$(probe_line "$pod" "PodSandbox.Linux.Namespaces[network]:")
	case $spec in
	absent* | 'present, path=""'*) guess=true ;;
	*) guess=false ;;
	esac
	if [ "$guess" != "$expected" ]; then
		warn "$pod: guessing from PodSandbox.Linux.Namespaces (empty path = host) gives hostNetwork=$guess, expected $expected ($spec)"
	fi
}

check_pod hostnet true
check_pod podnet false

# Injector case: the plugin must refuse netdev-hostnet and leave the host alone.
if ip link show eth33 >/dev/null 2>&1 || ! ip link show dummy0 >/dev/null 2>&1; then
	warn "network-device-injector changed the host network: dummy0 was renamed to eth33 in the host netns"
fi
phase=$(kubectl get pod netdev-hostnet -n nri-363 -o jsonpath='{.status.phase}' 2>/dev/null)
if [ "$phase" = Running ]; then
	warn "network-device-injector did not refuse the hostNetwork pod netdev-hostnet"
fi

if [ "$warnings" = 0 ]; then
	echo "host network detected correctly"
	echo "- :white_check_mark: host network detected correctly" >>"${GITHUB_STEP_SUMMARY:-/dev/null}"
fi
