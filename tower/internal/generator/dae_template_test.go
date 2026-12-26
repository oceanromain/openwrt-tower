package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kenzok8/tower/internal/model"
)

func TestValidateDAETemplateAllowsMissingSubscription(t *testing.T) {
	honk := []byte(`
assets {
    route: direct
}
group {
    Proxy {
        filter: name(regex: 'HK')
        policy: select
    }
}
dns {
    upstream {
        alidns: 'udp://223.5.5.5:53'
    }
}
routing {
    final: Proxy
}
global {
    tproxy_port: 12345
    lan_interface: br-lan
    wan_interface: auto
}
`)
	if err := ValidateDAETemplate(model.ClientHonk, honk); err != nil {
		t.Fatalf("honk without top-level subscription should pass: %v", err)
	}

	dae := []byte(`
group {
    Proxy {
        filter: name(regex: 'HK')
        policy: select
    }
}
dns {
    upstream {
        alidns: 'udp://223.5.5.5:53'
    }
}
routing {
    final: Proxy
}
global {
    tproxy_port: 12345
    lan_interface: br-lan
    wan_interface: auto
}
`)
	if err := ValidateDAETemplate(model.ClientDAE, dae); err != nil {
		t.Fatalf("dae without top-level subscription should pass: %v", err)
	}
}

func TestValidateDAETemplateRejectsDuplicateSubscription(t *testing.T) {
	template := []byte(`
subscription {
}
subscription {
}
group {
    Proxy {
        filter: name(regex: 'HK')
        policy: select
    }
}
dns {
    upstream {
        alidns: 'udp://223.5.5.5:53'
    }
}
routing {
    final: Proxy
}
global {
    tproxy_port: 12345
    lan_interface: br-lan
    wan_interface: auto
}
`)
	err := ValidateDAETemplate(model.ClientDAE, template)
	if err == nil || !strings.Contains(err.Error(), "多个顶层 subscription") {
		t.Fatalf("expected duplicate subscription error, got %v", err)
	}
}

func TestPrepareDAETemplateInjectsSubscriptionWhenMissing(t *testing.T) {
	template := []byte(`
assets {
    route: direct
    subscription {
        ua: 'clash.meta'
        interval: 86400s
        cache: true
    }
}
group {
    Proxy {
        filter: name(regex: 'HK')
        policy: select
    }
}
dns {
    upstream {
        alidns: 'udp://223.5.5.5:53'
    }
}
routing {
    final: Proxy
}
global {
    tproxy_port: 12345
    lan_interface: br-lan
    wan_interface: auto
}
`)
	content, result := PrepareDAETemplate(Options{
		Target: model.ClientHonk,
		DAESubscriptions: []DAESubscription{{
			Tag:       "flower",
			URL:       "https://example.com/sub",
			UserAgent: "clash.meta/1.19.30",
		}},
	}, "test-template", template)
	if result.Status != PreflightExact {
		t.Fatalf("expected exact preflight, got %+v", result)
	}
	if !strings.Contains(content, "subscription {") {
		t.Fatalf("expected injected top-level subscription block, got:\n%s", content)
	}
	if !strings.Contains(content, "flower: 'https://example.com/sub'") {
		t.Fatalf("expected subscription entry, got:\n%s", content)
	}
	if !strings.Contains(content, "ua: 'clash.meta/1.19.30'") {
		t.Fatalf("expected honk ua option, got:\n%s", content)
	}
	// nested assets.subscription must remain
	if !strings.Contains(content, "assets {") || strings.Count(content, "subscription {") < 2 {
		t.Fatalf("expected nested assets.subscription to remain alongside top-level, got:\n%s", content)
	}
}

func TestPrepareDAETemplateAcceptsLiveHonkRuleset(t *testing.T) {
	path := filepath.Join("testdata", "honk-config.dae")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("live honk fixture missing: %v", err)
	}
	if err := ValidateDAETemplate(model.ClientHonk, body); err != nil {
		t.Fatalf("live honk template should validate: %v", err)
	}
	content, result := PrepareDAETemplate(Options{
		Target: model.ClientHonk,
		DAESubscriptions: []DAESubscription{{
			Tag:       "flower",
			URL:       "https://example.com/sub",
			UserAgent: "clash.meta/1.19.30",
		}},
	}, "https://raw.githubusercontent.com/kenzok8/ruleset/main/honk/config.dae", body)
	if result.Status != PreflightExact {
		t.Fatalf("expected exact preflight on live template, got %+v", result)
	}
	if !strings.Contains(content, "flower: 'https://example.com/sub'") {
		t.Fatalf("live template prepare failed to inject subscription:\n%s", content)
	}
}
