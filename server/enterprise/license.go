// Sticky Pigeon changes Copyright (c) 2026 Sticky Pigeon contributors.
// This file is part of a fork of mattermost-plugin-calls and is licensed under
// the GNU Affero General Public License v3.0 or later. See LICENSE.txt.

package enterprise

import (
	"github.com/mattermost/mattermost/server/public/model"
)

type LicensePluginAPI interface {
	GetLicense() *model.License
	GetConfig() *model.Config
}

// LicenseChecker reports which features are enabled. In this fork the answers
// are fixed and do not depend on the server licence.
type LicenseChecker struct {
	api LicensePluginAPI
}

func NewLicenseChecker(api LicensePluginAPI) *LicenseChecker {
	return &LicenseChecker{
		api,
	}
}

// RTCDAllowed returns false: the external rtcd service is not enabled.
func (e *LicenseChecker) RTCDAllowed() bool {
	return false
}

// RecordingsAllowed returns false: call recordings are not enabled.
func (e *LicenseChecker) RecordingsAllowed() bool {
	return false
}

// TranscriptionsAllowed returns false: call transcriptions are not enabled.
func (e *LicenseChecker) TranscriptionsAllowed() bool {
	return false
}

// HostControlsAllowed returns true: host controls are always enabled.
func (e *LicenseChecker) HostControlsAllowed() bool {
	return true
}

// GroupCallsAllowed returns true: group calls are always enabled.
func (e *LicenseChecker) GroupCallsAllowed() bool {
	return true
}
