/* SPDX-License-Identifier: Apache-2.0 */
/* Copyright(c) 2026 Wind River Systems, Inc. */

package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	// ConditionApplied is the condition type that reports whether the merged
	// configuration was successfully applied to System Inventory.
	ConditionApplied = "Applied"

	// ReasonConfigurationAccepted is the reason set on the Applied condition
	// when System Inventory accepted the merged configuration.
	ReasonConfigurationAccepted = "ConfigurationAccepted"
)

// HostConfigSpec defines the merged configuration of a host, as computed by
// the Deployment Manager from the Host and its HostProfile chain.  It is
// written only by the Deployment Manager, and only after System Inventory has
// accepted the configuration.
//
// The groups reuse the HostProfile types and field names, so the content reads like the composite profile that the Host
// controller reconciles.  An absent field or list entry means "not applied
// yet".  Board management (credentials, secret references, address and type)
// and provisioningMode are never published.
type HostConfigSpec struct {
	// Processors defines the merged core allocations for each function across
	// all NUMA sockets/nodes.
	// +optional
	Processors ProcessorNodeList `json:"processors,omitempty"`

	// Memory defines the merged memory allocations for each function across
	// all NUMA sockets/nodes.
	// +optional
	Memory MemoryNodeList `json:"memory,omitempty"`

	// ProfileBaseAttributes defines the node level attributes (personality,
	// subfunctions, labels, location, console, devices, ptp instances, clock
	// synchronization, kernel, power and administrative state, ...), with the
	// same names as in a HostProfile.  The provisioningMode attribute is never
	// populated.
	ProfileBaseAttributes `json:",inline"`

	// Storage defines the merged storage configuration (ceph monitor, OSDs,
	// volume groups and file systems).
	// +optional
	Storage *ProfileStorageInfo `json:"storage,omitempty"`

	// Interfaces defines the merged ethernet, VLAN, bond and VF interfaces,
	// including their platform networks, data networks and PTP interfaces.
	// +optional
	Interfaces *InterfaceInfo `json:"interfaces,omitempty"`

	// Addresses defines the merged host addresses.
	// +optional
	Addresses AddressList `json:"addresses,omitempty"`

	// Routes defines the merged host routes.
	// +optional
	Routes RouteList `json:"routes,omitempty"`
}

// HostConfigStatus defines the observed state of HostConfig.
//
// +deepequal-gen=false
type HostConfigStatus struct {

	// ObservedGeneration is the generation of the owning Host whose merged
	// configuration was accepted by System Inventory and published in the spec.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration"`

	// DeploymentScope mirrors the deploymentScope of the owning Host.  With
	// "principal" the spec is the current, enforced configuration.  With
	// "bootstrap" the spec is the configuration last accepted by System
	// Inventory and is not kept in sync with the live system afterwards.
	// +kubebuilder:validation:Enum=bootstrap;principal;Bootstrap;Principal;BOOTSTRAP;PRINCIPAL
	// +optional
	DeploymentScope string `json:"deploymentScope,omitempty"`

	// LastAppliedToInventory is the time at which the spec was last accepted by
	// System Inventory.
	// +optional
	LastAppliedToInventory *metav1.Time `json:"lastAppliedToInventory,omitempty"`

	// Conditions reports the outcome of the most recent acceptance.  The
	// Applied condition is True (ConfigurationAccepted) once System Inventory
	// accepted the spec.
	// +optional
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +deepequal-gen=false
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="scope",type="string",JSONPath=".status.deploymentScope",description="The deploymentScope of the owning host."
// +kubebuilder:printcolumn:name="generation",type="integer",JSONPath=".status.observedGeneration",description="The observed generation of the owning host."
// +kubebuilder:printcolumn:name="applied",type="string",JSONPath=".status.conditions[?(@.type=='Applied')].status",description="Whether the spec was accepted by system inventory."

// HostConfig exposes the merged configuration of a single host to domain
// operators.  It is a computed, read-only output owned by the Host it
// describes; consumers must not author it.
type HostConfig struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   HostConfigSpec   `json:"spec,omitempty"`
	Status HostConfigStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// HostConfigList contains a list of HostConfig
// +deepequal-gen=false
type HostConfigList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []HostConfig `json:"items"`
}

