/* SPDX-License-Identifier: Apache-2.0 */
/* Copyright(c) 2019-2022, 2026 Wind River Systems, Inc. */

package v1

import (
	"github.com/gophercloud/gophercloud/starlingx/inventory/v1/clusters"
	"github.com/gophercloud/gophercloud/starlingx/inventory/v1/hosts"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// OSDClusterName returns the configured cluster name of an OSD or the default
// if it wasn't specified.
// TODO(alegacy): this could be done with a defaulting webhook but it seems like
//
//	overkill for so few cases where a default is necessary.
func OSDClusterName(in *OSDInfo) string {
	if in.ClusterName == nil {
		return clusters.CephClusterName
	}

	return *in.ClusterName
}

// BMPasswordInfo defines attributes specific to password based
// authentication.
type BMPasswordInfo struct {
	// Secret defines the name of the secret which contains the username and
	// password for the board management
	// controller.
	Secret string `json:"secret"`
}

// DeepEqual overrides the code generated DeepEqual method because the
// credential information built from the running configuration never includes
// the password since the system API does not provide it.  Therefore when
// the BMPasswordInfo is setup dynamically we put a dummy value in the Secret
// name which will likely never match what is in the desired configuration so
// there is no point in comparing it.
func (in *BMPasswordInfo) DeepEqual(other *BMPasswordInfo) bool {
	// TODO(alegacy): A side effect of not being able to compare the password
	//  based credential information is that we also do not compare the username
	//  so we will never reconcile it unless some other attribute also changed.
	//  That is fine for now since we are only supporting the initial
	//  configuration and not subsequent modifications.
	return true
}

// BMCredentials defines attributes specific to each authentication
// type.
// +deepequal-gen:ignore-nil-fields=true
type BMCredentials struct {
	// Password defines the attributes specific to password based
	// authentication.
	// +optional
	Password *BMPasswordInfo `json:"password,omitempty"`
}

// +deepequal-gen:ignore-nil-fields=true
type BMInfo struct {
	// Type defines the board management controller type.  This is left as
	// optional so that the address can be overridden on a per-host basis
	// without worrying about overwriting the type or credentials.
	// +kubebuilder:validation:Enum=none;bmc;dynamic;ipmi;redfish
	// +optional
	Type *string `json:"type,omitempty"`

	// Address defines the IP address or hostname of the board management
	// interface.  An address is specific to a host therefore this should only
	// be set if the profile is only going to be used to configure a single
	// host; otherwise it should be set as a per-host override.
	// +optional
	Address *string `json:"address,omitempty"`

	// Credentials defines the authentication credentials for the board
	// management interface.  This is left as optional so that the address can
	// be overridden on a per-host basis without worrying about overwriting the
	// type or credentials.
	// +optional
	Credentials *BMCredentials `json:"credentials,omitempty"`
}

func SubFunctionFromString(s string) SubFunction {
	return SubFunction(s)
}

// HostProfileSpec defines the desired state of HostProfile
type HostProfileSpec struct {
	// Base defines the name of another HostProfile from which to inherit
	// attributes.  HostProfiles can be structured in a hierarchy so that many
	// HostProfiles can inherit generic attributes from a parent HostProfile.
	// This hierarchy can be defined in multiple layers; with lower layers
	// overriding attributes set in higher layers.
	//
	// At configuration time, before a Host is configured, the hierarchy of
	// HostProfile resources is flattened to produce a single composite profile
	// that represents the final attributes as they are overridden down the
	// HostProfile hierarchy.
	//
	// Once the HostProfile hierarchy is flattened to a composite profile.  The
	// Deployment Manager will further refine the profile to create a final
	// HostProfile which serves as the final configuration for the Host
	// resource.  To create the final HostProfile, the Deployment Manages merges
	// the composite profile with the initial default host attributes, and then
	// merges the individual host overrides into that result.  The process
	// can be illustrated as follows:
	//
	//
	//         Host Defaults      +---------------------+
	//            |                                      \
	//            |                                       \
	//         Base Profile        +                       \
	//            |                 \                       \
	//           ...                  + Composite Profile ----+  Final Profile
	//            |                 /                        /
	//      Personality Profile(s) +                        /
	//            |                                        /
	//            |                                       /
	//           Host                                    /
	//            |                                     /
	//            |                                    /
	//         Host Overrides       +-----------------+
	//
	//
	// Merging two HostProfileSpec resources consists of merging the attributes
	// of a higher precedence profile into the attributes of a lower precedences
	// profile.  The rules for merging attributes are as follows.
	//
	//   1) A nil pointer is always overwritten by a non-nil pointer.
	//
	//   2) Two non-nil pointers are merged together according to the underlying
	//      type.
	//
	//   2a) If the type pointed to is a primitive type (e.g., int, bool,
	//       string, etc) then the higher precedence value is used).
	//
	//   2b) If the type pointed to is a structure then this same merge
	//       procedure is repeated recursively on each field of the structure
	//       with these same rules applying to each field.
	//
	//   2c) If the type pointed to is a slice/array then rule (3) is used.
	//
	//   2d) If the type pointed to is a map then higher precedence value is
	//       used and the entire map is overwritten.
	//
	//   3) Two slices are merged together using the following sub-rules.
	//
	//   3a) If the elements of slices define the KeyEqual() method then an
	//       attempt is made to try to merge equivalent element using this same
	//       merge strategy.  Elements from the higher precedence list that do
	//       not have an equivalent in the lower precedence list are appended to
	//       the list.  Elements appearing in the lower precedence list but not
	//       in the higher precedence list are kept intact.
	//
	//   3b) If the elements of the slices do not define the KeyEqual() method
	//       then they are simply concatenated together.
	//
	//   3c) An empty slice is handled as a special case that deletes the
	//       contents of the lower precedence slice.  Do not confuse an empty
	//       slice with a nil slice pointer.
	//
	// +optional
	Base *string `json:"base,omitempty"`

	// ProfileBaseAttributes defines the node level base attributes.  They are
	// grouped together to take advantage of the code generated DeepEqual
	// method to facilitate comparisons.
	ProfileBaseAttributes `json:",inline"`

	// BoardManagement defines the attributes specific to the board management
	// controller configuration.
	// +optional
	BoardManagement *BMInfo `json:"boardManagement,omitempty"`

	// Processors defines the core allocations for each function across all NUMA
	// sockets/nodes.
	Processors ProcessorNodeList `json:"processors,omitempty"`

	// Memory defines the memory allocations for each function across all NUMA
	// sockets/nodes.
	Memory MemoryNodeList `json:"memory,omitempty"`

	// Storage defines the storage attributes for the host
	// +optional
	Storage *ProfileStorageInfo `json:"storage,omitempty"`

	// Interfaces defines the list of interfaces to be configured against this
	// host.
	// +optional
	Interfaces *InterfaceInfo `json:"interfaces,omitempty"`

	// Addresses defines the list of addresses to be configured against this
	// host. Addresses are specific to a single host therefore they should only
	// be specified if this profile is only going to be used to configure a
	// single host.
	Addresses AddressList `json:"addresses,omitempty"`

	// Routes defines the list of routes to be configured against this host.
	// Routes require that the target interface be configured with a suitable
	// address (e.g., one that allows reachability to next hop device(s))
	// therefore the host must be configured with valid addresses or configured
	// to for automatic address assignment from a platform network.
	Routes RouteList `json:"routes,omitempty"`
}

// HasWorkerSubfunction is a utility function that returns true if a profile
// is configured to require the compute subfunction.
func (in *HostProfileSpec) HasWorkerSubFunction() bool {
	if in.Personality != nil && *in.Personality == hosts.PersonalityWorker {
		return true
	}

	for _, s := range in.SubFunctions {
		if s == hosts.SubFunctionWorker {
			return true
		}
	}

	return false
}

// +kubebuilder:object:root=true
// HostProfile defines the attributes that represent the host level
// attributes of a StarlingX system.  This is represents the bulk of the
// system API attributes and is the most complex part of the schema definition.
// Refer the full list of API documentation here:
//
//	https://docs.starlingx.io/api-ref/stx-config/index.html
//
// +deepequal-gen=false
// +kubebuilder:printcolumn:name="base",type="string",JSONPath=".spec.base",description="The parent host profile."
type HostProfile struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec HostProfileSpec `json:"spec,omitempty"`
}

// +kubebuilder:object:root=true
// HostProfileList contains a list of HostProfile
// +deepequal-gen=false
type HostProfileList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []HostProfile `json:"items"`
}

func init() {
	SchemeBuilder.Register(&HostProfile{}, &HostProfileList{})
}
