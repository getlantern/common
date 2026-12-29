package common

import (
	"fmt"
	"log/slog"
	"math"
	"testing"

	"github.com/sagernet/sing/common/json"
	"github.com/stretchr/testify/assert"
)

func TestConfigRequestSerialization(t *testing.T) {
	original := ConfigRequest{
		DeviceID:       "device123",
		SingboxVersion: "2.0.0",
		Platform:       "linux",
		AppName:        "testApp",
		PreferredLocation: &ServerLocation{
			Country:     "USA",
			City:        "New York",
			Latitude:    40.7128,
			Longitude:   -74.0060,
			CountryCode: "US",
		},
		UserID:      "user123",
		WGPublicKey: "publicKey123",
	}

	// Serialize to JSON
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Failed to serialize ConfigRequest: %v", err)
	}

	slog.Info("Serialized ConfigRequest", slog.String("data", string(data)))
	// Deserialize back to struct
	var deserialized ConfigRequest
	err = json.Unmarshal(data, &deserialized)
	if err != nil {
		t.Fatalf("Failed to deserialize ConfigRequest: %v", err)
	}
	// Check deep equality of structs.
	assert.ObjectsAreEqual(original, deserialized)
}

func TestConfigRequestDefaultValues(t *testing.T) {
	req := ConfigRequest{}

	if req.DeviceID != "" {
		t.Errorf("Expected default DeviceID to be empty, got: %s", req.DeviceID)
	}
	// PreferredLocation is a pointer, so its zero value is nil — dereferencing it
	// to read .Country panics rather than testing anything.
	if req.PreferredLocation != nil {
		t.Errorf("Expected default PreferredLocation to be nil, got: %+v", req.PreferredLocation)
	}
}

// A client holding no modules must serialize to exactly what it did before the
// field existed. The declaration is an optimization; it must not become a way to
// tell an older client from a newer one, nor a reason to treat them differently.
func TestConfigRequestModulesOmittedWhenEmpty(t *testing.T) {
	// Decode and look for the key rather than substring-searching the JSON: a search for "modules"
	// would also match the word appearing inside some other field's value, so it could pass for the
	// wrong reason. The property under test is "no such key".
	keys := func(t *testing.T, req ConfigRequest) map[string]json.RawMessage {
		t.Helper()
		data, err := json.Marshal(req)
		if err != nil {
			t.Fatalf("Failed to serialize ConfigRequest: %v", err)
		}
		var out map[string]json.RawMessage
		if err := json.Unmarshal(data, &out); err != nil {
			t.Fatalf("Failed to deserialize ConfigRequest: %v", err)
		}
		return out
	}

	// Both empties, because they are different values that must behave the same. `omitempty` drops a
	// map of length zero, so nil and an initialized-but-empty map are equivalent *today* — asserting
	// only the nil case would let a later change to the tag or the field's type break the other
	// silently, which is exactly the kind of gap this test exists to close.
	for name, modules := range map[string]map[string]uint32{
		"nil":   nil,
		"empty": {},
	} {
		t.Run(name, func(t *testing.T) {
			assert.NotContains(t, keys(t, ConfigRequest{DeviceID: "d", Modules: modules}), "modules",
				"a client holding no modules must send no `modules` key at all")
		})
	}

	held := ConfigRequest{
		DeviceID: "d",
		Modules:  map[string]uint32{"bip324": 3, "obfs-xor": 1},
	}
	assert.JSONEq(t, `{"bip324":3,"obfs-xor":1}`, string(keys(t, held)["modules"]))

	data, err := json.Marshal(held)
	if err != nil {
		t.Fatalf("Failed to serialize ConfigRequest: %v", err)
	}
	var back ConfigRequest
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatalf("Failed to deserialize ConfigRequest: %v", err)
	}
	assert.Equal(t, map[string]uint32{"bip324": 3, "obfs-xor": 1}, back.Modules)
}

