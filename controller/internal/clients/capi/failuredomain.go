// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package capi

import (
	"fmt"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"
	capiconditions "sigs.k8s.io/cluster-api/util/conditions"
)

const (
	// failureDomainUnavailableReason is the reason a template-backed
	// infrastructure provider sets on its infrastructure machine's Ready
	// condition when the failure domain the Machine requests has no capacity for
	// the machine. CAPNICo uses the same text on its own condition.
	failureDomainUnavailableReason = "FailureDomainUnavailable"
)

// isFailureDomainUnavailable reports whether the infrastructure provider reports
// the failure domain machine requests now out of capacity.
//
// This is the contract for a template-backed provider. While
// Machine.spec.failureDomain has no capacity for the machine, the provider sets
// the Ready condition of its infrastructure machine to status False with reason
// FailureDomainUnavailable and a message that starts with `failure domain "<name>":`.
//
// The condition is read from the Machine, not from the infrastructure machine.
// Cluster API mirrors the infrastructure machine's Ready condition into the
// Machine's InfrastructureReady condition and keeps the status, reason and
// message as the provider wrote them. Reading the mirror needs no API version
// for the provider's kind and no API call.
func isFailureDomainUnavailable(machine *clusterv1.Machine) bool {
	infrastructureReady := capiconditions.Get(machine, clusterv1.MachineInfrastructureReadyCondition)
	if machine.Spec.FailureDomain == "" || infrastructureReady == nil {
		return false
	}

	// Don't act on a stale report. Let Cluster API catch up with the Machine first.
	if infrastructureReady.ObservedGeneration != 0 && infrastructureReady.ObservedGeneration < machine.Generation {
		return false
	}

	return infrastructureReady.Status == metav1.ConditionFalse &&
		infrastructureReady.Reason == failureDomainUnavailableReason &&
		// Cluster API stamps the mirror with the Machine's generation, so after a move
		// the provider's report on the previous domain can look current; check the
		// domain in the message instead.
		strings.HasPrefix(infrastructureReady.Message, fmt.Sprintf("failure domain %q:", machine.Spec.FailureDomain))
}
