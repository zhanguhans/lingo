package common

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func preserveSiteIdentityState(t *testing.T) {
	t.Helper()

	OptionMapRWMutex.Lock()
	originalSystemName := SystemName
	originalLogo := Logo
	originalOptionMap := OptionMap
	originalSiteNameOverride := siteNameOverride
	originalSiteLogoOverride := siteLogoOverride
	SystemName = "Administrator Site"
	Logo = "/admin-logo.svg"
	OptionMap = map[string]string{
		"SystemName": SystemName,
		"Logo":       Logo,
	}
	siteNameOverride = ""
	siteLogoOverride = ""
	OptionMapRWMutex.Unlock()

	t.Cleanup(func() {
		OptionMapRWMutex.Lock()
		SystemName = originalSystemName
		Logo = originalLogo
		OptionMap = originalOptionMap
		siteNameOverride = originalSiteNameOverride
		siteLogoOverride = originalSiteLogoOverride
		OptionMapRWMutex.Unlock()
	})
}

func TestApplySiteIdentityOverridesUsesDeploymentBranding(t *testing.T) {
	preserveSiteIdentityState(t)
	t.Setenv("SITE_NAME", " Lingo ")
	t.Setenv("SITE_LOGO", " /lingo-mark.svg ")

	initSiteIdentityOverrides()
	ApplySiteIdentityOverrides()

	require.True(t, HasSiteNameOverride())
	require.True(t, HasSiteLogoOverride())
	require.Equal(t, "Lingo", SystemName)
	require.Equal(t, "/lingo-mark.svg", Logo)
	require.Equal(t, "Lingo", OptionMap["SystemName"])
	require.Equal(t, "/lingo-mark.svg", OptionMap["Logo"])
}

func TestApplySiteIdentityOverridesPreservesAdministratorValues(t *testing.T) {
	preserveSiteIdentityState(t)
	t.Setenv("SITE_NAME", "")
	t.Setenv("SITE_LOGO", "")

	initSiteIdentityOverrides()
	ApplySiteIdentityOverrides()

	require.False(t, HasSiteNameOverride())
	require.False(t, HasSiteLogoOverride())
	require.Equal(t, "Administrator Site", SystemName)
	require.Equal(t, "/admin-logo.svg", Logo)
}
