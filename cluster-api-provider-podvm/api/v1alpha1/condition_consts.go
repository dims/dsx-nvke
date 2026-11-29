// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

const (
	// ReadyCondition is the condition type that the Cluster API contract reads
	// on an infrastructure object.
	ReadyCondition = "Ready"
)

// Reasons of the Ready condition of a PodVMCluster.
const (
	// ClusterSpecValidReason means the spec passed every check.
	ClusterSpecValidReason = "SpecValid"

	// PodNamespaceNotFoundReason means the namespace of spec.podNamespace does
	// not exist. The provider does not make it.
	PodNamespaceNotFoundReason = "PodNamespaceNotFound"

	// AddressRangeInvalidReason means spec.addressRange is not usable. The
	// message names the problem.
	AddressRangeInvalidReason = "AddressRangeInvalid"

	// AddressRangeOverlapReason means spec.addressRange overlaps the range of
	// a PodVMCluster that is older. The older cluster keeps its range.
	AddressRangeOverlapReason = "AddressRangeOverlap"

	// WaitingForOwnerClusterReason means Cluster API has not yet set the owner
	// reference on a PodVMCluster that asks for a control plane Service. The
	// Service selects the name of the owner Cluster.
	WaitingForOwnerClusterReason = "WaitingForOwnerCluster"

	// ControlPlaneServiceNameInvalidReason means the name of the owner Cluster
	// gives no valid name for the control plane Service. The message names
	// the rule.
	ControlPlaneServiceNameInvalidReason = "ControlPlaneServiceNameInvalid"

	// ControlPlaneServiceConflictReason means a Service with the name of the
	// control plane Service exists in the pod namespace and belongs to
	// something else. The provider does not change it and does not delete it.
	ControlPlaneServiceConflictReason = "ControlPlaneServiceConflict"

	// WaitingForLoadBalancerAddressReason means the control plane Service
	// exists and the load balancer of the host cluster gave it no address
	// yet.
	WaitingForLoadBalancerAddressReason = "WaitingForLoadBalancerAddress"
)
