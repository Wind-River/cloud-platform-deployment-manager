/* SPDX-License-Identifier: Apache-2.0 */
/* Copyright(c) 2026 Wind River Systems, Inc. */

package host

import (
	"context"
	"time"

	perrors "github.com/pkg/errors"
	"k8s.io/apimachinery/pkg/api/equality"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	hostconfigv1 "github.com/wind-river/cloud-platform-deployment-manager/api/hostconfig/v1"
	starlingxv1 "github.com/wind-river/cloud-platform-deployment-manager/api/v1"
)

// appliedMessage is the message of the Applied condition once System Inventory
// accepted the merged configuration.
const appliedMessage = "Merged configuration successfully applied to system inventory"

// BuildHostConfigSpec derives the HostConfig content from the composite
// profile of a host (the HostProfile chain merged with the Host overrides).
// System Inventory is not read.  Board management and provisioningMode are
// never published.  The returned spec does not share memory with the profile.
func BuildHostConfigSpec(profile *starlingxv1.HostProfileSpec) hostconfigv1.HostConfigSpec {
	if profile == nil {
		return hostconfigv1.HostConfigSpec{}
	}
	p := profile.DeepCopy()
	spec := hostconfigv1.HostConfigSpec{
		Processors:            p.Processors,
		Memory:                p.Memory,
		ProfileBaseAttributes: p.ProfileBaseAttributes,
		Storage:               p.Storage,
		Interfaces:            p.Interfaces,
		Addresses:             p.Addresses,
		Routes:                p.Routes,
	}
	spec.ProvisioningMode = nil
	return spec
}

// PublishHostConfig creates or updates the HostConfig of a host so that it
// holds the merged configuration System Inventory has just accepted, and sets
// its Applied condition to True.  It must only be called after the
// configuration was applied successfully.  Nothing is written when the
// published content is already current, so consumers only receive watch events
// for real changes.
func (r *HostReconciler) PublishHostConfig(ctx context.Context, instance *starlingxv1.Host, profile *starlingxv1.HostProfileSpec) error {
	spec := BuildHostConfigSpec(profile)

	hc := &hostconfigv1.HostConfig{}
	key := types.NamespacedName{Name: instance.Name, Namespace: instance.Namespace}
	err := r.Get(ctx, key, hc)
	switch {
	case errors.IsNotFound(err):
		hc = &hostconfigv1.HostConfig{
			ObjectMeta: metav1.ObjectMeta{Name: instance.Name, Namespace: instance.Namespace},
			Spec:       spec,
		}
		// The owner reference ties the HostConfig to the Host: when the Host
		// CR is deleted, the Kubernetes garbage collector removes the
		// HostConfig, so no explicit delete is needed.  The HostConfig has no
		// finalizer, so it never blocks the deletion of the Host.
		if err := controllerutil.SetControllerReference(instance, hc, r.Scheme); err != nil {
			return perrors.Wrap(err, "failed to set HostConfig owner reference")
		}
		if err := r.Create(ctx, hc); err != nil {
			return perrors.Wrap(err, "failed to create HostConfig")
		}
		logHost.Info("created HostConfig", "name", hc.Name)
	case err != nil:
		return perrors.Wrap(err, "failed to get HostConfig")
	case !equality.Semantic.DeepEqual(hc.Spec, spec):
		base := hc.DeepCopy()
		hc.Spec = spec
		if err := r.Patch(ctx, hc, client.MergeFrom(base)); err != nil {
			return perrors.Wrap(err, "failed to update HostConfig")
		}
		logHost.Info("updated HostConfig", "name", hc.Name)
	}

	return r.patchHostConfigStatus(ctx, instance, hc)
}

// patchHostConfigStatus marks the spec of hc as accepted by System Inventory.
// The status is only written when it changes.
func (r *HostReconciler) patchHostConfigStatus(ctx context.Context, instance *starlingxv1.Host, hc *hostconfigv1.HostConfig) error {
	base := hc.DeepCopy()
	status := &hc.Status

	changed := false
	if status.ObservedGeneration != instance.Generation {
		status.ObservedGeneration = instance.Generation
		changed = true
	}
	if status.DeploymentScope != instance.Status.DeploymentScope {
		status.DeploymentScope = instance.Status.DeploymentScope
		changed = true
	}

	// The timestamp records when the spec was accepted, so it is refreshed
	// only on the transition to Applied=True or when the spec changed.
	wasApplied := meta.IsStatusConditionTrue(status.Conditions, hostconfigv1.ConditionApplied)
	if !wasApplied || status.LastAppliedToInventory == nil || specChangedSinceApplied(hc) {
		status.LastAppliedToInventory = ptr.To(metav1.NewTime(time.Now()))
		changed = true
	}

	if meta.SetStatusCondition(&status.Conditions, metav1.Condition{
		Type:               hostconfigv1.ConditionApplied,
		Status:             metav1.ConditionTrue,
		Reason:             hostconfigv1.ReasonConfigurationAccepted,
		Message:            appliedMessage,
		ObservedGeneration: hc.Generation,
	}) {
		changed = true
	}

	if !changed {
		return nil
	}
	if err := r.Status().Patch(ctx, hc, client.MergeFrom(base)); err != nil {
		return perrors.Wrap(err, "failed to patch HostConfig status")
	}
	return nil
}

// specChangedSinceApplied reports whether the spec was modified after the
// Applied condition was last set, that is, the spec is newer than the last
// accepted configuration.  A spec edit bumps metadata.generation, and the
// condition records the HostConfig generation it was set for.
func specChangedSinceApplied(hc *hostconfigv1.HostConfig) bool {
	cond := meta.FindStatusCondition(hc.Status.Conditions, hostconfigv1.ConditionApplied)
	return cond == nil || cond.ObservedGeneration != hc.Generation
}
