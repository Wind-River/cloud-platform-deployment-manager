/* SPDX-License-Identifier: Apache-2.0 */
/* Copyright(c) 2026 Wind River Systems, Inc. */
package v1

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	hostconfigv1 "github.com/wind-river/cloud-platform-deployment-manager/api/hostconfig/v1"
	starlingxv1 "github.com/wind-river/cloud-platform-deployment-manager/api/v1"
)

var _ = Describe("HostConfigWebhook", func() {
	obj := &hostconfigv1.HostConfig{}

	It("defaulter accepts a HostConfig", func() {
		Expect((&HostConfigCustomDefaulter{}).Default(ctx, obj)).To(Succeed())
	})

	It("defaulter rejects a wrong type", func() {
		Expect((&HostConfigCustomDefaulter{}).Default(ctx, &starlingxv1.Host{})).ToNot(Succeed())
	})

	It("validator accepts create, update and delete", func() {
		v := &HostConfigCustomValidator{}
		_, err := v.ValidateCreate(ctx, obj)
		Expect(err).ToNot(HaveOccurred())
		_, err = v.ValidateUpdate(ctx, obj, obj)
		Expect(err).ToNot(HaveOccurred())
		_, err = v.ValidateDelete(ctx, obj)
		Expect(err).ToNot(HaveOccurred())
	})

	It("validator rejects a wrong type", func() {
		v := &HostConfigCustomValidator{}
		wrong := &starlingxv1.Host{}
		_, err := v.ValidateCreate(ctx, wrong)
		Expect(err).To(HaveOccurred())
		_, err = v.ValidateUpdate(ctx, wrong, wrong)
		Expect(err).To(HaveOccurred())
		_, err = v.ValidateDelete(ctx, wrong)
		Expect(err).To(HaveOccurred())
	})
})
