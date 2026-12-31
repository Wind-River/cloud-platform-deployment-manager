/* SPDX-License-Identifier: Apache-2.0 */
/* Copyright(c) 2026 Wind River Systems, Inc. */

// Package v1 contains the API schema definitions of the StarlingX v1 API group
// that are shared with other operators: the HostConfig resource and the
// HostProfile-derived types that it is built from.
//
// This package is published as its own Go module and must only depend on
// k8s.io/apimachinery and sigs.k8s.io/controller-runtime.  It must never import
// the Deployment Manager packages or gophercloud.
//
// +kubebuilder:object:generate=true
// +deepequal-gen=package
// +groupName=starlingx.windriver.com
package v1