// The capability and the inventory answer different questions, and the server
// needs both: "can this client run a delivered module at all" is not the same as
// "which ones does it already have". A client that supports modules but holds
// none is the case that would otherwise be indistinguishable from one that
// cannot use them, since Modules is omitted when empty.
func TestTransportModulesCapabilityIsSeparateFromTheInventory(t *testing.T) {
	supportsButHoldsNone := ConfigRequest{
		DeviceID:     "d",
		Capabilities: []string{CapabilityTransportModules},
	}
	data, err := json.Marshal(supportsButHoldsNone)
	if err != nil {
		t.Fatalf("Failed to serialize ConfigRequest: %v", err)
	}
	var out map[string]json.RawMessage
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("Failed to deserialize ConfigRequest: %v", err)
	}
	assert.Contains(t, out, "capabilities", "the capability is what says the client can run a module")
	assert.NotContains(t, out, "modules", "holding none must still omit the inventory")

	// And a client that cannot use modules sends neither, so the server can tell
	// the two apart — which is the whole point of the capability.
	data, err = json.Marshal(ConfigRequest{DeviceID: "d"})
	if err != nil {
		t.Fatalf("Failed to serialize ConfigRequest: %v", err)
	}
	out = nil
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("Failed to deserialize ConfigRequest: %v", err)
	}
	assert.NotContains(t, out, "capabilities")
	assert.NotContains(t, out, "modules")
}

func TestConfigResponseSerialization(t *testing.T) {
	original := ConfigResponse{
		Servers: []ServerLocation{
			{
				Country:     "USA",
				City:        "New York",
				Latitude:    40.7128,
				Longitude:   -74.0060,
				CountryCode: "US",
			},
			{
				Country:     "Canada",
				City:        "Toronto",
				Latitude:    43.65107,
				Longitude:   -79.347015,
				CountryCode: "CA",
			},
		},
		OutboundLocations: OutboundLocations{
			"tag1": {
				Country:     "Germany",
				City:        "Berlin",
				Latitude:    52.52,
				Longitude:   13.405,
				CountryCode: "DE",
			},
		},
	}

	// Serialize to JSON
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Failed to serialize ConfigResponse: %v", err)
	}

	slog.Info("Serialized ConfigResponse", slog.String("data", string(data)))
	// Deserialize back to struct
	var deserialized ConfigResponse
	err = json.Unmarshal(data, &deserialized)
	if err != nil {
		t.Fatalf("Failed to deserialize ConfigResponse: %v", err)
	}

	// Compare original and deserialized structs
	if len(original.Servers) != len(deserialized.Servers) ||
		len(original.OutboundLocations) != len(deserialized.OutboundLocations) {
		t.Errorf("Deserialized ConfigResponse does not match original.\nOriginal: %+v\nDeserialized: %+v", original, deserialized)
	}
}

func TestPollIntervalSecondsRoundTrip(t *testing.T) {
	original := ConfigResponse{
		PollIntervalSeconds: 30,
	}

	data, err := json.Marshal(original)
	assert.NoError(t, err)

	// Non-zero value should appear in JSON
	assert.Contains(t, string(data), `"poll_interval_seconds":30`)

	var deserialized ConfigResponse
	err = json.Unmarshal(data, &deserialized)
	assert.NoError(t, err)
	assert.Equal(t, 30, deserialized.PollIntervalSeconds)

	// Zero value should be omitted from JSON
	zeroResp := ConfigResponse{}
	data, err = json.Marshal(zeroResp)
	assert.NoError(t, err)
	assert.NotContains(t, string(data), "poll_interval_seconds")
}

