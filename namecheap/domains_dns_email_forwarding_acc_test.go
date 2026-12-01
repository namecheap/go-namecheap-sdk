//go:build acceptance

package namecheap_test

import (
	"context"
	"os"
	"strconv"
	"testing"

	namecheap "github.com/namecheap/go-namecheap-sdk/v2/namecheap"
)

// accForwards are the rules the forwarding tests write. Their destinations are
// example.com addresses, so the fixtures captured while they are in place hold
// no personal data and need no redaction.
var accForwards = []namecheap.EmailForward{
	{Mailbox: "acc-fwd-1", ForwardTo: "acc-fwd-1@example.com"},
	{Mailbox: "acc-fwd-2", ForwardTo: "acc-fwd-2@example.com"},
}

// TestAcc_EmailForwarding runs set -> get -> delete -> get on the forwarding
// rules of NAMECHEAP_TEST_DOMAIN. It pins that setEmailForwarding moves a zone
// on NONE to FWD and that a set with no rules leaves it on FWD (sandbox,
// 2026-11-30).
//
// On exit it restores the rules it found, then the zone's records and mode,
// since the restoring setEmailForwarding can move the zone to FWD again.
func TestAcc_EmailForwarding(t *testing.T) {
	domain := os.Getenv(envDomain)
	client := liveClient(t)
	if domain == "" {
		t.Skipf("%s not set; skipping email forwarding acceptance", envDomain)
	}
	dns := client.DomainsDNS
	restoreForwardingOnExit(t, client, domain)
	wipeZone(t, client, domain)

	set, err := dns.SetEmailForwardingWithContext(ctx(t), domain, accForwards)
	if err != nil {
		t.Fatalf("setEmailForwarding: %v", err)
	}
	// Capture before asserting on the decode, so a shape the SDK cannot read
	// still lands in the fixture as evidence. The capture resends the same
	// rules, which leaves the state unchanged.
	captureFixture(t, client, "domains_dns_setEmailForwarding", setForwardingParams(domain, accForwards), nil)
	if set == nil || set.DomainDNSSetEmailForwardingResult == nil {
		t.Fatalf("setEmailForwarding: response has no result element (decode tag out of date?)")
	}
	if ok := set.DomainDNSSetEmailForwardingResult.IsSuccess; ok == nil || !*ok {
		t.Errorf("setEmailForwarding IsSuccess = %s, want true", attr(ok))
	}
	if got := readZone(t, client, domain).emailType; got != namecheap.EmailTypeForward {
		t.Errorf("EmailType after setEmailForwarding on a NONE zone = %s, want %s", got, namecheap.EmailTypeForward)
	}

	captureFixture(t, client, "domains_dns_getEmailForwarding", map[string]string{
		"Command": "namecheap.domains.dns.getEmailForwarding", "DomainName": domain,
	}, nil)
	wantForwards(t, getForwards(t, dns, domain), accForwards)

	if _, err := dns.SetEmailForwardingWithContext(ctx(t), domain, nil); err != nil {
		t.Fatalf("setEmailForwarding with no rules (delete all): %v", err)
	}
	wantForwards(t, getForwards(t, dns, domain), nil)
	if got := readZone(t, client, domain).emailType; got != namecheap.EmailTypeForward {
		t.Errorf("EmailType after setEmailForwarding with no rules = %s, want %s (the delete does not switch back)",
			got, namecheap.EmailTypeForward)
	}
}

// TestAcc_EmailForwardingOnMailZone pins what setEmailForwarding does to a zone
// whose mail goes somewhere other than the forwarding servers: its own MX or
// MXE records, or the GMAIL or OX preset. Only a NONE zone is switched to FWD
// (TestAcc_EmailForwarding); each mode here keeps its mode and its mail
// records, and the rules are stored but not in effect until the zone is put on
// FWD with setHosts. Observed on the sandbox for MX (2026-11-30) and for MXE,
// GMAIL and OX (2026-12-01, harness run 20261201-161336-sdk); GMAIL also on
// production (2026-11-30).
//
// Like TestAcc_EmailType, it rewrites the zone of NAMECHEAP_TEST_DOMAIN, which
// must be disposable; it restores the rules, records and mode it found on exit.
func TestAcc_EmailForwardingOnMailZone(t *testing.T) {
	domain := os.Getenv(envDomain)
	client := liveClient(t)
	if domain == "" {
		t.Skipf("%s not set; skipping email forwarding on mail zones", envDomain)
	}
	dns := client.DomainsDNS
	restoreForwardingOnExit(t, client, domain)

	mx := namecheap.DomainsDNSHostRecord{
		HostName: namecheap.String("@"), RecordType: namecheap.String(namecheap.RecordTypeMX),
		Address: namecheap.String("mx-acc-fwd.example.com."), MXPref: namecheap.UInt8(10), TTL: namecheap.Int(1799),
	}
	mxe := namecheap.DomainsDNSHostRecord{
		HostName: namecheap.String("@"), RecordType: namecheap.String(namecheap.RecordTypeMXE),
		Address: namecheap.String("199.34.228.78"), TTL: namecheap.Int(1799),
	}
	tests := []struct {
		emailType string
		records   []namecheap.DomainsDNSHostRecord
	}{
		{emailType: namecheap.EmailTypeMX, records: []namecheap.DomainsDNSHostRecord{mx}},
		{emailType: namecheap.EmailTypeMXE, records: []namecheap.DomainsDNSHostRecord{mxe}},
		{emailType: namecheap.EmailTypeGmail},
		{emailType: namecheap.EmailTypePrivate},
	}
	for _, tt := range tests {
		t.Run(tt.emailType, func(t *testing.T) {
			if _, err := dns.SetHostsWithContext(ctx(t), &namecheap.DomainsDNSSetHostsArgs{
				Domain:    namecheap.String(domain),
				Records:   &tt.records,
				EmailType: namecheap.String(tt.emailType),
			}); err != nil {
				t.Fatalf("put the zone on %s with %d records: %v", tt.emailType, len(tt.records), err)
			}
			start := readZone(t, client, domain)
			if start.emailType != tt.emailType || len(start.records) != len(tt.records) {
				t.Fatalf("zone before setEmailForwarding = %s with %d records, want %s with %d",
					start.emailType, len(start.records), tt.emailType, len(tt.records))
			}

			if _, err := dns.SetEmailForwardingWithContext(ctx(t), domain, accForwards); err != nil {
				t.Fatalf("setEmailForwarding on a %s zone: %v", tt.emailType, err)
			}

			after := readZone(t, client, domain)
			t.Logf("after setEmailForwarding on a %s zone: EmailType = %s, %d records", tt.emailType, after.emailType, len(after.records))
			for _, r := range after.records {
				t.Logf("  kept %s", describe(r))
			}
			wantZone(t, after, tt.emailType, tt.records)
			wantForwards(t, getForwards(t, dns, domain), accForwards)
		})
	}
}

