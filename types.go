package common

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"

	O "github.com/sagernet/sing-box/option"
)

const SINGBOX = "sing-box"

// Feature flags for Lantern clients. These should correspond directly with
// the feature names on the Unleash server at https://unleash.lantr.net/projects/default/features
// These are also exposed to the frontend/Flutter side via the same keys.
const (
	// Whether or not client-side traces should be enabled.
	TRACES = "otel.traces"

	// Whether or not client-side metrics should be enabled.
	METRICS = "otel.metrics"

	// Whether or not client-side logs should be enabled.
	LOGS = "otel.logs"

	// Whether or not users should have the option to launch private servers on GCP.
	GCP = "private.gcp"

	// Whether or not the client should run the unbounded widget proxy.
	UNBOUNDED = "unbounded"
)

// Client capabilities, advertised in ConfigRequest.Capabilities, let the server
// enable optional behavior per-client — capability negotiation instead of
// version sniffing.
const (
	// CapabilityNonSelectableOutbounds: the client honors
	// ConfigResponse.NonSelectableOutbounds (merges those outbounds into its box
	// config but keeps them out of the proxy-selection groups). The server gates
	// infrastructure outbounds like the proxyless download_detour on this, so an
	// older client can't surface one as a selectable proxy and route traffic
	// through it.
	CapabilityNonSelectableOutbounds = "non_selectable_outbounds"

	// CapabilityOutboundEvaluation indicates support for configuring and running the outbound-eval service.
	CapabilityOutboundEvaluation = "outbound_evaluation"

	// CapabilityTransportModules: the client can install and run a signed
	// transport-module bundle delivered in its config, and verifies it against a
	// compiled-in key.
	//
	// Needed because ConfigRequest.Modules cannot carry this by itself: it is
	// omitted when empty, so a client that supports modules but holds none looks
	// on the wire exactly like a client that cannot use them at all. Without the
	// capability the server would have to guess, and guessing wrong means either
	// never bootstrapping a client's first module or sending every client a
	// module-bearing outbound it will silently skip — with the module's bytes,
	// which are the expensive part, attached.
	CapabilityTransportModules = "transport_modules"

	// CapabilityIPv6: the client has verified it has a working IPv6 route to
	// the internet and can dial an IPv6-only endpoint.
	//
	// Some proxy tracks provision VPS routes with only an IPv6 address, never
	// a v4 fallback, so the server gates those routes on this capability — a
	// client that hasn't confirmed IPv6 reachability would otherwise be
	// handed an address it can never dial. A client should only advertise
	// this after an actual reachability check (e.g. a probe dial), not just
	// because its OS or network stack has an IPv6 interface configured: an
	// IPv6-capable OS on a v4-only network still cannot reach a v6-only
	// route.
	CapabilityIPv6 = "ipv6"

	// CapabilityUnboundedTuning: the client's Unbounded outbound accepts a
	// "tuning" option, a map of named overrides for pion's ICE, DTLS and SCTP
	// defaults, and ignores keys it doesn't recognize.
	//
	// The server sends tuning only to clients advertising this. sing-box
	// rejects unknown outbound fields, so a client that predates the option
	// would fail to load the whole outbound. Once a client has the option, new
	// tuning keys need no further capability: an older client skips them.
	CapabilityUnboundedTuning = "unbounded_tuning"

	// CapabilityUnboundedDirectExit: the client's Unbounded outbound accepts a
	// "direct_exit" option, which tells it to reach volunteers that exit
	// traffic themselves rather than through the egress server
	// (lantern-box#454). As with CapabilityUnboundedTuning, sing-box rejects
	// unknown outbound fields, so the server sends direct_exit only to
	// clients advertising this.
	CapabilityUnboundedDirectExit = "unbounded_direct_exit"

	// CapabilityUnboundedDirectExitObfs: the client takes only obfuscated
	// direct exits (Salamander-keyed Hysteria2, broflake's DirectExitObfs
	// genesis), and its "direct_exit" option accepts a "pool_allowlist"
	// rule set, so it sends a pool exit only the destinations that exit
	// admits. The server sends that direct_exit only to clients advertising
	// this. A client with just CapabilityUnboundedDirectExit can't use the
	// obfuscated exits and would fail to load the new field.
	CapabilityUnboundedDirectExitObfs = "unbounded_direct_exit_obfs"

	// CapabilityOutlineSmartDialer: the client's outline (proxyless) outbound
	// accepts the server's smart-dialer config and retries a failed strategy
	// search (lantern-box#433). Earlier clients reject every config with
	// "unknown field dialeroptions", so the server sends the proxyless
	// download_detour only to clients advertising this.
	CapabilityOutlineSmartDialer = "outline_smart_dialer"

	// CapabilityECHOuterServerName: the client's TLS options accept
	// ech.outer_server_name with utls enabled (naive outbounds reject it), which
	// sends that name as the outer SNI in place of the ECHConfig's public_name.
	// Earlier clients can't, and Cloudflare's public_name is blocked in some
	// regions, so the server assigns Cloudflare-fronted tracks only to clients
	// advertising this.
	CapabilityECHOuterServerName = "ech_outer_server_name"

	// CapabilityLocalizedLocations: the client replaces the Country and City it
	// holds for an outbound tag when a config changes them, so the server sends
	// them in ConfigRequest.Locale's language instead of English. Earlier clients
	// keep the first names they saw, so localizing theirs lists a country twice.
	CapabilityLocalizedLocations = "localized_locations"

	// CapabilityProxylessProbeGroups: the client runs the ProxylessProbes in a
	// ConfigResponse, each a group of strategies, and reports each group in its
	// next ConfigRequest.ProxylessProbeResults. Development builds that
	// advertise "proxyless_probes" ran an earlier shape, one fetch per probe,
	// and must not be sent this one.
	CapabilityProxylessProbeGroups = "proxyless_probe_groups"

	// CapabilityProxylessProbeControlNetwork: the client honors
	// ProxylessProbe.ControlNetwork. Earlier clients ignore it and fetch the
	// control over Network, so the server sends probes that set it only to
	// clients advertising this.
	CapabilityProxylessProbeControlNetwork = "proxyless_probe_control_network"

	// CapabilityProxylessProbeAddressHost: the client honors
	// ProxylessProbe.AddressHost. Earlier clients ignore it and connect to the
	// URL's own address, so the server sends probes that set it only to clients
	// advertising this.
	CapabilityProxylessProbeAddressHost = "proxyless_probe_address_host"

	// CapabilityProxylessProbeQUICStep: the client can run
	// ProxylessProbeStrategyQUICStep. The server leaves that strategy out of
	// probes for clients not advertising this.
	CapabilityProxylessProbeQUICStep = "proxyless_probe_quicstep"
)

