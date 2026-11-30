// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package controllers

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	infrav1 "github.com/dsx-ai-factory/nvke/cluster-api-provider-podvm/api/v1alpha1"
)

func getClaim(t *testing.T, k8sClient client.Client, name string) *corev1.PersistentVolumeClaim {
	t.Helper()
	claim := &corev1.PersistentVolumeClaim{}
	objectInPodNamespace(t, k8sClient, claim, name)
	return claim
}

// claimRecord returns the record that names the two volume claims as the API
// server holds them now.
func claimRecord(t *testing.T, k8sClient client.Client) *infrav1.PodVMVolumeClaimsStatus {
	t.Helper()
	return &infrav1.PodVMVolumeClaimsStatus{
		VarUID:  getClaim(t, k8sClient, varClaimName(testMachineName)).UID,
		EtcdUID: getClaim(t, k8sClient, etcdClaimName(testMachineName)).UID,
	}
}

// forgetClaimRecord takes the record of the volume claims from the machine.
// The machine is then a machine that was made before the provider kept the
// record.
func forgetClaimRecord(t *testing.T, k8sClient client.Client) {
	t.Helper()
	machine := getInfraMachine(t, k8sClient, testMachineName)
	machine.Status.VolumeClaims = nil
	require.NoError(t, k8sClient.Status().Update(context.Background(), machine))
}

// A guest can write to a volume claim only from the start of a pod that mounts
// it. So the record of the two claims is in the API server before the create
// call of the first pod. A machine with no record then has no state on a
// claim, and a machine with the record can have some.
func TestMachineReconcilerRecordsTheVolumeClaimsBeforeItMakesThePod(t *testing.T) {
	k8sClient := newFakeClient(t, machineObjects(newInfraMachine(testMachineName))...)

	// atPodCreate is the record of the API server at the create call of the
	// pod.
	var atPodCreate *infrav1.PodVMVolumeClaimsStatus
	podCreates := 0
	observing := &createAnswerClient{Client: k8sClient, answer: func(obj client.Object) error {
		if _, isPod := obj.(*corev1.Pod); isPod {
			podCreates++
			atPodCreate = getInfraMachine(t, k8sClient, testMachineName).Status.VolumeClaims
		}
		return nil
	}}
	reconciler := NewMachineReconciler(observing, k8sClient, slog.New(slog.DiscardHandler))

	reconcileMachine(t, reconciler, testMachineName)

	require.Equal(t, 1, podCreates)
	want := claimRecord(t, k8sClient)
	require.NotEmpty(t, want.VarUID)
	require.NotEmpty(t, want.EtcdUID)
	require.NotEqual(t, want.VarUID, want.EtcdUID)
	require.Equal(t, want, atPodCreate)
	require.Equal(t, want, getInfraMachine(t, k8sClient, testMachineName).Status.VolumeClaims)

	// The record is written one time. The next run makes no pod and leaves
	// the record as it is.
	reconcileMachine(t, reconciler, testMachineName)
	require.Equal(t, 1, podCreates)
	require.Equal(t, want, getInfraMachine(t, k8sClient, testMachineName).Status.VolumeClaims)
}

// A pod of a machine with no record would let a guest write to claims that
// the provider still takes for empty. So a write of the record that fails
// ends the run, and the provider makes no pod.
func TestMachineReconcilerMakesNoPodWhenTheRecordOfTheClaimsFails(t *testing.T) {
	k8sClient := newFakeClient(t, machineObjects(newAllocatedInfraMachine(testMachineName, testFirstAddress))...)
	failing := &rejectingClient{Client: k8sClient, statusPatchErr: apierrors.NewInternalError(errors.New("etcd is not ready"))}
	reconciler := NewMachineReconciler(failing, k8sClient, slog.New(slog.DiscardHandler))

	_, err := reconciler.Reconcile(context.Background(), machineRequest(testMachineName))

	require.ErrorContains(t, err, "failed to update the status of PodVMMachine")
	requireGone(t, k8sClient, &corev1.Pod{}, testMachineName)
	require.Nil(t, getInfraMachine(t, k8sClient, testMachineName).Status.VolumeClaims)
	markKept(t, k8sClient, &corev1.PersistentVolumeClaim{}, varClaimName(testMachineName))
	markKept(t, k8sClient, &corev1.PersistentVolumeClaim{}, etcdClaimName(testMachineName))

	// The API server takes the write. The next run records the claims that
	// exist and makes the pod.
	failing.statusPatchErr = nil
	reconcileMachine(t, reconciler, testMachineName)

	require.Equal(t, testMachineName, getPod(t, k8sClient, testMachineName).Name)
	requireKept(t, k8sClient, &corev1.PersistentVolumeClaim{}, varClaimName(testMachineName))
	requireKept(t, k8sClient, &corev1.PersistentVolumeClaim{}, etcdClaimName(testMachineName))
	require.Equal(t, claimRecord(t, k8sClient), getInfraMachine(t, k8sClient, testMachineName).Status.VolumeClaims)
}

