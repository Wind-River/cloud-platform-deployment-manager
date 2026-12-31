/* SPDX-License-Identifier: Apache-2.0 */
/* Copyright(c) 2026 Wind River Systems, Inc. */

package v1

import "testing"

func TestAddressInfo_IsKeyEqual(t *testing.T) {
	tests := []struct {
		name string
		a, b AddressInfo
		want bool
	}{
		{
			name: "addresses match regardless of prefix",
			a:    AddressInfo{Address: "193.34.56.87", Prefix: 1},
			b:    AddressInfo{Address: "193.34.56.87", Prefix: 4},
			want: true,
		},
		{
			name: "addresses differ",
			a:    AddressInfo{Address: "193.34.56.87", Prefix: 1},
			b:    AddressInfo{Address: "193.34.56.89", Prefix: 4},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.a.IsKeyEqual(tt.b); got != tt.want {
				t.Errorf("IsKeyEqual() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRouteInfo_IsKeyEqual(t *testing.T) {
	metric1 := 1
	metric2 := 100
	tests := []struct {
		name string
		a, b RouteInfo
		want bool
	}{
		{
			name: "gateways differ",
			a:    RouteInfo{Interface: "Interface", Network: "11.22.33.44", Prefix: 2, Gateway: "1.1.1.1"},
			b:    RouteInfo{Interface: "Interface", Network: "11.22.33.44", Prefix: 2, Gateway: "1.1.1.2"},
			want: false,
		},
		{
			name: "prefix differs",
			a:    RouteInfo{Interface: "Interface", Network: "11.22.33.44", Prefix: 2},
			b:    RouteInfo{Interface: "Interface", Network: "11.22.33.44", Prefix: 6},
			want: false,
		},
		{
			name: "interface, network, prefix and gateway match, metric differs",
			a:    RouteInfo{Interface: "eth0", Network: "10.0.0.0", Prefix: 8, Gateway: "10.0.0.1", Metric: &metric1},
			b:    RouteInfo{Interface: "eth0", Network: "10.0.0.0", Prefix: 8, Gateway: "10.0.0.1", Metric: &metric2},
			want: true,
		},
		{
			name: "interfaces differ",
			a:    RouteInfo{Interface: "eth0", Network: "10.0.0.0", Prefix: 8, Gateway: "10.0.0.1"},
			b:    RouteInfo{Interface: "eth1", Network: "10.0.0.0", Prefix: 8, Gateway: "10.0.0.1"},
			want: false,
		},
		{
			name: "networks differ",
			a:    RouteInfo{Interface: "eth0", Network: "10.0.0.0", Prefix: 8, Gateway: "10.0.0.1"},
			b:    RouteInfo{Interface: "eth0", Network: "192.168.0.0", Prefix: 8, Gateway: "192.168.0.1"},
			want: false,
		},
		{
			name: "prefixes differ",
			a:    RouteInfo{Interface: "eth0", Network: "10.0.0.0", Prefix: 8, Gateway: "10.0.0.1"},
			b:    RouteInfo{Interface: "eth0", Network: "10.0.0.0", Prefix: 24, Gateway: "10.0.0.1"},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.a.IsKeyEqual(tt.b); got != tt.want {
				t.Errorf("IsKeyEqual() = %v, want %v", got, tt.want)
			}
		})
	}
}