func init() {
	SchemeBuilder.Register(&HostConfig{}, &HostConfigList{})
}

// The types below are shared with the HostProfile resource of the Deployment
// Manager; HostConfigSpec is built from them.

// ProcessorFunctionInfo defines the number of cores to assign to a
// specific function.
type ProcessorFunctionInfo struct {
	// Function defines the function for which to allocate a number of cores.
	// +kubebuilder:validation:Enum=platform;shared;vswitch;application-isolated;application
	Function string `json:"function"`

	// Count defines the number of cores to allocate to a specific function.
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=1024
	Count int `json:"count"`
}

// ProcessorFunctionList defines a type to represent a slice of processor
// function objects.
// +deepequal-gen:unordered-array=true
type ProcessorFunctionList []ProcessorFunctionInfo

// ProcessorInfo defines the processor core allocations for a
// specific NUMA socket/node.
type ProcessorInfo struct {
	// Node defines the NUMA node number for which to allocate a number of
	// functions.
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=7
	Node int `json:"node"`

	// Functions defines a list of function specific allocations for the given
	// NUMA socket/node.
	Functions ProcessorFunctionList `json:"functions"`
}

// ProcessorNodeList defines a type to represent a slice of processor infos
// +deepequal-gen:unordered-array=true
type ProcessorNodeList []ProcessorInfo

// MemoryFunctionInfo defines the amount of memory to assign to a
// specific function.
type MemoryFunctionInfo struct {
	// Function defines the function for which to allocate a number of cores.
	// +kubebuilder:validation:Enum=platform;vm;vswitch
	Function string `json:"function"`

	// PageSize defines the size of individual memory pages to be allocated to
	// a specific function.  For platform
	// allocations the 4KB page size is the only valid choice.
	// +kubebuilder:validation:Enum={"4KB","2MB","1GB"}
	PageSize string `json:"pageSize"`

	// PageCount defines the number of pages to allocate to a specific function.
	PageCount int `json:"pageCount"`
}

// MemoryFunctionList defines a type to represent a slice of memory function
// objects.
// +deepequal-gen:unordered-array=true
type MemoryFunctionList []MemoryFunctionInfo

// MemoryNodeInfo defines the memory allocations for a specific NUMA
// node/socket.
type MemoryNodeInfo struct {
	// Node defines the NUMA node number for which to allocate a number of
	// functions.
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=7
	Node int `json:"node"`

	// Functions defines a list of function specific allocations for the given
	// NUMA socket/node.
	Functions MemoryFunctionList `json:"functions"`
}

// MemoryNodeList defines a type to represent a slice of memory node objects.
// +deepequal-gen:unordered-array=true
type MemoryNodeList []MemoryNodeInfo

// JournalInfo defines attributes of an OSD journal device.
type JournalInfo struct {
	// Location defines the OSD device path to be used as the Journal OSD for
	// this logical device.
	// +kubebuilder:validation:MaxLength=255
	Location string `json:"location"`

	// Size defines the size of the OSD journal in gibibytes.
	// +kubebuilder:validation:Minimum=1
	Size int `json:"size"`
}

// OSDInfo defines attributes specific to a single OSD device.
// +deepequal-gen:ignore-nil-fields=true
type OSDInfo struct {
	// Function defines the function to be assigned to the OSD device.
	// +kubebuilder:validation:Enum=osd;journal
	Function string `json:"function"`

	// Path defines the disk device path to use as backing for the OSD device.
	// +kubebuilder:validation:MaxLength=4095
	// +kubebuilder:validation:Pattern=^/dev/.+$
	Path string `json:"path"`

	// ClusterName defines the storage cluster to which the OSD device should
	// be assigned.  By default this is the "ceph_cluster".
	// +kubebuilder:validation:MaxLength=255
	// +optional
	ClusterName *string `json:"cluster,omitempty"`

	// Journal defines another OSD device to be used as the journal for this
	// OSD device.
	// +optional
	Journal *JournalInfo `json:"journal,omitempty"`
}

// OSDList defines a type to represent a slice of OSD objects.
// +deepequal-gen:unordered-array=true
type OSDList []OSDInfo