// A machine that was made before the provider kept the record has a pod and
// no record. It gets the record when both of its claims exist and carry its
// owner labels.
func TestMachineReconcilerRecordsTheClaimsOfAMachineWithAPodAndNoRecord(t *testing.T) {
	tests := []struct {
		name string
		// provisioned takes the machine to the state in which its node agent
		// answers. Otherwise its pod waits.
		provisioned bool
		// change changes a claim before the run.
		change     func(t *testing.T, k8sClient client.Client)
		wantRecord bool
	}{
		{name: "a provisioned machine with both claims", provisioned: true, wantRecord: true},
		{name: "a machine whose pod waits, with both claims", wantRecord: true},
		{
			name:        "a claim is gone",
			provisioned: true,
			change: func(t *testing.T, k8sClient client.Client) {
				require.NoError(t, k8sClient.Delete(context.Background(), getClaim(t, k8sClient, etcdClaimName(testMachineName))))
			},
		},
		{
			name:        "a claim belongs to something else",
			provisioned: true,
			change: func(t *testing.T, k8sClient client.Client) {
				claim := getClaim(t, k8sClient, varClaimName(testMachineName))
				claim.Labels = map[string]string{infrav1.OwnerUIDLabel: "uid-of-another-machine"}
				require.NoError(t, k8sClient.Update(context.Background(), claim))
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			reconciler, k8sClient := newMachineReconcilerForTest(t, machineObjects(newInfraMachine(testMachineName))...)
			reconcileMachine(t, reconciler, testMachineName)
			if test.provisioned {
				startNodeAgent(t, k8sClient, testMachineName)
				reconcileMachine(t, reconciler, testMachineName)
			}
			forgetClaimRecord(t, k8sClient)
			if test.change != nil {
				test.change(t, k8sClient)
			}
			markKept(t, k8sClient, &corev1.Pod{}, testMachineName)

			reconcileMachine(t, reconciler, testMachineName)

			machine := getInfraMachine(t, k8sClient, testMachineName)
			if test.wantRecord {
				require.Equal(t, claimRecord(t, k8sClient), machine.Status.VolumeClaims)
			} else {
				require.Nil(t, machine.Status.VolumeClaims)
			}
			// The pod stays, and the report of the machine is the one of its
			// pod.
			requireKept(t, k8sClient, &corev1.Pod{}, testMachineName)
			if test.provisioned {
				requireReadyCondition(t, machine.Status.Conditions, metav1.ConditionTrue, infrav1.PodRunningReason)
			} else {
				requireReadyCondition(t, machine.Status.Conditions, metav1.ConditionFalse, infrav1.WaitingForPodReason)
			}
		})
	}
}

// The cache can lag behind the record. A machine that has a pod and shows no
// record in the cache can have the record in the API server, and the provider
// does not write it a second time from the claims that exist then.
func TestMachineReconcilerDoesNotRecordTheClaimsAgainWithAStaleCache(t *testing.T) {
	reconciler, cached := newMachineReconcilerForTest(t, machineObjects(newInfraMachine(testMachineName))...)
	reconcileUntilNodeAgentAnswers(t, reconciler, cached, testMachineName)

	// What the API server holds: the machine with its record, and both claims.
	recordedMachine := getInfraMachine(t, cached, testMachineName)
	recordedMachine.ResourceVersion = ""
	varClaim := getClaim(t, cached, varClaimName(testMachineName))
	varClaim.ResourceVersion = ""
	etcdClaim := getClaim(t, cached, etcdClaimName(testMachineName))
	etcdClaim.ResourceVersion = ""
	reconciler.apiReader = newFakeClient(t, recordedMachine, varClaim, etcdClaim)
	forgetClaimRecord(t, cached)

	reconcileMachine(t, reconciler, testMachineName)

	require.Nil(t, getInfraMachine(t, cached, testMachineName).Status.VolumeClaims)
}
