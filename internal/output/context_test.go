package output

import (
	"bytes"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/spurintel/cli/internal/spur"
)

func renderContextText(t *testing.T, c spur.IPContext) string {
	t.Helper()
	var b bytes.Buffer
	if err := Render(&b, FormatText, false, c); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func assertContains(t *testing.T, out string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
}

func assertNotContains(t *testing.T, out string, unwanted ...string) {
	t.Helper()
	for _, u := range unwanted {
		if strings.Contains(out, u) {
			t.Errorf("unexpected %q:\n%s", u, out)
		}
	}
}

// The section order follows the app.spur.us result page.
func TestContextReportSectionsAndDetails(t *testing.T) {
	c := sampleContext()
	c.Client.Concentration = &spur.Concentration{City: "Amsterdam", Country: "NL", Density: 0.82, Skew: 6200}
	c.AI = &spur.AIActivity{Operator: "Example AI", Types: []string{"CRAWLER"}}
	c.Tunnels[0].Entries = []string{"192.0.2.1"}
	c.Tunnels[0].Exits = []string{"192.0.2.2"}
	out := renderContextText(t, c)
	previous := -1
	for _, name := range []string{c.IP, "OBSERVED RESIDENTIAL PROXIES (1)", "TUNNEL OPERATOR", "GEO INTELLIGENCE", "DEVICE ACTIVITY"} {
		at := strings.Index(out, name)
		if at <= previous {
			t.Fatalf("missing or unordered section %q:\n%s", name, out)
		}
		previous = at
	}
	assertContains(t, out,
		"8.8.8.8  ANONYMOUS  PROTON_VPN",
		"Tunnel operator     PROTON_VPN",
		"ASN                 15169 · GOOGLE",
		"Organization        GOOGLE LLC",
		"Infrastructure      Datacenter",
		"Risk indicators     TUNNEL, WEB SCRAPING",
		"OXYLABS_PROXY",
		"PROTON_VPN · VPN · anonymous",
		"Services            OPENVPN, WIREGUARD",
		"192.0.2.1", "192.0.2.2",
		"Infrastructure      Mountain View, California, US",
		"Concentration       Amsterdam, NL",
		"Client countries    3",
		"Density             0.82",
		"Skew (km)           6200",
		"Devices             42",
		"Behavior signals    WEB SCRAPING",
		"Device types        DESKTOP, MOBILE",
		"Example AI", "CRAWLER",
	)
	assertNotContains(t, out, "Associations", "Client spread", "true")
}

func TestContextReportEmptyValues(t *testing.T) {
	out := renderContextText(t, spur.IPContext{IP: "192.0.2.1"})
	assertContains(t, out,
		"Tunnel operator     —",
		"Country             —",
		"ASN                 —",
		"Infrastructure      —",
		"Risk indicators     Not detected",
		"OBSERVED RESIDENTIAL PROXIES (0)",
		"No residential proxies observed",
		"Concentration       —",
		"Client countries    —",
		"Density             —",
		"Devices             —",
		"No behavior signals detected",
		"No device types detected",
	)
	// The app has no badge and no tunnel section without tunnel data.
	assertNotContains(t, out, "ANONYMOUS", "■ TUNNEL OPERATOR", "None", "Skew")
	if first := strings.SplitN(out, "\n", 2)[0]; first != "192.0.2.1" {
		t.Errorf("header = %q", first)
	}
}

func TestContextReportTunnels(t *testing.T) {
	out := renderContextText(t, spur.IPContext{IP: "192.0.2.1", Tunnels: []spur.TunnelEntry{
		{Operator: "ASTRILL_VPN", Type: "VPN", Anonymous: true},
		{Type: "VPN"},
	}})
	assertContains(t, out,
		"192.0.2.1  ANONYMOUS  ASTRILL_VPN",
		"Tunnel operator     ASTRILL_VPN",
		"ASTRILL_VPN · VPN · anonymous",
		"Unattributed · VPN · not anonymous",
	)
	assertNotContains(t, out, "true")
}

func TestContextReportNonAnonymousTunnel(t *testing.T) {
	out := renderContextText(t, spur.IPContext{IP: "192.0.2.1", Tunnels: []spur.TunnelEntry{
		{Operator: "EXAMPLE_VPN", Type: "VPN"},
	}})
	if first := strings.SplitN(out, "\n", 2)[0]; first != "192.0.2.1  EXAMPLE_VPN" {
		t.Errorf("header = %q", first)
	}
}

func TestContextReportOrganizationMatchingAS(t *testing.T) {
	c := sampleContext()
	c.Organization = c.AS.Organization
	assertNotContains(t, renderContextText(t, c), "Organization")
}

func TestContextReportRespectsWidth(t *testing.T) {
	c := sampleContext()
	c.IP = "2001:db8:1234:5678:abcd:abcd:abcd:abcd"
	c.AS.Organization = strings.Repeat("長い名前", 30)
	c.Infrastructure = strings.Repeat("LONG_INFRASTRUCTURE_", 8)
	c.Tunnels[0].Operator = strings.Repeat("LONG_OPERATOR_", 15)
	for _, width := range []int{24, 39, 40, 56, 80, 110} {
		var b bytes.Buffer
		if err := renderIPContext(&b, NewStyles(&b, true), width, c); err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(b.String(), "\n") {
			if got := ansi.StringWidth(line); got > width {
				t.Errorf("width %d: line has %d columns: %q", width, got, line)
			}
		}
	}
}