// PhysicalVolumeInfo defines attributes of a physical volume.
// +deepequal-gen:ignore-nil-fields=true
type PhysicalVolumeInfo struct {
	// Type defines the type of physical volume.
	// +kubebuilder:validation:Enum=disk;partition
	Type string `json:"type"`

	// Path defines the device path backing the physical volume.  If 'Type' is
	// set as disk then this attribute refers to the absolute path of a disk
	// device.  If 'Type' is set as partition then it refers to the device path
	// of the disk onto which this partition will be created.
	// +kubebuilder:validation:MaxLength=255
	Path string `json:"path"`

	// Size defines the size of the disk partition in gibibytes.  This should be
	// omitted if the path refers to a disk.
	// +kubebuilder:validation:Minimum=1
	// +optional
	Size *int `json:"size,omitempty"`
}

// PhysicalVolumeList defines a type to represent a slice of physical volumes
// +deepequal-gen:unordered-array=true
type PhysicalVolumeList []PhysicalVolumeInfo

// VolumeGroupInfo defines the attributes specific to a single
// volume group.
// +deepequal-gen:ignore-nil-fields=true
// +kubebuilder:validation:XValidation:rule="!has(self.lvmPoolSize) || (has(self.lvmType) && self.lvmType == 'thin')",message="lvmPoolSize can only be set when lvmType is 'thin'"
// +kubebuilder:validation:XValidation:rule="!has(self.lvmType) || (has(self.lvmFunction) && self.lvmFunction == 'lvm-csi')",message="lvmType can only be set when lvmFunction is 'lvm-csi'"
// +kubebuilder:validation:XValidation:rule="self.name == 'cgts-vg' || (has(self.physicalVolumes) && size(self.physicalVolumes) > 0)",message="physicalVolumes is required unless the volume group name is 'cgts-vg'"
type VolumeGroupInfo struct {
	// SystemName defines the name of the logical volume group
	// +kubebuilder:validation:MaxLength=255
	// +kubebuilder:validation:Pattern=^[a-zA-Z0-9\-_]+$
	Name string `json:"name"`

	// LVMType defines the provisioning type for volumes defines with 'Type'
	// set to 'lvm'.
	// +kubebuilder:validation:Enum=thin;thick
	// +optional
	LVMType *string `json:"lvmType,omitempty"`

	// LVMFunction defines if this volume group will be used for LVM
	// functionality or not.
	// +kubebuilder:validation:Enum=lvm-csi;none
	// +optional
	LVMFunction *string `json:"lvmFunction,omitempty"`

	// LVMPoolSize defines the size of the LVM pool in gigabytes
	// Only valid when lvmType is 'thin'
	// +kubebuilder:validation:Minimum=1
	// +optional
	LVMPoolSize *int `json:"lvmPoolSize,omitempty"`

	// PhysicalVolumes defines the list of volumes to be created on the host.
	// +nullable
	// +optional
	PhysicalVolumes PhysicalVolumeList `json:"physicalVolumes,omitempty"`
}

// VolumeGroupList defines a type to represent a slice of volume groups
// +deepequal-gen:unordered-array=true
type VolumeGroupList []VolumeGroupInfo

// MonitorInfo defines the monitor attributes used to
// configure a Ceph storage monitor on a node.
// +deepequal-gen:ignore-nil-fields=true
type MonitorInfo struct {
	// Size represents the storage allocated to the monitor in gibibytes
	// +kubebuilder:validation:Minimum=20
	// +kubebuilder:validation:Maximum=40
	// +optional
	Size *int `json:"size,omitempty"`
}

// FileSystemInfo defines the attributes of a single host filesystem resource.
type FileSystemInfo struct {
	// Name defines the system defined name of the filesystem resource.  Each
	// filesystem name may only be applicable to a subset of host personalities.
	// Refer to StarlingX documentation for more information.
	// +kubebuilder:validation:Enum=backup;docker;scratch;kubelet;log;root;var;image-conversion;instances;ceph
	Name string `json:"name"`

	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:ExclusiveMinimum=false
	Size int `json:"size"`
}

