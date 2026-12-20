// Package i18n localizes user-facing CLI text without changing data output.
package i18n

import "os"

var chinese bool

// EnableChinese selects the fork's locale at process startup.
func EnableChinese() {
	chinese = os.Getenv("MOLE_ZH_DISABLE") == ""
}

// Text selects a display string. Direct renderer calls in tests keep the
// upstream locale unless the application enabled Chinese at startup.
func Text(english, translated string) string {
	if chinese {
		return translated
	}
	return english
}