func TestNonSelectableOutboundsRoundTrip(t *testing.T) {
	original := ConfigResponse{
		NonSelectableOutbounds: []string{"proxyless"},
	}

	data, err := json.Marshal(original)
	assert.NoError(t, err)
	// Verify the JSON tag name is present (not an exact substring, which would be
	// brittle to encoder formatting); the round-trip below verifies the value.
	assert.Contains(t, string(data), `"non_selectable_outbounds"`)

	var deserialized ConfigResponse
	err = json.Unmarshal(data, &deserialized)
	assert.NoError(t, err)
	assert.Equal(t, []string{"proxyless"}, deserialized.NonSelectableOutbounds)

	// Both nil and a non-nil empty slice should be omitted from JSON.
	for _, empty := range []ConfigResponse{{}, {NonSelectableOutbounds: []string{}}} {
		data, err = json.Marshal(empty)
		assert.NoError(t, err)
		assert.NotContains(t, string(data), "non_selectable_outbounds")
	}
}

// Older clients reject a config naming a field they don't know, so the
// response must leave proxyless_probes out entirely when there are none.
func TestProxylessProbesRoundTrip(t *testing.T) {
	probe := ProxylessProbe{
		ID:             "p1",
		URL:            "https://static.example.com/a.js",
		AddressHost:    "www.example.com",
		ControlURL:     "https://control.example.net/b.js",
		ControlNetwork: ProxylessProbeNetworkTCP,
		Network:        ProxylessProbeNetworkQUIC,
		Strategies:     []string{"quicprelude:count=1", ProxylessProbeStrategyQUICStep, ProxylessProbeStrategyPlain},
		Bytes:          102400,
		TimeoutMs:      8000,
		GapMs:          20000,
		Token:          "pp2.abc.def",
	}
	data, err := json.Marshal(ConfigResponse{ProxylessProbes: []ProxylessProbe{probe}})
	assert.NoError(t, err)
	for _, key := range []string{
		`"proxyless_probes"`, `"id"`, `"url"`, `"address_host":"www.example.com"`, `"control_url"`, `"control_network":"tcp"`, `"network":"quic"`,
		`"strategies":["quicprelude:count=1","quicstep",""]`, `"bytes"`, `"timeout_ms"`, `"gap_ms"`, `"token"`,
	} {
		assert.Contains(t, string(data), key)
	}
	var deserialized ConfigResponse
	assert.NoError(t, json.Unmarshal(data, &deserialized))
	assert.Equal(t, []ProxylessProbe{probe}, deserialized.ProxylessProbes)

	probe.ControlNetwork, probe.AddressHost = "", ""
	data, err = json.Marshal(probe)
	assert.NoError(t, err)
	assert.NotContains(t, string(data), "address_host")
	assert.NotContains(t, string(data), "control_network")

	for _, empty := range []ConfigResponse{{}, {ProxylessProbes: []ProxylessProbe{}}} {
		data, err = json.Marshal(empty)
		assert.NoError(t, err)
		assert.NotContains(t, string(data), "proxyless_probes")
	}
}

func TestProxylessProbeResultsRoundTrip(t *testing.T) {
	result := ProxylessProbeResult{
		Token:         "pp2.abc.def",
		ControlBefore: ProxylessProbeOutcomeCompleted,
		ControlAfter:  ProxylessProbeOutcomeCompleted,
		SiteIP:        "192.0.2.1",
		Attempts: []ProxylessProbeAttempt{
			{Strategy: "tlsfrag:1", Outcome: ProxylessProbeOutcomeCompleted, TTFBMs: 120, Bytes: 4096, DurationMs: 900},
			{Strategy: ProxylessProbeStrategyPlain, Outcome: ProxylessProbeOutcomeHandshakeReset},
		},
	}
	data, err := json.Marshal(ConfigRequest{ProxylessProbeResults: []ProxylessProbeResult{result}})
	assert.NoError(t, err)
	for _, key := range []string{
		`"proxyless_probe_results"`, `"token"`, `"control_before"`, `"control_after"`, `"site_ip":"192.0.2.1"`, `"attempts"`,
		`"strategy":""`, `"outcome"`, `"ttfb_ms"`, `"bytes"`, `"duration_ms"`,
	} {
		assert.Contains(t, string(data), key)
	}
	var deserialized ConfigRequest
	assert.NoError(t, json.Unmarshal(data, &deserialized))
	assert.Equal(t, []ProxylessProbeResult{result}, deserialized.ProxylessProbeResults)

	result.SiteIP = ""
	data, err = json.Marshal(result)
	assert.NoError(t, err)
	assert.NotContains(t, string(data), "site_ip")

	for _, empty := range []ConfigRequest{{}, {ProxylessProbeResults: []ProxylessProbeResult{}}} {
		data, err = json.Marshal(empty)
		assert.NoError(t, err)
		assert.NotContains(t, string(data), "proxyless_probe_results")
	}
}