// FileSystemList defines a type to represent a slice of host filesystem
// resources.
// +deepequal-gen:unordered-array=true
type FileSystemList []FileSystemInfo

// ProfileStorageInfo defines the storage specific attributes for the host.
// +deepequal-gen:ignore-nil-fields=true
type ProfileStorageInfo struct {
	// Monitor defines whether a Ceph storage monitor should be enabled on a
	// node.
	// +optional
	Monitor *MonitorInfo `json:"monitor,omitempty"`

	// OSDs defines the list of OSD devices to be created on the host.  This is
	// only applicable to storage related nodes.
	// +nullable
	// +optional
	OSDs OSDList `json:"osds,omitempty"`

	// VolumeGroups defines the list of volume groups to be created on the host.
	// +nullable
	// +optional
	VolumeGroups VolumeGroupList `json:"volumeGroups,omitempty"`

	// FileSystems defines the list of file systems to be defined on the host.
	// +nullable
	// +optional
	FileSystems FileSystemList `json:"filesystems,omitempty"`
}

// EthernetPortInfo defines the attributes specific to a single
// Ethernet port.
type EthernetPortInfo struct {
	// SystemName defines the device name of the Ethernet port.
	// +kubebuilder:validation:MaxLength=255
	// +kubebuilder:validation:Pattern=^[a-zA-Z0-9\-_]+$
	Name string `json:"name"`
}

// TODO(wasnio): remove this type once deepequal-gen can generate deepequal code
// for slice attributes in a struct.
//
// PlatformNetworkItemList defines a type to represent a slice of string objects.
// +deepequal-gen:unordered-array=true
// +kubebuilder:validation:items:MaxLength=255
// +kubebuilder:validation:items:Pattern=^[a-zA-Z0-9\-_]+$
type PlatformNetworkItemList []string

// TODO(wasnio): remove this type once deepequal-gen can generate deepequal code
// for slice attributes in a struct.
//
// DataNetworkItemList defines a type to represent a slice of DataNetworkItem objects.
// +kubebuilder:validation:items:MaxLength=255
// +kubebuilder:validation:items:Pattern=^[a-zA-Z0-9\-_]+$
// +deepequal-gen:unordered-array=true
type DataNetworkItemList []string

// PtpInterfaceItemList defines a type to represent a slice of PtpInterfaceItem objects.
// +kubebuilder:validation:items:MaxLength=255
// +kubebuilder:validation:items:Pattern=^[a-zA-Z0-9\-_]+$
// +deepequal-gen:unordered-array=true
type PtpInterfaceItemList []string

// CommonInterfaceInfo defines the attributes common to all interface
// types.  They are defined once, here,
// and inlined within each of the different interface type structures.
// +deepequal-gen:ignore-nil-fields=true
type CommonInterfaceInfo struct {
	// The system assigned unique UUID value for the interface
	// +optional
	UUID string `json:"uuid"`

	// Name defines the name of the interface to be configured.
	// +kubebuilder:validation:MaxLength=255
	// +kubebuilder:validation:Pattern=^[a-zA-Z0-9\-_\.]+$
	Name string `json:"name"`

	// Class defines the intended usage of this interface by the system.
	// +kubebuilder:validation:Enum=platform;data;pci-sriov;pci-passthrough;none
	Class string `json:"class"`

	// MTU defines the maximum transmit unit for this interface.
	// +kubebuilder:validation:Minimum=576
	// +kubebuilder:validation:Maximum=9216
	// +optional
	MTU *int `json:"mtu,omitempty"`

	// PlatformNetworks defines the list of platform networks to be configured
	// against this interface.
	// +optional
	// +nullable
	PlatformNetworks PlatformNetworkItemList `json:"platformNetworks"`

	// DataNetworks defines the list of data networks to be configured against
	// this interface.
	// +optional
	// +nullable
	DataNetworks DataNetworkItemList `json:"dataNetworks"`

	// PTPRole defines the ptp role as master, slave, or none
	// +kubebuilder:validation:Enum=master;slave;none
	PTPRole *string `json:"ptpRole,omitempty"`

	// PtpInterfaces defines the ptp interfaces to be configured against this
	// interface.
	// +optional
	// +nullable
	PtpInterfaces PtpInterfaceItemList `json:"ptpInterfaces"`

	// MaxTxRate defines the maximum tx rate of interfaces
	// for rate limiting.
	// 1. Applicable if the interface class is set to "platform" and
	// interface type is set to "ethernet" or "vlan" or "ae".
	// 2. Applicable if the interface class is set to "pci-sriov" and
	// interface type is set to "vf".
	// +optional
	MaxTxRate *int `json:"maxTxRate,omitempty"`

	// MaxRxRate defines the maximum rx rate of interfaces
	// for rate limiting. Only applicable if the interface class  is set to
	// "platform" and interface type is set to "ethernet" or "vlan" or "ae".
	// +optional
	MaxRxRate *int `json:"maxRxRate,omitempty"`

	// PFChannels defines the number of NIC channels (queues) configured on
	// the interface. Only applicable if the interface type is "ethernet" or
	// "ae". A value of null indicates system defaults are used.
	// +optional
	PFChannels *int `json:"pfChannels,omitempty"`

	// VFChannels defines the number of SR-IOV VF channels (queues) configured
	// on the interface. Only applicable if the interface class is "pci-sriov"
	// with vf-driver set to "netdevice", or if the interface type is "vf".
	// A value of null indicates system defaults are used.
	// +optional
	VFChannels *int `json:"vfChannels,omitempty"`
}

