/* SPDX-License-Identifier: Apache-2.0 */
/* Copyright(c) 2026 Wind River Systems, Inc. */

package host

import (
	"context"
	"testing"

	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	hostconfigv1 "github.com/wind-river/cloud-platform-deployment-manager/api/hostconfig/v1"
	starlingxv1 "github.com/wind-river/cloud-platform-deployment-manager/api/v1"
)

func hostConfigTestProfile() *starlingxv1.HostProfileSpec {
	return &starlingxv1.HostProfileSpec{
		Base: ptr.To("base-profile"),
		ProfileBaseAttributes: starlingxv1.ProfileBaseAttributes{
			Personality:      ptr.To("controller"),
			ProvisioningMode: ptr.To("static"),
		},
		BoardManagement: &starlingxv1.BMInfo{Type: ptr.To("bmc"), Address: ptr.To("10.0.0.1")},
		Processors: starlingxv1.ProcessorNodeList{
			{Node: 0, Functions: starlingxv1.ProcessorFunctionList{{Function: "platform", Count: 4}}},
		},
		Memory: starlingxv1.MemoryNodeList{
			{Node: 0, Functions: starlingxv1.MemoryFunctionList{
				{Function: "platform", PageSize: "4KB", PageCount: 3072000},
			}},
		},
	}
}

func newHostConfigTestReconciler(t *testing.T, objs ...client.Object) (*HostReconciler, *starlingxv1.Host) {
	t.Helper()
	scheme := runtime.NewScheme()
	if err := starlingxv1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	if err := hostconfigv1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	host := &starlingxv1.Host{ObjectMeta: metav1.ObjectMeta{
		Name: "controller-0", Namespace: "deployment", UID: "host-uid", Generation: 3,
	}}
	host.Status.DeploymentScope = "principal"
	c := fake.NewClientBuilder().WithScheme(scheme).
		WithStatusSubresource(&hostconfigv1.HostConfig{}).
		WithObjects(objs...).Build()
	r := &HostReconciler{}
	r.Client = c
	r.Scheme = scheme
	return r, host
}

func getHostConfig(t *testing.T, r *HostReconciler, host *starlingxv1.Host) *hostconfigv1.HostConfig {
	t.Helper()
	hc := &hostconfigv1.HostConfig{}
	key := types.NamespacedName{Name: host.Name, Namespace: host.Namespace}
	if err := r.Get(context.TODO(), key, hc); err != nil {
		t.Fatalf("get HostConfig: %v", err)
	}
	return hc
}

func TestBuildHostConfigSpec(t *testing.T) {
	if got := BuildHostConfigSpec(nil); got.Processors != nil || got.Personality != nil {
		t.Errorf("nil profile: want empty spec, got %+v", got)
	}

	profile := hostConfigTestProfile()
	spec := BuildHostConfigSpec(profile)
	if len(spec.Processors) != 1 || len(spec.Memory) != 1 {
		t.Fatalf("processors/memory not copied: %+v", spec)
	}
	if spec.Personality == nil || *spec.Personality != "controller" {
		t.Errorf("personality not copied")
	}
	if spec.ProvisioningMode != nil {
		t.Errorf("provisioningMode must never be published")
	}
	if profile.ProvisioningMode == nil || profile.BoardManagement == nil {
		t.Errorf("input profile must not be modified")
	}

	spec.Processors[0].Functions[0].Count = 99
	if profile.Processors[0].Functions[0].Count != 4 {
		t.Errorf("spec must not alias the profile")
	}
}

func TestPublishHostConfig_CreatesOwnedResource(t *testing.T) {
	r, host := newHostConfigTestReconciler(t)
	if err := r.PublishHostConfig(context.TODO(), host, hostConfigTestProfile()); err != nil {
		t.Fatal(err)
	}
	hc := getHostConfig(t, r, host)

	if len(hc.OwnerReferences) != 1 || hc.OwnerReferences[0].Kind != "Host" ||
		hc.OwnerReferences[0].Name != host.Name {
		t.Errorf("owner reference to Host missing: %+v", hc.OwnerReferences)
	}
	if len(hc.Spec.Processors) != 1 {
		t.Errorf("spec not published: %+v", hc.Spec)
	}
	if hc.Status.ObservedGeneration != 3 || hc.Status.DeploymentScope != "principal" {
		t.Errorf("status not mirrored: %+v", hc.Status)
	}
	if hc.Status.LastAppliedToInventory == nil {
		t.Errorf("lastAppliedToInventory not set")
	}
	cond := meta.FindStatusCondition(hc.Status.Conditions, hostconfigv1.ConditionApplied)
	if cond == nil || cond.Status != metav1.ConditionTrue || cond.Reason != hostconfigv1.ReasonConfigurationAccepted {
		t.Errorf("Applied condition wrong: %+v", cond)
	}
}

func TestPublishHostConfig_IdempotentWhenUnchanged(t *testing.T) {
	r, host := newHostConfigTestReconciler(t)
	ctx := context.TODO()
	if err := r.PublishHostConfig(ctx, host, hostConfigTestProfile()); err != nil {
		t.Fatal(err)
	}
	before := getHostConfig(t, r, host)

	if err := r.PublishHostConfig(ctx, host, hostConfigTestProfile()); err != nil {
		t.Fatal(err)
	}
	after := getHostConfig(t, r, host)
	if before.ResourceVersion != after.ResourceVersion {
		t.Errorf("unchanged publish must not write: %s -> %s", before.ResourceVersion, after.ResourceVersion)
	}
}

func TestPublishHostConfig_UpdatesOnChange(t *testing.T) {
	r, host := newHostConfigTestReconciler(t)
	ctx := context.TODO()
	if err := r.PublishHostConfig(ctx, host, hostConfigTestProfile()); err != nil {
		t.Fatal(err)
	}
	before := getHostConfig(t, r, host)

	profile := hostConfigTestProfile()
	profile.Processors[0].Functions[0].Count = 8
	host.Generation = 4
	host.Status.DeploymentScope = "bootstrap"
	if err := r.PublishHostConfig(ctx, host, profile); err != nil {
		t.Fatal(err)
	}
	after := getHostConfig(t, r, host)

	if after.Spec.Processors[0].Functions[0].Count != 8 {
		t.Errorf("spec not updated: %+v", after.Spec.Processors)
	}
	if after.Status.ObservedGeneration != 4 || after.Status.DeploymentScope != "bootstrap" {
		t.Errorf("status not updated: %+v", after.Status)
	}
	if before.ResourceVersion == after.ResourceVersion {
		t.Errorf("changed publish must write")
	}
}

func TestPublishHostConfig_StatusOnlyChange(t *testing.T) {
	r, host := newHostConfigTestReconciler(t)
	ctx := context.TODO()
	if err := r.PublishHostConfig(ctx, host, hostConfigTestProfile()); err != nil {
		t.Fatal(err)
	}
	before := getHostConfig(t, r, host)

	host.Generation = 5
	if err := r.PublishHostConfig(ctx, host, hostConfigTestProfile()); err != nil {
		t.Fatal(err)
	}
	after := getHostConfig(t, r, host)
	if after.Status.ObservedGeneration != 5 {
		t.Errorf("observedGeneration not updated")
	}
	if !after.Status.LastAppliedToInventory.Equal(before.Status.LastAppliedToInventory) {
		t.Errorf("timestamp must not move when the spec is unchanged")
	}
}