func TestCapabilitiesRoundTrip(t *testing.T) {
	original := ConfigRequest{
		Capabilities: []string{CapabilityNonSelectableOutbounds, CapabilityOutboundEvaluation},
	}

	data, err := json.Marshal(original)
	assert.NoError(t, err)
	assert.Contains(t, string(data), `"capabilities"`)

	var deserialized ConfigRequest
	err = json.Unmarshal(data, &deserialized)
	assert.NoError(t, err)
	assert.Equal(t, []string{CapabilityNonSelectableOutbounds, "outbound_evaluation"}, deserialized.Capabilities)

	// Both nil and a non-nil empty slice should be omitted from JSON.
	for _, empty := range []ConfigRequest{{}, {Capabilities: []string{}}} {
		data, err = json.Marshal(empty)
		assert.NoError(t, err)
		assert.NotContains(t, string(data), `"capabilities"`)
	}
}

func TestConfigResponseDefaultValues(t *testing.T) {
	resp := ConfigResponse{}
	if len(resp.Servers) != 0 {
		t.Errorf("Expected default Servers to be empty, got: %+v", resp.Servers)
	}
	if len(resp.OutboundLocations) != 0 {
		t.Errorf("Expected default OutboundLocations to be empty, got: %+v", resp.OutboundLocations)
	}
}

func TestDonorSTUNConfigRoundTrip(t *testing.T) {
	original := UnboundedConfig{STUNServers: DefaultDonorSTUNServers()}
	encoded, err := json.Marshal(original)
	assert.NoError(t, err)
	var wire map[string]json.RawMessage
	assert.NoError(t, json.Unmarshal(encoded, &wire))
	assert.Contains(t, wire, "stun_servers")
	var decoded UnboundedConfig
	assert.NoError(t, json.Unmarshal(encoded, &decoded))
	assert.Equal(t, original.STUNServers, decoded.STUNServers)
	original.STUNServers[0] = "changed"
	assert.NotContains(t, DefaultDonorSTUNServers(), "changed")
}

func TestDonorSTUNConfigOmission(t *testing.T) {
	for _, servers := range [][]string{nil, {}} {
		encoded, err := json.Marshal(UnboundedConfig{STUNServers: servers})
		assert.NoError(t, err)
		assert.JSONEq(t, "{}", string(encoded))
	}
}

func TestUnboundedTuningRoundTrip(t *testing.T) {
	original := UnboundedConfig{Tuning: map[string]string{"ice_max_binding_requests": "25"}}
	encoded, err := json.Marshal(original)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"tuning":{"ice_max_binding_requests":"25"}}`, string(encoded))
	var decoded UnboundedConfig
	assert.NoError(t, json.Unmarshal(encoded, &decoded))
	assert.True(t, original.Equal(&decoded))
	for _, tuning := range []map[string]string{nil, {}} {
		encoded, err := json.Marshal(UnboundedConfig{Tuning: tuning})
		assert.NoError(t, err)
		assert.JSONEq(t, "{}", string(encoded))
	}
}

func TestUnboundedNetstatedRoundTrip(t *testing.T) {
	original := UnboundedConfig{Netstated: "https://netstated.example/exec"}
	encoded, err := json.Marshal(original)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"netstated":"https://netstated.example/exec"}`, string(encoded))
	var decoded UnboundedConfig
	assert.NoError(t, json.Unmarshal(encoded, &decoded))
	assert.True(t, original.Equal(&decoded))
	encoded, err = json.Marshal(UnboundedConfig{})
	assert.NoError(t, err)
	assert.JSONEq(t, "{}", string(encoded))
}