// EthernetInfo defines the attributes specific to a single
// Ethernet interface.
// +deepequal-gen:ignore-nil-fields=true
type EthernetInfo struct {
	// CommonInterfaceInfo defines attributes common to all interface
	// types.
	CommonInterfaceInfo `json:",inline"`

	// VFCount defines the number of SRIOV VF interfaces to be allocated.  Only
	// applicable if the interface class is set to "pci-sriov".
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=128
	// +optional
	VFCount *int `json:"vfCount,omitempty"`

	// VFDriver defines the device driver to be associated with each individual
	// SRIOV VF interface allocated.  Only applicable if the interface class is
	// set to "pci-sriov".
	VFDriver *string `json:"vfDriver,omitempty"`

	// Port defines the attributes identifying the underlying port which defines
	// this Ethernet interface.
	Port EthernetPortInfo `json:"port"`

	// Lower defines the interface name over which this ethernet interface is to be
	// configured.
	// +kubebuilder:validation:Pattern=^[a-zA-Z0-9\-_\.]+$
	Lower string `json:"lower,omitempty"`

	// OVSAccess indicates whether OVS access is enabled for this interface.
	// Only applicable for ethernet interfaces with a lower pci-sriov interface.
	// +optional
	OVSAccess *bool `json:"ovsAccess,omitempty"`
}

// EthernetList defines a type to represent a slice of ethernet interfaces.
// +deepequal-gen:unordered-array=true
type EthernetList []EthernetInfo

// VLANInfo defines the attributes specific to a single VLAN
// interface.
type VLANInfo struct {
	// CommonInterfaceInfo defines attributes common to all interface
	// types.
	CommonInterfaceInfo `json:",inline"`

	// Lower defines the interface name over which this VLAN interface is to be
	// configured.
	// +kubebuilder:validation:Pattern=^[a-zA-Z0-9\-_\.]+$
	Lower string `json:"lower"`

	// VID defines the VLAN ID value to be assigned to this VLAN interface.
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=4095
	VID int `json:"vid"`
}

// VLANList defines a type to represent a slice of VLAN interfaces.
// +deepequal-gen:unordered-array=true
type VLANList []VLANInfo

// BondInfo defines the attributes specific to a single Bond
// interface.
type BondInfo struct {
	// CommonInterfaceInfo defines attributes common to all interface
	// types.
	CommonInterfaceInfo `json:",inline"`

	// Members defines the list of interfaces which, together, make up the Bond
	// interface.
	Members []string `json:"members"`

	// Mode defines the Bond interface aggregation mode.
	// +kubebuilder:validation:Enum={"balanced","active_standby","802.3ad"}
	Mode string `json:"mode"`

	// TransmitHashPolicy defines the transmit interface selection policy for
	// the Bond interface.  Only applicable for 802.3ad and balanced modes.
	// +kubebuilder:validation:Enum=layer2;layer2+3
	// +optional
	TransmitHashPolicy *string `json:"transmitHashPolicy,omitempty"`

	// PrimaryReselect defines the reselection policy for the Bond interface.
	// Only applicable for active_standby mode.
	// +kubebuilder:valiation:Enum=always,better,failure
	// +optional
	PrimaryReselect *string `json:"primaryReselect,omitempty"`
}

