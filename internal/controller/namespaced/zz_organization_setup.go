// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	organization "github.com/wildbitca/provider-upjet-sentry/internal/controller/namespaced/organization/organization"
	organizationauthtoken "github.com/wildbitca/provider-upjet-sentry/internal/controller/namespaced/organization/organizationauthtoken"
	organizationcodemapping "github.com/wildbitca/provider-upjet-sentry/internal/controller/namespaced/organization/organizationcodemapping"
	organizationdatascrubbing "github.com/wildbitca/provider-upjet-sentry/internal/controller/namespaced/organization/organizationdatascrubbing"
	organizationmember "github.com/wildbitca/provider-upjet-sentry/internal/controller/namespaced/organization/organizationmember"
	organizationrepository "github.com/wildbitca/provider-upjet-sentry/internal/controller/namespaced/organization/organizationrepository"
	organizationsettings "github.com/wildbitca/provider-upjet-sentry/internal/controller/namespaced/organization/organizationsettings"
	organizationusermapping "github.com/wildbitca/provider-upjet-sentry/internal/controller/namespaced/organization/organizationusermapping"
)

// Setup_organization creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup_organization(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		organization.Setup,
		organizationauthtoken.Setup,
		organizationcodemapping.Setup,
		organizationdatascrubbing.Setup,
		organizationmember.Setup,
		organizationrepository.Setup,
		organizationsettings.Setup,
		organizationusermapping.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupGated_organization creates all controllers with the supplied logger and adds them to
// the supplied manager gated.
func SetupGated_organization(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		organization.SetupGated,
		organizationauthtoken.SetupGated,
		organizationcodemapping.SetupGated,
		organizationdatascrubbing.SetupGated,
		organizationmember.SetupGated,
		organizationrepository.SetupGated,
		organizationsettings.SetupGated,
		organizationusermapping.SetupGated,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupWebhookWithManager_organization registers conversion webhooks for all resource kinds in the group.
func SetupWebhookWithManager_organization(mgr ctrl.Manager) error {
	for _, setup := range []func(ctrl.Manager) error{
		organization.SetupWebhookWithManager,
		organizationauthtoken.SetupWebhookWithManager,
		organizationcodemapping.SetupWebhookWithManager,
		organizationdatascrubbing.SetupWebhookWithManager,
		organizationmember.SetupWebhookWithManager,
		organizationrepository.SetupWebhookWithManager,
		organizationsettings.SetupWebhookWithManager,
		organizationusermapping.SetupWebhookWithManager,
	} {
		if err := setup(mgr); err != nil {
			return err
		}
	}
	return nil
}