func TestUnboundedConfigEqual(t *testing.T) {
	var absent *UnboundedConfig
	assert.True(t, absent.Equal(nil))
	assert.False(t, absent.Equal(&UnboundedConfig{}))
	assert.False(t, (&UnboundedConfig{}).Equal(nil))
	base := UnboundedConfig{
		DiscoverySrv: "discovery", DiscoveryEndpoint: "/discover",
		EgressAddr: "egress", EgressEndpoint: "/egress",
		CTableSize: 1, PTableSize: 2,
		STUNServers: []string{"stun:192.0.2.1:3478", "stun:192.0.2.2:3478"},
		Tuning:      map[string]string{"ice_max_binding_requests": "25"},
	}
	assert.True(t, base.Equal(&base))
	copy := base
	assert.True(t, base.Equal(&copy))
	copy.STUNServers = []string{" stun:192.0.2.2:3478 ", "", "stun:192.0.2.1:3478", "stun:192.0.2.1:3478"}
	assert.True(t, base.Equal(&copy))
	for name, mutate := range map[string]func(*UnboundedConfig){
		"discovery server":   func(c *UnboundedConfig) { c.DiscoverySrv += "changed" },
		"discovery endpoint": func(c *UnboundedConfig) { c.DiscoveryEndpoint += "changed" },
		"egress address":     func(c *UnboundedConfig) { c.EgressAddr += "changed" },
		"netstated":          func(c *UnboundedConfig) { c.Netstated = "https://netstated.example/exec" },
		"egress endpoint":    func(c *UnboundedConfig) { c.EgressEndpoint += "changed" },
		"consumer table":     func(c *UnboundedConfig) { c.CTableSize++ },
		"producer table":     func(c *UnboundedConfig) { c.PTableSize++ },
		"STUN pool":          func(c *UnboundedConfig) { c.STUNServers = []string{"stun:192.0.2.3:3478"} },
		"tuning value":       func(c *UnboundedConfig) { c.Tuning = map[string]string{"ice_max_binding_requests": "50"} },
		"tuning removed":     func(c *UnboundedConfig) { c.Tuning = nil },
	} {
		t.Run(name, func(t *testing.T) {
			changed := base
			mutate(&changed)
			assert.False(t, base.Equal(&changed))
			assert.False(t, changed.Equal(&base))
		})
	}
	for _, servers := range [][]string{nil, {}, {"", " \t"}, DefaultDonorSTUNServers()} {
		assert.True(t, (&UnboundedConfig{}).Equal(&UnboundedConfig{STUNServers: servers}))
	}
	assert.True(t, (&UnboundedConfig{}).Equal(&UnboundedConfig{Tuning: map[string]string{}}))
}

func TestNormalizeDonorSTUNServers(t *testing.T) {
	input := []string{" stun:192.0.2.2:3478 ", "stun:192.0.2.1:3478", "", "stun:192.0.2.2:3478"}
	original := append([]string(nil), input...)
	pool := NormalizeDonorSTUNServers(input)
	assert.Equal(t, []string{"stun:192.0.2.1:3478", "stun:192.0.2.2:3478"}, pool)
	assert.Equal(t, original, input)
	pool[0] = "changed"
	assert.Equal(t, original, input)
	for _, empty := range [][]string{nil, {}, {"", " \t"}} {
		pool = NormalizeDonorSTUNServers(empty)
		assert.ElementsMatch(t, DefaultDonorSTUNServers(), pool)
		pool[0] = "changed"
		assert.NotContains(t, NormalizeDonorSTUNServers(empty), "changed")
	}
}