// BondList defines a type to represent a slice of Bond interfaces.
// +deepequal-gen:unordered-array=true
type BondList []BondInfo

// VFInfo defines the attributes specific to a single SR-IOV
// vf interface.
type VFInfo struct {
	// CommonInterfaceInfo defines attributes common to all interface
	// types.
	CommonInterfaceInfo `json:",inline"`

	// Lower defines the interface name over which this VF interface is to be
	// configured.
	// +kubebuilder:validation:Pattern=^[a-zA-Z0-9\-_\.]+$
	Lower string `json:"lower"`

	// VFCount defines the number of SRIOV virtual functions for this VF interface.
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=256
	VFCount int `json:"vfCount"`

	// VFDriver defines the device driver to be associated with each individual
	// SRIOV VF interface allocated.  Only applicable if the interface class is
	// set to "pci-sriov".
	VFDriver *string `json:"vfDriver,omitempty"`
}

// VFList defines a type to represent a slice of SR-IOV virtual functions.
// +deepequal-gen:unordered-array=true
type VFList []VFInfo

// InterfaceInfo defines the attributes specific to a single
// interface.
type InterfaceInfo struct {
	// Ethernet defines the list of ethernet interfaces to be configured on a
	// host.
	Ethernet EthernetList `json:"ethernet,omitempty" patchStrategy:"merge" patchMergeKey:"name"`

	// VLAN defines the list of VLAN interfaces to be configured on a host.
	VLAN VLANList `json:"vlan,omitempty"`

	// Bond defines the list of Bond interfaces to be configured on a host.
	Bond BondList `json:"bond,omitempty"`

	// VF defines the list of SR-IOV VF interfaces to be configured on a host.
	VF VFList `json:"vf,omitempty"`
}

// AddressInfo defines the attributes specific to a single address.
type AddressInfo struct {
	// Interface is a reference to the interface name against which to configure
	// the address.
	// +kubebuilder:validation:MaxLength=255
	// +kubebuilder:validation:Pattern=^[a-zA-Z0-9\-_\.]+$
	Interface string `json:"interface"`

	// Address defines the IPv4 or IPv6 address value.
	Address string `json:"address"`

	// Prefix defines the IP address network prefix length.
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=128
	Prefix int `json:"prefix"`
}

// AddressList defines a type to represent a slice of addresses.
// +deepequal-gen:unordered-array=true
type AddressList []AddressInfo

// RouteInfo defines the attributes specific to a single route.
// +deepequal-gen:ignore-nil-fields=true
type RouteInfo struct {
	// Interface is a reference to the interface name against which to configure
	// the route.
	// +kubebuilder:validation:MaxLength=255
	// +kubebuilder:validation:Pattern=^[a-zA-Z0-9\-_\.]+$
	Interface string `json:"interface"`

	// Subnet defines the destination network address subnet.
	Network string `json:"subnet"`

	// Prefix defines the destination network address prefix length.
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=128
	Prefix int `json:"prefix"`

	// Gateway defines the next hop gateway IP address.
	Gateway string `json:"gateway"`

	// Metric defines the route preference metric for this route.
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=255
	// +optional
	Metric *int `json:"metric,omitempty"`
}

// RouteList defines a type to represent a slice of routes.
// +deepequal-gen:unordered-array=true
type RouteList []RouteInfo

// IsKeyEqual compares two processor info array elements and determines if they
// refer to the same instance.  All other attributes will be merged during
// profile merging.
func (in ProcessorInfo) IsKeyEqual(x ProcessorInfo) bool {
	return in.Node == x.Node
}

// IsKeyEqual compares two processor function array elements and determines if
// they refer to the same instance.  All other attributes will be merged during
// profile merging.
func (in ProcessorFunctionInfo) IsKeyEqual(x ProcessorFunctionInfo) bool {
	return in.Function == x.Function
}

