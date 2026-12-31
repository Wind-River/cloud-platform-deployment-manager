/* SPDX-License-Identifier: Apache-2.0 */
/* Copyright(c) 2026 Wind River Systems, Inc. */

package v1

import (
	hostconfigv1 "github.com/wind-river/cloud-platform-deployment-manager/api/hostconfig/v1"
)

// The HostProfile-derived types below are defined in the HostConfig API module
// (api/hostconfig/v1), which other operators import without depending on the
// Deployment Manager.  They are re-exported here as type aliases, so they are
// the same types as in api/hostconfig/v1 and Deployment Manager code uses them
// as starlingxv1.<Type>.  Change their definitions in
// api/hostconfig/v1/hostconfig_types.go.  See "Type aliases in api/v1" in
// DEVELOPER.md.
//
// HostConfig and HostConfigList are intentionally not aliased: controller-gen
// would discover the aliases as a second HostConfig kind of this package and
// emit a duplicate CRD version.  Import them from api/hostconfig/v1 directly.

const (
	// ConditionApplied is the condition type that reports whether the merged
	// configuration was successfully applied to System Inventory.
	ConditionApplied = hostconfigv1.ConditionApplied

	// ReasonConfigurationAccepted is the reason set on the Applied condition
	// when System Inventory accepted the merged configuration.
	ReasonConfigurationAccepted = hostconfigv1.ReasonConfigurationAccepted
)

type (
	HostConfigSpec          = hostconfigv1.HostConfigSpec
	HostConfigStatus        = hostconfigv1.HostConfigStatus
	ProcessorFunctionInfo   = hostconfigv1.ProcessorFunctionInfo
	ProcessorFunctionList   = hostconfigv1.ProcessorFunctionList
	ProcessorInfo           = hostconfigv1.ProcessorInfo
	ProcessorNodeList       = hostconfigv1.ProcessorNodeList
	MemoryFunctionInfo      = hostconfigv1.MemoryFunctionInfo
	MemoryFunctionList      = hostconfigv1.MemoryFunctionList
	MemoryNodeInfo          = hostconfigv1.MemoryNodeInfo
	MemoryNodeList          = hostconfigv1.MemoryNodeList
	JournalInfo             = hostconfigv1.JournalInfo
	OSDInfo                 = hostconfigv1.OSDInfo
	OSDList                 = hostconfigv1.OSDList
	PhysicalVolumeInfo      = hostconfigv1.PhysicalVolumeInfo
	PhysicalVolumeList      = hostconfigv1.PhysicalVolumeList
	VolumeGroupInfo         = hostconfigv1.VolumeGroupInfo
	VolumeGroupList         = hostconfigv1.VolumeGroupList
	MonitorInfo             = hostconfigv1.MonitorInfo
	FileSystemInfo          = hostconfigv1.FileSystemInfo
	FileSystemList          = hostconfigv1.FileSystemList
	ProfileStorageInfo      = hostconfigv1.ProfileStorageInfo
	EthernetPortInfo        = hostconfigv1.EthernetPortInfo
	PlatformNetworkItemList = hostconfigv1.PlatformNetworkItemList
	DataNetworkItemList     = hostconfigv1.DataNetworkItemList
	PtpInterfaceItemList    = hostconfigv1.PtpInterfaceItemList
	CommonInterfaceInfo     = hostconfigv1.CommonInterfaceInfo
	EthernetInfo            = hostconfigv1.EthernetInfo
	EthernetList            = hostconfigv1.EthernetList
	VLANInfo                = hostconfigv1.VLANInfo
	VLANList                = hostconfigv1.VLANList
	BondInfo                = hostconfigv1.BondInfo
	BondList                = hostconfigv1.BondList
	VFInfo                  = hostconfigv1.VFInfo
	VFList                  = hostconfigv1.VFList
	InterfaceInfo           = hostconfigv1.InterfaceInfo
	AddressInfo             = hostconfigv1.AddressInfo
	AddressList             = hostconfigv1.AddressList
	RouteInfo               = hostconfigv1.RouteInfo
	RouteList               = hostconfigv1.RouteList
	SubFunction             = hostconfigv1.SubFunction
	PtpInstanceItemList     = hostconfigv1.PtpInstanceItemList
	ProfileBaseAttributes   = hostconfigv1.ProfileBaseAttributes
)
