/* SPDX-License-Identifier: Apache-2.0 */
/* Copyright(c) 2026 Wind River Systems, Inc. */
package v1

import (
	"context"
	"fmt"

	hostconfigv1 "github.com/wind-river/cloud-platform-deployment-manager/api/hostconfig/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

// log is for logging in this package.
var hostconfiglog = logf.Log.WithName("hostconfig-resource")

// SetupHostConfigWebhookWithManager registers the HostConfig webhooks with the manager.
func SetupHostConfigWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr).
		For(&hostconfigv1.HostConfig{}).
		WithDefaulter(&HostConfigCustomDefaulter{}).
		WithValidator(&HostConfigCustomValidator{}).
		Complete()
}

// +kubebuilder:webhook:path=/mutate-starlingx-windriver-com-v1-hostconfig,mutating=true,failurePolicy=fail,sideEffects=None,groups=starlingx.windriver.com,resources=hostconfigs,verbs=create;update,versions=v1,name=mhostconfig.kb.io,admissionReviewVersions=v1,timeoutSeconds=30

// HostConfigCustomDefaulter sets defaults on HostConfig resources.
type HostConfigCustomDefaulter struct{}

var _ webhook.CustomDefaulter = &HostConfigCustomDefaulter{}

// Default implements webhook.CustomDefaulter so a webhook will be registered for the type.
// HostConfig is a computed output written only by the controller, so there
// are no defaults to apply.
func (d *HostConfigCustomDefaulter) Default(ctx context.Context, obj runtime.Object) error {
	hostConfig, ok := obj.(*hostconfigv1.HostConfig)
	if !ok {
		return fmt.Errorf("expected a HostConfig object but got %T", obj)
	}
	hostconfiglog.Info("default", "name", hostConfig.Name)
	return nil
}

// +kubebuilder:webhook:verbs=create;update,path=/validate-starlingx-windriver-com-v1-hostconfig,mutating=false,failurePolicy=fail,sideEffects=None,groups=starlingx.windriver.com,resources=hostconfigs,versions=v1,name=vhostconfig.kb.io,admissionReviewVersions=v1,timeoutSeconds=30

// HostConfigCustomValidator validates HostConfig resources.
type HostConfigCustomValidator struct{}

var _ webhook.CustomValidator = &HostConfigCustomValidator{}

// ValidateCreate implements webhook.CustomValidator so a webhook will be registered for the type.
func (v *HostConfigCustomValidator) ValidateCreate(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	hostConfig, ok := obj.(*hostconfigv1.HostConfig)
	if !ok {
		return nil, fmt.Errorf("expected a HostConfig object but got %T", obj)
	}
	hostconfiglog.Info("validate create", "name", hostConfig.Name)
	return nil, nil
}

// ValidateUpdate implements webhook.CustomValidator so a webhook will be registered for the type.
func (v *HostConfigCustomValidator) ValidateUpdate(ctx context.Context, oldObj, newObj runtime.Object) (admission.Warnings, error) {
	hostConfig, ok := newObj.(*hostconfigv1.HostConfig)
	if !ok {
		return nil, fmt.Errorf("expected a HostConfig object but got %T", newObj)
	}
	hostconfiglog.Info("validate update", "name", hostConfig.Name)
	return nil, nil
}

// ValidateDelete implements webhook.CustomValidator so a webhook will be registered for the type.
func (v *HostConfigCustomValidator) ValidateDelete(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	hostConfig, ok := obj.(*hostconfigv1.HostConfig)
	if !ok {
		return nil, fmt.Errorf("expected a HostConfig object but got %T", obj)
	}
	hostconfiglog.Info("validate delete", "name", hostConfig.Name)
	return nil, nil
}