// IsKeyEqual compares two memory info array elements and determines if they
// refer to the same instance.  All other attributes will be merged during
// profile merging.
func (in MemoryNodeInfo) IsKeyEqual(x MemoryNodeInfo) bool {
	return in.Node == x.Node
}

// IsKeyEqual compares two memory function array elements and determines if they
// refer to the same instance.  All other attributes will be merged during
// profile merging.
func (in MemoryFunctionInfo) IsKeyEqual(x MemoryFunctionInfo) bool {
	return in.Function == x.Function && in.PageSize == x.PageSize
}

// IsKeyEqual compares two storage OSD info array elements and determines if
// they refer to the same instance.  All other attributes will be merged during
// profile merging.
func (in OSDInfo) IsKeyEqual(x OSDInfo) bool {
	return in.Path == x.Path
}

// IsKeyEqual compares two storage volume array elements and determines if they
// refer to the same instance.  All other attributes will be merged during
// profile merging.
func (in VolumeGroupInfo) IsKeyEqual(x VolumeGroupInfo) bool {
	return in.Name == x.Name
}

// IsKeyEqual compares two storage file system array elements and determines if
// they refer to the same instance.  All other attributes will be merged during
// profile merging.
func (in FileSystemInfo) IsKeyEqual(x FileSystemInfo) bool {
	return in.Name == x.Name
}

// IsKeyEqual compares two ethernet interface array elements and determines if
// they refer to the same instance.  All other attributes will be merged during
// profile merging.
func (in EthernetInfo) IsKeyEqual(x EthernetInfo) bool {
	// Ethernet interfaces can be renamed but only a single interface can refer
	// to a unique port name
	return in.Port.Name == x.Port.Name
}

// IsKeyEqual compares two VLAN interface array elements and determines if they
// refer to the same instance.  All other attributes will be merged during
// profile merging.
func (in VLANInfo) IsKeyEqual(x VLANInfo) bool {
	return in.Name == x.Name && in.Class == x.Class
}

// IsKeyEqual compares two Bond interface array elements and determines if they
// refer to the same instance.  All other attributes will be merged during
// profile merging.
func (in BondInfo) IsKeyEqual(x BondInfo) bool {
	return in.Name == x.Name && in.Class == x.Class
}

// IsKeyEqual compares two VF interface array elements and determines if they
// refer to the same instance.  All other attributes will be merged during
// profile merging.
func (in VFInfo) IsKeyEqual(x VFInfo) bool {
	return in.Name == x.Name && in.Class == x.Class
}

// IsKeyEqual compares two interface address array elements and determines if
// they refer to the same instance.  All other attributes will be merged during
// profile merging.
func (in AddressInfo) IsKeyEqual(x AddressInfo) bool {
	// Addresses should be unique on a node therefore if an address is moved
	// to a different interface then merging two profiles should keep the
	// address info but merge the interface name.
	return in.Address == x.Address
}

// IsKeyEqual compares two interface route array elements and determines if
// they refer to the same instance.  All other attributes will be merged during
// profile merging.
func (in RouteInfo) IsKeyEqual(x RouteInfo) bool {
	// Routes are uniquely identified by (interface, network, prefix, gateway).
	// Only metric is overridable during merge.
	return in.Interface == x.Interface &&
		in.Network == x.Network &&
		in.Prefix == x.Prefix &&
		in.Gateway == x.Gateway
}

// +kubebuilder:validation:Enum=controller;worker;storage;lowlatency
type SubFunction string

// PtpInstanceItemList defines a type to represent a slice of PtpInstanceItem objects.
// +kubebuilder:validation:items:MaxLength=255
// +kubebuilder:validation:items:Pattern=^[a-zA-Z0-9\-_]+$
// +deepequal-gen:unordered-array=true
type PtpInstanceItemList []string

