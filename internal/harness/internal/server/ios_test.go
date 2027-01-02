package server

import (
	"slices"
	"testing"
)

// A quick iPhone refresh needs nobody to set the phone's proxy, and takes
// the scenarios every profile must have of its own.
func TestIOSQuickScenarios(t *testing.T) {
	quick := IOSQuickScenarios()
	names := make([]string, 0, len(quick))

	for _, p := range quick {
		names = append(names, p.Scenario.Name)

		if p.Scenario.Proxy != "" || p.Scenario.UnsupportedOnIOS() != "" {
			t.Errorf("%s: proxy %q, unsupported on the iPhone %q", p.Scenario.Name, p.Scenario.Proxy, p.Scenario.UnsupportedOnIOS())
		}
	}

	for _, want := range []string{DefaultScenario.Name, "http1", Kinds.Name, H3Discovery.Name, H3Page.Name} {
		if !slices.Contains(names, want) {
			t.Errorf("no %s among %v", want, names)
		}
	}
}

// TestNameListsNameScenarios keeps the scenario lists held as names to
// scenarios that exist: a misspelled TimedScenarios entry would otherwise
// leave that scenario captured under load.
func TestNameListsNameScenarios(t *testing.T) {
	for _, name := range slices.Concat(iosCORSOrder, iosAutomationMatches, iosSafariOnly, TimedScenarios) {
		if _, err := ScenarioByName(name); err != nil {
			t.Error(err)
		}
	}

	if Redirects2.AutomationDiffersOnIOS() == "" || Kinds.AutomationDiffersOnIOS() == "" || DefaultScenario.AutomationDiffersOnIOS() != "" {
		t.Errorf("AutomationDiffersOnIOS: redirects2 %q, kinds %q, page %q", Redirects2.AutomationDiffersOnIOS(), Kinds.AutomationDiffersOnIOS(), DefaultScenario.AutomationDiffersOnIOS())
	}
}