func TestConfigResponseAutoSelectOptionsStayRaw(t *testing.T) {
	// A value the client's auto-select group can't use must not fail the
	// config response's own decode.
	var resp ConfigResponse
	err := json.Unmarshal([]byte(`{"auto_select_options": {"probe_timeouts_ms": {"hysteria2x": -1}, "switch_tolerance_percent": "x"}}`), &resp)
	if !assert.NoError(t, err) {
		return
	}
	assert.JSONEq(t, `{"probe_timeouts_ms": {"hysteria2x": -1}, "switch_tolerance_percent": "x"}`, string(resp.AutoSelectOptions))

	out, err := json.Marshal(ConfigResponse{})
	if !assert.NoError(t, err) {
		return
	}
	assert.NotContains(t, string(out), "auto_select_options", "omitted when unset, so older clients see nothing new")
}

func TestProxylessConfigRoundTrip(t *testing.T) {
	original := ConfigResponse{
		Proxyless: &ProxylessConfig{
			ExploreRate:    0.05,
			TelemetrySites: []string{"youtube.com", "instagram.com"},
			PerSiteSites:   []string{"youtube.com"},
		},
	}
	data, err := json.Marshal(original)
	assert.NoError(t, err)
	assert.Contains(t, string(data), `"proxyless"`)
	assert.Contains(t, string(data), `"explore_rate"`)
	assert.Contains(t, string(data), `"telemetry_sites"`)
	assert.Contains(t, string(data), `"per_site_sites"`)

	var deserialized ConfigResponse
	assert.NoError(t, json.Unmarshal(data, &deserialized))
	assert.Equal(t, original.Proxyless, deserialized.Proxyless)

	data, err = json.Marshal(ConfigResponse{})
	assert.NoError(t, err)
	assert.NotContains(t, string(data), "proxyless", "nil is omitted")
}

func TestProxylessConfigSanitize(t *testing.T) {
	assert.Nil(t, (*ProxylessConfig)(nil).Sanitize())
	for _, rate := range []float64{-0.1, 5, math.NaN(), math.Inf(1)} {
		assert.Nil(t, (&ProxylessConfig{ExploreRate: rate}).Sanitize(), "rate %v", rate)
	}
	got := (&ProxylessConfig{ExploreRate: 1, TelemetrySites: []string{"", "youtube.com"}}).Sanitize()
	assert.Equal(t, &ProxylessConfig{ExploreRate: 1, TelemetrySites: []string{"youtube.com"}}, got)

	many := make([]string, MaxProxylessTelemetrySites+5)
	for i := range many {
		many[i] = fmt.Sprintf("site%d.example", i)
	}
	assert.Len(t, (&ProxylessConfig{TelemetrySites: many}).Sanitize().TelemetrySites, MaxProxylessTelemetrySites)

	got = (&ProxylessConfig{PerSiteSites: []string{"", " YouTube.com. ", "youtube.com", "youtube.com..", "youtube.com .", "instagram.com"}}).Sanitize()
	assert.Equal(t, &ProxylessConfig{PerSiteSites: []string{"youtube.com", "instagram.com"}}, got,
		"a per-site list alone is kept, trimmed, lowercased and deduplicated")
	assert.Nil(t, (&ProxylessConfig{PerSiteSites: []string{"", " "}}).Sanitize(), "nothing left set")
	got = (&ProxylessConfig{ExploreRate: 5, PerSiteSites: []string{"a.example"}}).Sanitize()
	assert.Equal(t, &ProxylessConfig{PerSiteSites: []string{"a.example"}}, got, "an invalid rate is dropped, the list kept")

	sites := []string{"", "dup.example", "dup.example"}
	for i := range MaxProxylessPerSiteSites + 5 {
		sites = append(sites, fmt.Sprintf("site%d.example", i))
	}
	got = (&ProxylessConfig{PerSiteSites: sites}).Sanitize()
	assert.Len(t, got.PerSiteSites, MaxProxylessPerSiteSites, "empties and duplicates don't count toward the cap")
	assert.Equal(t, "site0.example", got.PerSiteSites[1])
}