type ServerLocation struct {
	Country     string  `json:"country,omitempty"`
	City        string  `json:"city,omitempty"`
	Latitude    float32 `json:"latitude,omitempty"`
	Longitude   float32 `json:"longitude,omitempty"`
	CountryCode string  `json:"country_code,omitempty"`
}

type OTEL struct {
	Endpoint         string            `json:"endpoint,omitempty"`
	Headers          map[string]string `json:"headers,omitempty"`
	TracesSampleRate float64           `json:"sample_rate,omitempty"`
	MetricsInterval  int               `json:"metrics_interval,omitempty"`
}

// Map of outbound tag strings to server locations
type OutboundLocations map[string]*ServerLocation

type SmartRoutingRules []SmartRoutingRule

type AdBlockRules RuleSets

type RuleSets []RuleSet

type SmartRoutingRule struct {
	Category  string   `json:"category,omitempty"`
	RuleSets  RuleSets `json:"rule_sets,omitempty"`
	Outbounds []string `json:"outbounds,omitempty"`
}

type RuleSet struct {
	Tag string `json:"tag,omitempty"`
	URL string `json:"url,omitempty"`
	// ruleset format: sing-box/constant.RuleSetFormatBinary (SRS) or sing-box/constant.RuleSetFormatSource (JSON)
	// Defaults to SRS if omitted
	Format string `json:"format,omitempty"`
	// outbound to use for downloading the ruleset. If omitted, uses the "direct" outbound.
	DownloadDetour string `json:"download_detour,omitempty"`
}

