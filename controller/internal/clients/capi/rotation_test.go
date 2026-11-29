// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package capi

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	nicov1 "github.com/dsx-ai-factory/cluster-api-provider-nico/api/v1alpha1"

	"github.com/dsx-ai-factory/nvke/controller/internal/clients/shared"
	"github.com/dsx-ai-factory/nvke/controller/internal/db"
)

// Every infrastructure kind reaches deps.RotateFailureDomain. A NicoMachine is
// read as the nico client reads it, so the Machine's own condition does not
// count for it. Any other kind is read from the Machine.
func TestTryAdvanceStuckMachineRotatesEveryKind(t *testing.T) {
	t.Parallel()

	nicoMachine := clusterv1.ContractVersionedObjectReference{APIGroup: nicov1.GroupVersion.Group, Kind: "NicoMachine", Name: "cp-0"}
	dockerMachine := clusterv1.ContractVersionedObjectReference{APIGroup: "infrastructure.cluster.x-k8s.io", Kind: "DockerMachine", Name: "cp-0"}
	tests := []struct {
		name            string
		ref             clusterv1.ContractVersionedObjectReference
		reason          string
		wantUnavailable bool
	}{
		{name: "NicoMachine", ref: nicoMachine, reason: clusterv1.MachineInfrastructureNotReadyReason},
		{name: "NicoMachine is not read from the Machine", ref: nicoMachine, reason: "FailureDomainUnavailable"},
		{name: "DockerMachine", ref: dockerMachine, reason: clusterv1.MachineInfrastructureNotReadyReason},
		{name: "DockerMachine out of capacity", ref: dockerMachine, reason: "FailureDomainUnavailable", wantUnavailable: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			scheme := runtime.NewScheme()
			require.NoError(t, nicov1.AddToScheme(scheme))
			var calls []bool
			deps := shared.MachineAdvanceDeps{
				K8sClient: fake.NewClientBuilder().WithScheme(scheme).Build(),
				RotateFailureDomain: func(_ context.Context, _ db.Node, _ *clusterv1.Machine, unavailable bool) (bool, error) {
					calls = append(calls, unavailable)
					return unavailable, nil
				},
			}
			machine := stuckMachine(tt.ref, tt.reason)

			moved, err := (&Client{}).TryAdvanceStuckMachine(context.Background(), deps, db.Node{}, db.NodeSet{}, db.NodePool{}, machine)
			require.NoError(t, err)
			assert.Equal(t, []bool{tt.wantUnavailable}, calls)
			assert.Equal(t, tt.wantUnavailable, moved)
		})
	}
}

// A caller that sets no deps.RotateFailureDomain turns the move off.
func TestTryAdvanceStuckMachineWithoutRotateFailureDomain(t *testing.T) {
	t.Parallel()

	dockerMachine := clusterv1.ContractVersionedObjectReference{APIGroup: "infrastructure.cluster.x-k8s.io", Kind: "DockerMachine", Name: "cp-0"}
	machine := stuckMachine(dockerMachine, "FailureDomainUnavailable")

	moved, err := (&Client{}).TryAdvanceStuckMachine(context.Background(), shared.MachineAdvanceDeps{}, db.Node{}, db.NodeSet{}, db.NodePool{}, machine)
	require.NoError(t, err)
	assert.False(t, moved)
}

// stuckMachine returns a Machine in the failure domain "fd-a" whose
// infrastructure machine is not ready for reason.
func stuckMachine(ref clusterv1.ContractVersionedObjectReference, reason string) *clusterv1.Machine {
	return &clusterv1.Machine{
		Spec: clusterv1.MachineSpec{FailureDomain: "fd-a", InfrastructureRef: ref},
		Status: clusterv1.MachineStatus{Conditions: []metav1.Condition{{
			Type:    clusterv1.MachineInfrastructureReadyCondition,
			Status:  metav1.ConditionFalse,
			Reason:  reason,
			Message: unavailableMessage,
		}}},
	}
}
