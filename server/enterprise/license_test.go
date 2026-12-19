// Sticky Pigeon changes Copyright (c) 2026 Sticky Pigeon contributors.
// Licensed under the GNU Affero General Public License v3.0 or later.

package enterprise

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLicenseChecker(t *testing.T) {
	c := NewLicenseChecker(nil)
	require.True(t, c.GroupCallsAllowed())
	require.True(t, c.HostControlsAllowed())
	require.False(t, c.RecordingsAllowed())
	require.False(t, c.TranscriptionsAllowed())
	require.False(t, c.RTCDAllowed())
}