// restoreForwardingOnExit reads the forwarding rules and the zone of domain and
// registers a cleanup that writes them back: the rules first, because
// setEmailForwarding moves the zone to FWD, then the records and mode.
func restoreForwardingOnExit(t *testing.T, client *namecheap.Client, domain string) {
	t.Helper()
	dns := client.DomainsDNS
	zone := readZone(t, client, domain)
	rules := getForwards(t, dns, domain)

	t.Cleanup(func() {
		bg := context.Background()
		if _, err := dns.SetEmailForwardingWithContext(bg, domain, rules); err != nil {
			t.Errorf("restore %d forwarding rules: %v (rules may be left modified)", len(rules), err)
		}
		if _, err := dns.SetHostsWithContext(bg, &namecheap.DomainsDNSSetHostsArgs{
			Domain:    namecheap.String(domain),
			Records:   &zone.records,
			EmailType: namecheap.String(zone.emailType),
		}); err != nil {
			t.Errorf("restore %d records under EmailType %s: %v (zone may be left modified)",
				len(zone.records), zone.emailType, err)
		}
	})
}

// setForwardingParams builds the raw setEmailForwarding request for rules, as
// SetEmailForwardingWithContext sends it.
func setForwardingParams(domain string, rules []namecheap.EmailForward) map[string]string {
	params := map[string]string{"Command": "namecheap.domains.dns.setEmailForwarding", "DomainName": domain}
	for i, r := range rules {
		n := strconv.Itoa(i + 1)
		params["mailbox"+n] = r.Mailbox
		params["ForwardTo"+n] = r.ForwardTo
	}
	return params
}

// getForwards reads the forwarding rules of domain and fails the test when the
// response carries no result element.
func getForwards(t *testing.T, dns *namecheap.DomainsDNSService, domain string) []namecheap.EmailForward {
	t.Helper()
	resp, err := dns.GetEmailForwardingWithContext(ctx(t), domain)
	if err != nil {
		t.Fatalf("getEmailForwarding %s: %v", domain, err)
	}
	if resp == nil || resp.DomainDNSGetEmailForwardingResult == nil {
		t.Fatalf("getEmailForwarding %s: response has no result element (decode tag out of date?)", domain)
	}
	res := resp.DomainDNSGetEmailForwardingResult
	if d := deref(res.Domain); d != domain {
		t.Errorf("getEmailForwarding Domain = %q, want %q", d, domain)
	}
	if res.Forwards == nil {
		return nil
	}
	return *res.Forwards
}

// wantForwards compares the rules read back with the rules written, ignoring
// order and MailboxID, which the server assigns; every rule read must carry one.
func wantForwards(t *testing.T, got, want []namecheap.EmailForward) {
	t.Helper()
	remaining := map[string]string{}
	for _, w := range want {
		remaining[w.Mailbox] = w.ForwardTo
	}
	for _, g := range got {
		if g.MailboxID == "" {
			t.Errorf("forwarding rule %q has no mailboxid", g.Mailbox)
		}
		dest, ok := remaining[g.Mailbox]
		if !ok {
			t.Errorf("unexpected forwarding rule %q -> %q", g.Mailbox, g.ForwardTo)
			continue
		}
		if g.ForwardTo != dest {
			t.Errorf("forwarding rule %q ForwardTo = %q, want %q", g.Mailbox, g.ForwardTo, dest)
		}
		delete(remaining, g.Mailbox)
	}
	for mailbox, dest := range remaining {
		t.Errorf("forwarding rule %q -> %q is missing", mailbox, dest)
	}
}