// +deepequal-gen:ignore-nil-fields=true
type ProfileBaseAttributes struct {
	// Personality defines the role to be assigned to the host
	// +kubebuilder:validation:Enum=controller;worker;storage;controller-worker
	// +optional
	Personality *string `json:"personality,omitempty"`

	// AdministrativeState defines the desired administrative state of the host
	// +kubebuilder:validation:Enum=locked;unlocked
	// +optional
	AdministrativeState *string `json:"administrativeState,omitempty"`

	// SubFunctions defines the set of subfunctions to be provisioned on the
	// node at time of initial provisioning.
	// +optional
	SubFunctions []SubFunction `json:"subfunctions,omitempty"`

	// Location defines the physical location of the host in the data centre.
	// +optional
	Location *string `json:"location,omitempty"`

	// Labels defines the set of labels to be applied to the kubernetes node
	// resources that is running on this host.
	Labels map[string]string `json:"labels,omitempty"`

	// InstallOutput defines the install output method.  The graphical mode is
	// only suitable when the console attribute is set to a graphical terminal.
	// The text mode can be used with both serial and graphical console
	// configurations.
	// +kubebuilder:validation:Enum=text;graphical
	// +optional
	InstallOutput *string `json:"installOutput,omitempty"`

	// Console defines the installation output device.
	// +kubebuilder:validation:Pattern=`^(|tty[0-9]+|ttyS[0-9]+(,\d+([a-zA-Z0-9]+)?)?|ttyUSB[0-9]+(,\d+([a-zA-Z0-9]+))?|lp[0-9]+)$`
	// +optional
	Console *string `json:"console,omitempty"`

	// BootDevice defines the absolute device path of the device to be used for
	// installation.
	// +kubebuilder:validation:Pattern=^/dev/.+$
	// +kubebuilder:validation:MaxLength=4095
	// +optional
	BootDevice *string `json:"bootDevice,omitempty"`

	// PowerOn defines the initial power state of the node if static
	// provisioning is being used.
	// +optional
	PowerOn *bool `json:"powerOn,omitempty"`

	// ProvisioningMode defines whether a host is provisioned dynamically when
	// it appears in system host inventory or whether it is provisioned
	// statically and powered up explicitly.  Statically provisioned hosts
	// require that the user supply a boot MAC address, board management IP
	// address, and a management IP address if the management network is
	// configured for static address assignment.
	// +kubebuilder:validation:Enum=static;dynamic
	// +optional
	ProvisioningMode *string `json:"provisioningMode,omitempty"`

	// BootMAC defines the MAC address that a host uses to perform the initial
	// software installation.  This is only applicable for statically
	// provisioned hosts and should be set on each hosts via the overrides
	// attributes.
	// +kubebuilder:validation:Pattern=`^([0-9a-fA-Z]{2}[:-]){5}([0-9a-fA-Z]{2})$`
	// +optional
	BootMAC *string `json:"bootMAC,omitempty"`

	// PtpInstances defines the list of ptp instance to be configured
	// against this interface.
	// +optional
	PtpInstances PtpInstanceItemList `json:"ptpInstances,omitempty"`

	// RootDevice defines the absolute device path of the device to be used as
	// the root file system.
	// +kubebuilder:validation:Pattern=^/dev/.+$
	// +kubebuilder:validation:MaxLength=4095
	// +optional
	RootDevice *string `json:"rootDevice,omitempty"`

	// ClockSynchronization defines the clock synchronization source of the host
	// resource.
	// +kubebuilder:validation:Enum=ntp;ptp
	// +optional
	ClockSynchronization *string `json:"clockSynchronization,omitempty"`

	// MaxCPUMhzConfigured defines the maximum limit of the CPU mhz configured on the host.
	// +kubebuilder:validation:Pattern=^[1-9][0-9]*$
	// +optional
	MaxCPUMhzConfigured *string `json:"maxCPUMhzConfigured,omitempty"`

	// AppArmor defines the security model on the host.
	// +optional
	AppArmor *string `json:"appArmor,omitempty"`

	// HwSettle defines the wait time for SCSI devices to show up.
	// +kubebuilder:validation:Pattern=^[0-9]+$
	// +optional
	HwSettle *string `json:"hwSettle,omitempty"`

	// Kernel defines the kernel of the host
	// +kubebuilder:validation:Enum=standard;lowlatency
	// +optional
	Kernel *string `json:"kernel,omitempty"`
}
