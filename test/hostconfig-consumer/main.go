/* SPDX-License-Identifier: Apache-2.0 */
/* Copyright(c) 2026 Wind River Systems, Inc. */

// Command hostconfig-consumer is a smoke test that proves the HostConfig types can
// be imported by a module that does not depend on the Deployment Manager.  It
// only needs to build; it is not shipped.
//
// The go.mod replace directive points at the local api/hostconfig directory and is
// only required until a tag api/hostconfig/vX.Y.Z is published.
package main

import (
	"fmt"

	"k8s.io/apimachinery/pkg/runtime"

	hostconfigv1 "github.com/wind-river/cloud-platform-deployment-manager/api/hostconfig/v1"
)

func main() {
	scheme := runtime.NewScheme()
	if err := hostconfigv1.AddToScheme(scheme); err != nil {
		panic(err)
	}

	config := hostconfigv1.HostConfig{
		Spec: hostconfigv1.HostConfigSpec{
			Processors: hostconfigv1.ProcessorNodeList{
				{Node: 0, Functions: hostconfigv1.ProcessorFunctionList{{Function: "platform", Count: 4}}},
			},
			Memory: hostconfigv1.MemoryNodeList{
				{Node: 0, Functions: hostconfigv1.MemoryFunctionList{{Function: "platform", PageSize: "4kb", PageCount: 3072000}}},
			},
		},
	}

	fmt.Println(config.Spec.Processors[0].Node, hostconfigv1.GroupVersion)
}