type UnboundedConfig struct {
	DiscoverySrv      string   `json:"discovery_srv,omitempty"`
	DiscoveryEndpoint string   `json:"discovery_endpoint,omitempty"`
	EgressAddr        string   `json:"egress_addr,omitempty"`
	EgressEndpoint    string   `json:"egress_endpoint,omitempty"`
	CTableSize        int      `json:"ctable_size,omitempty"`
	PTableSize        int      `json:"ptable_size,omitempty"`
	STUNServers       []string `json:"stun_servers,omitempty"`
	// Tuning overrides the volunteer's WebRTC defaults, as decimal strings keyed by name, the same
	// keys as the Unbounded outbound's tuning option (broflake's clientcore.ParseWebRTCTuning).
	// Clients ignore keys they don't recognize.
	Tuning map[string]string `json:"tuning,omitempty"`
	// Netstated is the URL the volunteer reports its connected consumers to, for the network
	// visualizations (broflake's BroflakeOptions.Netstated), or "" not to report. The report
	// includes each consumer's IP address.
	Netstated string `json:"netstated,omitempty"`
}

// Equal reports whether both configurations have the same effective donor settings.
// STUN order, duplicates, and surrounding whitespace are ignored; empty pools use defaults.
// A nil configuration equals only another nil configuration.
func (a *UnboundedConfig) Equal(b *UnboundedConfig) bool {
	if a == b {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return a.DiscoverySrv == b.DiscoverySrv && a.DiscoveryEndpoint == b.DiscoveryEndpoint &&
		a.EgressAddr == b.EgressAddr && a.EgressEndpoint == b.EgressEndpoint &&
		a.CTableSize == b.CTableSize && a.PTableSize == b.PTableSize &&
		slices.Equal(NormalizeDonorSTUNServers(a.STUNServers), NormalizeDonorSTUNServers(b.STUNServers)) &&
		maps.Equal(a.Tuning, b.Tuning) && a.Netstated == b.Netstated
}

// NormalizeDonorSTUNServers returns a fresh, sorted pool with surrounding whitespace, blank entries, and duplicates removed.
// Pools without nonblank entries use DefaultDonorSTUNServers.
func NormalizeDonorSTUNServers(servers []string) []string {
	pool := make([]string, 0, len(servers))
	for _, server := range servers {
		server = strings.TrimSpace(server)
		if server != "" && !slices.Contains(pool, server) {
			pool = append(pool, server)
		}
	}
	if len(pool) == 0 {
		pool = DefaultDonorSTUNServers()
	}
	slices.Sort(pool)
	return pool
}

// DefaultDonorSTUNServers returns a fresh fallback pool that requires no DNS lookup.
func DefaultDonorSTUNServers() []string {
	return []string{
		"stun:176.9.24.184:3478",
		"stun:20.93.239.169:3478",
		"stun:46.225.95.169:3478",
		"stun:136.243.59.79:3478",
		"stun:199.4.110.11:3478",
		"stun:203.56.114.226:3478",
		"stun:35.158.233.7:3478",
	}
}

type ConfigResponse struct {
	Country           string           `json:"country,omitempty"`
	IP                string           `json:"ip,omitempty"`
	Servers           []ServerLocation `json:"servers,omitempty"`
	OutboundLocations `json:"outbound_locations,omitempty"`
	OTEL              `json:"otel,omitempty"`
	Features          map[string]bool   `json:"features,omitempty"`
	Options           O.Options         `json:"options,omitempty"`
	SmartRouting      SmartRoutingRules `json:"smart_routing,omitempty"`
	AdBlock           AdBlockRules      `json:"ad_block,omitempty"`

	// NonSelectableOutbounds lists the tags of outbounds in Options that are
	// infrastructure (e.g. a proxyless download_detour for rule-set fetches). The
	// client merges them into its box config so references (download_detour, route
	// rules) resolve, but keeps them out of BOTH proxy-selection groups:
	//   - they are NOT added to the auto (URLTest) group, so auto-selection never
	//     routes user traffic through them, and
	//   - they are NOT offered in the manual selector, so the user can't pick them.
	// This lets the server introduce new optional/infra outbounds without a client
	// release — the client honors whatever tags appear here.
	NonSelectableOutbounds []string `json:"non_selectable_outbounds,omitempty"`

	// PollIntervalSeconds tells the client how long to wait before fetching
	// a new config. The server adjusts this based on bandit confidence —
	// shorter intervals when learning (new ASN, high entropy), longer when
	// the assignment is stable. Zero means use the client's default.
	PollIntervalSeconds int `json:"poll_interval_seconds,omitempty"`

	// BanditURLOverrides maps outbound tags to per-proxy callback URLs for
	// the bandit Thompson sampling system. When set, these override the
	// default MutableURLTest URL for each specific outbound, allowing the
	// server to detect which proxies successfully connected.
	BanditURLOverrides  map[string]string `json:"bandit_url_overrides,omitempty"`
	BanditThroughputURL string            `json:"bandit_throughput_url,omitempty"`

	// RouteSelectionReportIntervalSeconds tells the client how often to POST
	// its per-route selection history (data-plane stall/reset counters) back
	// to the server's /v1/bandit/report endpoint. Omitted or zero means the
	// client does not report — the interval doubles as the enable switch.
	RouteSelectionReportIntervalSeconds int `json:"route_selection_report_interval_seconds,omitempty"`

	// BanditReportTokens maps outbound tags to HMAC-signed opaque report
	// tokens, parallel to BanditURLOverrides. The client echoes each tag's
	// token back in its selection-history report so the server can attribute
	// the counters to a route without trusting any client-asserted identity.
	BanditReportTokens map[string]string `json:"bandit_report_tokens,omitempty"`

	// AutoSelectOptions, when set, is a JSON object of lantern-box
	// MutableAutoSelectOutboundOptions fields the client applies to its
	// auto-select group, such as probe_timeouts_ms, so the server can tune
	// probing without a client release. It stays raw so a value the client
	// can't use fails only its own decode, never the config response's.
	AutoSelectOptions json.RawMessage `json:"auto_select_options,omitempty"`

	Unbounded *UnboundedConfig `json:"unbounded,omitempty"`

	// Proxyless tunes the client's proxyless hedge, which under Smart
	// Routing tries sites directly before the proxy, and its proxyless
	// outbound. It is sent alongside Features["proxyless"], per country; nil
	// leaves their defaults.
	// It's typed, so a mistyped value would fail the whole response's
	// decode: the server builds it from Go values (decoding any hand-written
	// source into this type first, and dropping what fails) and sends it
	// through Sanitize.
	Proxyless *ProxylessConfig `json:"proxyless,omitempty"`

	// ProxylessProbes are synthetic fetches the client runs through its
	// proxyless path, returning each one's result in its next
	// ConfigRequest.ProxylessProbeResults. Sent only to clients advertising
	// CapabilityProxylessProbeGroups.
	ProxylessProbes []ProxylessProbe `json:"proxyless_probes,omitempty"`
}

// Proxyless probe networks.
const (
	// ProxylessProbeNetworkTCP fetches over HTTPS on TCP.
	ProxylessProbeNetworkTCP = "tcp"
	// ProxylessProbeNetworkQUIC fetches over HTTP/3.
	ProxylessProbeNetworkQUIC = "quic"
)

// ProxylessProbeStrategyPlain is the strategy of a direct fetch with no
// evasion.
const ProxylessProbeStrategyPlain = ""

// ProxylessProbeStrategyQUICStep is a strategy for ProxylessProbeNetworkQUIC
// only. The client completes the QUIC handshake through one of its proxies,
// then sends the rest of the connection directly, so a censor on the direct
// path never sees the handshake or the name in it.
//
// An attempt whose connection fails before the move has a connect_failed or
// handshake_* outcome, which is about the proxy and the site rather than the
// censor. One whose connection fails after it is ProxylessProbeOutcomeStalled.
// The other outcomes mean what they do for any strategy. A client with no
// working proxy that carries UDP reports ProxylessProbeOutcomeUnsupported.
const ProxylessProbeStrategyQUICStep = "quicstep"

// ProxylessProbe compares strategies for reaching one site directly, without
// a proxy, from one device, except that ProxylessProbeStrategyQUICStep uses
// one for its handshake. The client fetches ControlURL, then URL once per
// strategy, then ControlURL again. It resolves each host once, so every
// strategy reaches the same address.
type ProxylessProbe struct {
	// ID identifies the probe within a config response.
	ID string `json:"id"`
	// URL is the asset to fetch.
	URL string `json:"url"`
	// AddressHost, when set, is the host whose address every fetch of URL
	// connects to, in place of URL's own. TLS and HTTP still name URL's host,
	// so an asset that loads this way and not at its own address points to a
	// problem with that address rather than with the name. ControlURL is unaffected.
	AddressHost string `json:"address_host,omitempty"`
	// ControlURL is an asset on a site that isn't blocked, fetched with
	// ProxylessProbeStrategyPlain over ControlNetwork. When it can't be
	// fetched, the device's own connection may explain a failure to fetch URL.
	ControlURL string `json:"control_url"`
	// ControlNetwork is how to fetch ControlURL, one of Network's values.
	// Empty means Network. Where all plain QUIC is blocked, a QUIC control
	// always fails and no strategy is tried; a TCP one still shows that the
	// device is online, but not that its network carries QUIC.
	ControlNetwork string `json:"control_network,omitempty"`
	// Network is how to fetch URL, ProxylessProbeNetworkTCP or
	// ProxylessProbeNetworkQUIC.
	Network string `json:"network"`
	// Strategies are the strategies to try, as Outline SDK config URLs such
	// as "tlsfrag:1" or "quicprelude:count=1", or
	// ProxylessProbeStrategyQUICStep. The client picks the order,
	// with ProxylessProbeStrategyPlain last: a plain fetch is the likeliest to
	// make a censor block the address for a while.
	Strategies []string `json:"strategies"`
	// Bytes is how many bytes of the response body to download before a
	// fetch counts as completed, so a flow that dies after the handshake is
	// caught. Zero means the whole body.
	Bytes int `json:"bytes,omitempty"`
	// TimeoutMs bounds each fetch, in milliseconds. Zero means the client's
	// default.
	TimeoutMs int `json:"timeout_ms,omitempty"`
	// GapMs is the least time between two fetches, in milliseconds. Zero
	// means the client's default.
	GapMs int `json:"gap_ms,omitempty"`
	// Token is opaque to the client, which returns it unchanged in the
	// probe's ProxylessProbeResult.
	Token string `json:"token"`
}

// Outcomes of one fetch.
const (
	// ProxylessProbeOutcomeDNSFailed: the host didn't resolve.
	ProxylessProbeOutcomeDNSFailed = "dns_failed"
	// ProxylessProbeOutcomeConnectFailed: the TCP connection, or the UDP
	// socket, wasn't established, as when the address is blocked.
	ProxylessProbeOutcomeConnectFailed = "connect_failed"
	// ProxylessProbeOutcomeHandshakeTimeout: the TLS or QUIC handshake got no
	// complete answer in time. QUIC has no separate connect step, so an
	// address blocked for UDP ends here too.
	ProxylessProbeOutcomeHandshakeTimeout = "handshake_timeout"
	// ProxylessProbeOutcomeHandshakeReset: the connection was reset or closed
	// during the handshake.
	ProxylessProbeOutcomeHandshakeReset = "handshake_reset"
	// ProxylessProbeOutcomeHandshakeFailed: the handshake failed another way,
	// such as a certificate for another site.
	ProxylessProbeOutcomeHandshakeFailed = "handshake_failed"
	// ProxylessProbeOutcomeBadStatus: the site answered with a status other
	// than 2xx, which says the asset is wrong, not that the site is blocked.
	ProxylessProbeOutcomeBadStatus = "bad_status"
	// ProxylessProbeOutcomeStalled: the handshake succeeded but the response
	// stopped, was reset or timed out before the probe's Bytes.
	ProxylessProbeOutcomeStalled = "stalled"
	// ProxylessProbeOutcomeCompleted: the download reached the probe's Bytes,
	// or the end of the body.
	ProxylessProbeOutcomeCompleted = "completed"
	// ProxylessProbeOutcomeUnsupported: the client can't run the strategy,
	// so nothing was sent.
	ProxylessProbeOutcomeUnsupported = "unsupported"
)

// ProxylessProbeResult reports how one ProxylessProbe went.
type ProxylessProbeResult struct {
	// Token is the probe's Token, unchanged.
	Token string `json:"token"`
	// ControlBefore and ControlAfter are the outcomes of fetching ControlURL
	// before and after the strategies. When ControlBefore isn't
	// ProxylessProbeOutcomeCompleted nothing else ran: ControlAfter and
	// Attempts are empty.
	ControlBefore string `json:"control_before"`
	ControlAfter  string `json:"control_after,omitempty"`
	// SiteIP is the address URL's host, or the probe's AddressHost, resolved
	// to, which every attempt used.
	// Empty when it didn't resolve or wasn't looked up, and from earlier
	// clients.
	SiteIP string `json:"site_ip,omitempty"`
	// Attempts are the fetches of URL, in the order they ran.
	Attempts []ProxylessProbeAttempt `json:"attempts,omitempty"`
}

// ProxylessProbeAttempt is one fetch of a probe's URL.
type ProxylessProbeAttempt struct {
	// Strategy is the entry of the probe's Strategies used.
	Strategy string `json:"strategy"`
	// Outcome is one of the ProxylessProbeOutcome* constants.
	Outcome string `json:"outcome"`
	// TTFBMs is the time from the start of the fetch to the first response
	// byte, in milliseconds. Zero if no byte arrived.
	TTFBMs int `json:"ttfb_ms,omitempty"`
	// Bytes is how many response body bytes arrived.
	Bytes int64 `json:"bytes,omitempty"`
	// DurationMs is how long the fetch took, in milliseconds.
	DurationMs int `json:"duration_ms,omitempty"`
}

// ProxylessConfig tunes the client's proxyless hedge and outbound.
type ProxylessConfig struct {
	// ExploreRate is the fraction, from 0 to 1, of connections the hedge
	// could send directly that it sends through the proxy instead, so the
	// two paths can be compared on the same sites.
	ExploreRate float64 `json:"explore_rate,omitempty"`
	// TelemetrySites are the registered domains (eTLD+1) the hedge's
	// telemetry may name. Every other site is reported as "other", and with
	// none listed no site is reported at all.
	TelemetrySites []string `json:"telemetry_sites,omitempty"`
	// PerSiteSites are the registered domains (eTLD+1) the proxyless outbound
	// searches a DNS and TLS strategy for site by site. Every other site
	// uses the outbound's one strategy, and with none listed no site gets a
	// search of its own.
	PerSiteSites []string `json:"per_site_sites,omitempty"`
}

// MaxProxylessTelemetrySites bounds TelemetrySites, which bounds the
// telemetry's cardinality.
const MaxProxylessTelemetrySites = 64

// MaxProxylessPerSiteSites bounds PerSiteSites, which bounds the strategy
// searches a client runs in the background.
const MaxProxylessPerSiteSites = 64

// Sanitize returns c with only values the hedge and outbound accept: an
// ExploreRate outside (0, 1], or NaN, becomes 0, since the hedge refuses to
// build with one outside [0, 1]; empty site names are dropped, and per-site
// names are also trimmed, lowercased, stripped of trailing dots and
// deduplicated; and each site list is cut to its Max. A nil c, or one left
// with nothing set, returns nil. PerSiteSites alone counts as set.
func (c *ProxylessConfig) Sanitize() *ProxylessConfig {
	if c == nil {
		return nil
	}
	out := &ProxylessConfig{}
	if c.ExploreRate > 0 && c.ExploreRate <= 1 {
		out.ExploreRate = c.ExploreRate
	}
	out.TelemetrySites = nonEmpty(c.TelemetrySites, MaxProxylessTelemetrySites)
	out.PerSiteSites = siteNames(c.PerSiteSites, MaxProxylessPerSiteSites)
	if out.ExploreRate == 0 && len(out.TelemetrySites) == 0 && len(out.PerSiteSites) == 0 {
		return nil
	}
	return out
}

// nonEmpty returns the first limit non-empty entries of list, or nil if it
// has none.
func nonEmpty(list []string, limit int) []string {
	var out []string
	for _, s := range list {
		if len(out) == limit {
			break
		}
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

// siteNames returns the first limit distinct names in list, each trimmed,
// lowercased and without trailing dots, or nil if it has none, so
// duplicates and stray spaces don't use up the limit.
func siteNames(list []string, limit int) []string {
	var out []string
	seen := make(map[string]bool, min(len(list), limit))
	for _, s := range list {
		if len(out) == limit {
			break
		}
		s = strings.TrimSpace(strings.TrimRight(strings.ToLower(strings.TrimSpace(s)), "."))
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

type ConfigRequest struct {
	DeviceID          string          `json:"device_id,omitempty"`
	SingboxVersion    string          `json:"singbox_version,omitempty"`
	Platform          string          `json:"platform,omitempty"`
	AppName           string          `json:"app_name,omitempty"`
	PreferredLocation *ServerLocation `json:"preferred_location,omitempty"`
	UserID            string          `json:"user_id,omitempty"`
	ProToken          string          `json:"pro_token,omitempty"`
	WGPublicKey       string          `json:"wg_public_key,omitempty"`
	Backend           string          `json:"backend,omitempty"`
	Locale            string          `json:"locale,omitempty"`
	Protocols         []string        `json:"protocols,omitempty"`
	// Capabilities advertises optional client behaviors the server can gate on
	// (see the Capability* consts), e.g. honoring NonSelectableOutbounds.
	Capabilities   []string `json:"capabilities,omitempty"`
	MetricsOptedIn bool     `json:"metrics_opted_in,omitempty"`
	Version        string   `json:"version,omitempty"`

	// Modules names the signed transport-module bundles the client already
	// holds, as engine name -> bundle version, so the server can omit bytes it
	// would otherwise re-send.
	//
	// Distinct from Capabilities, which is a set of boolean tokens: this is an
	// inventory, and its values are what the server compares against. The two
	// are complementary — CapabilityTransportModules says the client can load a
	// delivered module at all, and this says which ones it already has. A client
	// that supports modules but holds none sends the capability and no Modules,
	// which is exactly the case the server must be able to tell apart from a
	// client that cannot use them.
	//
	// A transport module can be delivered inline in the config itself, which
	// means it rides every fetch that offers it. The response ETag does not
	// help: the body is regenerated per request (the bandit re-picks routes),
	// so it never repeats and never yields a 304. Without this field an inline
	// module is re-sent on every poll, indefinitely.
	//
	// The version rather than a content hash: the client's bundle store already
	// persists exactly this, and the artifact's own Ed25519 signature is what
	// authenticates its bytes, so a hash would be a second identity for one
	// thing.
	//
	// This is a hint and never authorization. A client claiming an engine it
	// cannot actually load simply skips that outbound, so a wrong or dishonest
	// declaration only degrades that client. Nothing here may gate access, and
	// omitted bytes must be the only difference it makes.
	//
	// Omitted when empty, so a client holding nothing — or one built without
	// module support — sends exactly what it always sent.
	Modules map[string]uint32 `json:"modules,omitempty"`

	// ProxylessProbeResults reports the ProxylessProbes the client ran since
	// its previous config request. Omitted when empty.
	ProxylessProbeResults []ProxylessProbeResult `json:"proxyless_probe_results,omitempty"`
}
