// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package capi

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"
	capiconditions "sigs.k8s.io/cluster-api/util/conditions"
)

// unavailableMessage is a provider's report on the failure domain "fd-a". The
// text after the colon is free; it becomes the pending message of the node.
const unavailableMessage = `failure domain "fd-a": no host has room for the machine`

func TestIsFailureDomainUnavailable(t *testing.T) {
	t.Parallel()

	condition := func(conditionType string, status metav1.ConditionStatus, reason, message string, observedGeneration int64) metav1.Condition {
		return metav1.Condition{
			Type:               conditionType,
			Status:             status,
			Reason:             reason,
			Message:            message,
			ObservedGeneration: observedGeneration,
		}
	}
	infrastructureReady := func(status metav1.ConditionStatus, reason, message string, observedGeneration int64) metav1.Condition {
		return condition(clusterv1.MachineInfrastructureReadyCondition, status, reason, message, observedGeneration)
	}

	tests := []struct {
		name          string
		failureDomain string
		conditions    []metav1.Condition
		want          bool
	}{
		{
			name:          "domain out of capacity",
			failureDomain: "fd-a",
			conditions:    []metav1.Condition{infrastructureReady(metav1.ConditionFalse, "FailureDomainUnavailable", unavailableMessage, 2)},
			want:          true,
		},
		{
			name:          "no observed generation",
			failureDomain: "fd-a",
			conditions:    []metav1.Condition{infrastructureReady(metav1.ConditionFalse, "FailureDomainUnavailable", unavailableMessage, 0)},
			want:          true,
		},
		{
			name:          "not ready for another reason",
			failureDomain: "fd-a",
			conditions:    []metav1.Condition{infrastructureReady(metav1.ConditionFalse, clusterv1.MachineInfrastructureNotReadyReason, unavailableMessage, 2)},
		},
		{
			name:          "reason on a ready machine",
			failureDomain: "fd-a",
			conditions:    []metav1.Condition{infrastructureReady(metav1.ConditionTrue, "FailureDomainUnavailable", unavailableMessage, 2)},
		},
		{
			name:          "reason on another condition",
			failureDomain: "fd-a",
			conditions:    []metav1.Condition{condition(clusterv1.MachineReadyCondition, metav1.ConditionFalse, "FailureDomainUnavailable", unavailableMessage, 2)},
		},
		{
			name:          "stale report from before the current Machine spec",
			failureDomain: "fd-a",
			conditions:    []metav1.Condition{infrastructureReady(metav1.ConditionFalse, "FailureDomainUnavailable", unavailableMessage, 1)},
		},
		{
			name:          "report about the previous domain",
			failureDomain: "fd-b",
			conditions:    []metav1.Condition{infrastructureReady(metav1.ConditionFalse, "FailureDomainUnavailable", unavailableMessage, 2)},
		},
		{
			name:          "report about a domain whose name only starts the same",
			failureDomain: "fd",
			conditions:    []metav1.Condition{infrastructureReady(metav1.ConditionFalse, "FailureDomainUnavailable", unavailableMessage, 2)},
		},
		{
			name:          "domain not at the start of the message",
			failureDomain: "fd-a",
			conditions:    []metav1.Condition{infrastructureReady(metav1.ConditionFalse, "FailureDomainUnavailable", `no room in failure domain "fd-a": 3 hosts are full`, 2)},
		},
		{
			name:          "message without a domain",
			failureDomain: "fd-a",
			conditions:    []metav1.Condition{infrastructureReady(metav1.ConditionFalse, "FailureDomainUnavailable", "no host has room for the machine", 2)},
		},
		{
			name:       "Machine with no failure domain",
			conditions: []metav1.Condition{infrastructureReady(metav1.ConditionFalse, "FailureDomainUnavailable", `failure domain "": no host has room for the machine`, 2)},
		},
		{
			name:          "no condition yet",
			failureDomain: "fd-a",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			machine := &clusterv1.Machine{
				ObjectMeta: metav1.ObjectMeta{Generation: 2},
				Spec:       clusterv1.MachineSpec{FailureDomain: tt.failureDomain},
				Status:     clusterv1.MachineStatus{Conditions: tt.conditions},
			}

			assert.Equal(t, tt.want, isFailureDomainUnavailable(machine))
		})
	}
}

// Cluster API builds the Machine's InfrastructureReady condition from the
// infrastructure machine with these two calls. The test pins what
// isFailureDomainUnavailable relies on: the mirror keeps the provider's status,
// reason and message, and carries the Machine's generation in place of the
// infrastructure machine's. The table above builds the condition by hand, so it
// cannot see a change of the mirror.
func TestIsFailureDomainUnavailable_ReadsTheClusterAPIMirror(t *testing.T) {
	t.Parallel()

	infraMachine := &unstructured.Unstructured{Object: map[string]any{
		"metadata": map[string]any{"generation": int64(1)},
		"status": map[string]any{"conditions": []any{map[string]any{
			"type":               "Ready",
			"status":             "False",
			"reason":             "FailureDomainUnavailable",
			"message":            unavailableMessage,
			"observedGeneration": int64(1),
			"lastTransitionTime": "2026-11-27T05:33:41Z",
		}}},
	}}
	mirror := func(machine *clusterv1.Machine) {
		t.Helper()
		ready, err := capiconditions.NewMirrorConditionFromUnstructured(infraMachine, "Ready",
			capiconditions.TargetConditionType(clusterv1.MachineInfrastructureReadyCondition))
		require.NoError(t, err)
		capiconditions.Set(machine, *ready)
	}
	machine := &clusterv1.Machine{
		ObjectMeta: metav1.ObjectMeta{Generation: 3},
		Spec:       clusterv1.MachineSpec{FailureDomain: "fd-a"},
	}

	mirror(machine)
	assert.True(t, isFailureDomainUnavailable(machine))
	assert.Equal(t, unavailableMessage, capiconditions.Get(machine, clusterv1.MachineInfrastructureReadyCondition).Message)

	// After a move, Cluster API mirrors the provider's report on the previous
	// domain again before the provider has acted. The mirror gets the new
	// generation of the Machine, so only the message tells that it is old.
	machine.Spec.FailureDomain = "fd-b"
	machine.Generation = 4
	mirror(machine)
	assert.Equal(t, int64(4), capiconditions.Get(machine, clusterv1.MachineInfrastructureReadyCondition).ObservedGeneration)
	assert.False(t, isFailureDomainUnavailable(machine))
}
