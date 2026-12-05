package gemini

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/pankaj28843/cdp-cli/internal/testsupport"
)

func TestGeminiModePickerInstalled(t *testing.T) {
	binary := os.Getenv("CDP_GEMINI_COMPLETION_INSTALLED_BINARY")
	if binary == "" {
		t.Skip("requires an installed cdp executable")
	}
	browser := testsupport.NewInstalledBrowser(t, binary)
	body, _ := json.Marshal(`
<button aria-label="Open mode picker, currently Hydrogen" aria-controls="modes" aria-expanded="true">Open</button>
<div role="menu" id="modes">
  <div role="menuitemradio">Auto<br>Adapts to your needs</div>
  <div role="menuitemradio" data-test-id="bard-mode-option-hydrogen">Everyday help<br>4 Hydrogen</div>
  <div role="menuitemradio" data-test-id="bard-mode-option-neon">Deeper analysis<br>4 Neon</div>
  <div role="menuitemradio" data-test-id="bard-mode-option-upsell-ultra">Code &amp; complex work<br>4 Carbon</div>
  <div role="menuitemradio" aria-disabled="true">Unavailable</div>
  <div role="menuitem" aria-haspopup="true">Thinking level</div>
</div>
<div role="menuitem">Unrelated</div>`)
	browser.Eval(t, "document.body.innerHTML = "+string(body)+"; true", nil)
	var observation capabilityObservation
	browser.Eval(t, capabilityExpression, &observation)
	want := []string{"Auto\nAdapts to your needs", "Everyday help\n4 Hydrogen", "Deeper analysis\n4 Neon"}
	if !observation.MenuOpen || !reflect.DeepEqual(observation.ModeOptions, want) {
		t.Fatalf("mode options = %q, want %q", observation.ModeOptions, want)
	}

	for _, tc := range []struct {
		requested, readback string
	}{
		{"Everyday help", "Hydrogen"},
		{"Hydrogen", "Hydrogen"},
		{"Deeper analysis", "Neon"},
		{"Neon", "Neon"},
		{"Carbon", ""},
		{"Thinking level", ""},
		{"Unavailable", ""},
	} {
		var option struct {
			MatchCount int    `json:"match_count"`
			Readback   string `json:"readback"`
		}
		browser.Eval(t, modeSelectionExpression(tc.requested), &option)
		matches := 0
		if tc.readback != "" {
			matches = 1
		}
		if option.MatchCount != matches || option.Readback != tc.readback {
			t.Fatalf("requested %q: got %+v, want %d %q options", tc.requested, option, matches, tc.readback)
		}
	}
}
