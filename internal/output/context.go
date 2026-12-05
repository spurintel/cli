package output

import (
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/spurintel/cli/internal/spur"
)

// renderIPContext follows the IP result page on app.spur.us: a header with the
// anonymity badge and operator tags, an overview, then Observed Residential
// Proxies, Tunnel Operator, Geo Intelligence, and Device Activity. History,
// maps, and tag metadata are omitted because the context response does not
// carry them.
func renderIPContext(w io.Writer, s Styles, width int, c spur.IPContext) error {
	width = max(1, min(80, width))
	var b strings.Builder
	line := func(text string) { fmt.Fprintln(&b, ansi.Wrap(text, width, "")) }
	row := func(key string, value any) { writeReportRow(&b, s, width, key, value) }
	section := func(name string) { fmt.Fprintln(&b); line(s.Title.Render("■ " + name)) }
	note := func(text string) { line(s.Empty.Render(text)) }

	// Header. Like the app, no badge appears without an anonymous tunnel: an
	// empty tunnel list is not a safety verdict.
	header := []string{s.Title.Render(c.IP)}
	anonymous := false
	for _, t := range c.Tunnels {
		anonymous = anonymous || t.Anonymous
	}
	if anonymous {
		header = append(header, s.Warning.Render("ANONYMOUS"))
	}
	for _, op := range tunnelOperators(c.Tunnels) {
		header = append(header, s.Value.Render(op))
	}
	line(strings.Join(header, "  "))
	fmt.Fprintln(&b)

	asn := ""
	if c.AS.Number != 0 {
		asn = fmt.Sprintf("%d", c.AS.Number)
		if c.AS.Organization != "" {
			asn += " · " + c.AS.Organization
		}
	}
	row("Tunnel operator", or(strings.Join(tunnelOperators(c.Tunnels), ", "), dash))
	row("Country", or(c.Location.Country, dash))
	row("ASN", or(asn, dash))
	if c.Organization != "" && c.Organization != c.AS.Organization {
		row("Organization", c.Organization)
	}
	row("Infrastructure", or(titleCase(c.Infrastructure), dash))
	if len(c.Services) > 0 {
		row("Services", c.Services)
	}
	row("Risk indicators", or(enumLabels(c.Risks), "Not detected"))

	section(fmt.Sprintf("OBSERVED RESIDENTIAL PROXIES (%d)", len(c.Client.Proxies)))
	if len(c.Client.Proxies) == 0 {
		note("No residential proxies observed")
	}
	for _, p := range c.Client.Proxies {
		line(s.Value.Render(p))
	}

	if len(c.Tunnels) > 0 {
		section("TUNNEL OPERATOR")
		for _, t := range c.Tunnels {
			line(s.Value.Render(tunnelSummary(t)))
			if len(t.Entries) > 0 {
				row("Entry IPs", t.Entries)
			}
			if len(t.Exits) > 0 {
				row("Exit IPs", t.Exits)
			}
		}
	}
	section("GEO INTELLIGENCE")
	row("Infrastructure", or(joinNonEmpty(c.Location.City, c.Location.State, c.Location.Country), dash))
	if con := c.Client.Concentration; con != nil {
		row("Concentration", or(joinNonEmpty(con.City, con.State, con.Country), dash))
		row("Client countries", positive(c.Client.Countries))
		row("Density", con.Density)
		row("Skew (km)", con.Skew)
	} else {
		row("Concentration", placeholder(dash))
		row("Client countries", positive(c.Client.Countries))
		row("Density", placeholder(dash))
	}

	section("DEVICE ACTIVITY")
	row("Devices", positive(c.Client.Count))
	if len(c.Client.Behaviors) > 0 {
		row("Behavior signals", enumLabels(c.Client.Behaviors))
	} else {
		note("No behavior signals detected")
	}
	if len(c.Client.Types) > 0 {
		row("Device types", c.Client.Types)
	} else {
		note("No device types detected")
	}
	if c.AI != nil {
		row("AI operator", or(c.AI.Operator, dash))
		row("AI activity", or(c.AI.Types, dash))
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// dash marks a missing value, as the app does.
const dash = "—"

// or substitutes a muted placeholder for an empty string or list.
func or[T string | []string](v T, text string) any {
	if len(v) == 0 {
		return placeholder(text)
	}
	return v
}

// positive shows a zero count as missing. The API returns 0 for client
// metrics it has no data for, and the app shows those as a dash.
func positive(n int) any {
	if n <= 0 {
		return placeholder(dash)
	}
	return n
}

// tunnelOperators lists the distinct named operators, in response order.
func tunnelOperators(tunnels []spur.TunnelEntry) []string {
	var ops []string
	seen := map[string]bool{}
	for _, t := range tunnels {
		if t.Operator != "" && !seen[t.Operator] {
			seen[t.Operator] = true
			ops = append(ops, t.Operator)
		}
	}
	return ops
}

// tunnelSummary describes one tunnel on a single line, for example
// "ASTRILL_VPN · VPN · anonymous". An empty operator is still a tunnel.
func tunnelSummary(t spur.TunnelEntry) string {
	parts := []string{"Unattributed"}
	if t.Operator != "" {
		parts[0] = t.Operator
	}
	if t.Type != "" {
		parts = append(parts, t.Type)
	}
	if t.Anonymous {
		parts = append(parts, "anonymous")
	} else {
		parts = append(parts, "not anonymous")
	}
	return strings.Join(parts, " · ")
}

// enumLabels shows enum values as the app labels them: WEB_SCRAPING becomes
// "WEB SCRAPING".
func enumLabels(values []string) []string {
	out := make([]string, len(values))
	for i, v := range values {
		out[i] = strings.ReplaceAll(v, "_", " ")
	}
	return out
}

// titleCase turns an enum such as IN_FLIGHT_WIFI into "In flight wifi".
func titleCase(v string) string {
	if v == "" {
		return ""
	}
	v = strings.ToLower(strings.ReplaceAll(v, "_", " "))
	return strings.ToUpper(v[:1]) + v[1:]
}

func joinNonEmpty(parts ...string) string {
	var nonempty []string
	for _, part := range parts {
		if part != "" {
			nonempty = append(nonempty, part)
		}
	}
	return strings.Join(nonempty, ", ")
}
