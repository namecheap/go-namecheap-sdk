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

// TestAcc_EmailForwardingOnMXZone pins what setEmailForwarding does to a zone
// that serves mail through its own MX records: it starts from EmailType=MX with
// one MX record and sets forwarding rules. The zone stays on MX with its MX
// record, and the rules are stored but not in effect (sandbox, 2026-11-30).
// Unlike a NONE zone, an MX zone is not switched to FWD.
//
// Like TestAcc_EmailType, it rewrites the zone of NAMECHEAP_TEST_DOMAIN, which
// must be disposable; it restores the rules, records and mode it found on exit.
func TestAcc_EmailForwardingOnMXZone(t *testing.T) {
	domain := os.Getenv(envDomain)
	client := liveClient(t)
	if domain == "" {
		t.Skipf("%s not set; skipping email forwarding on an MX zone", envDomain)
	}
	dns := client.DomainsDNS
	restoreForwardingOnExit(t, client, domain)

	mx := namecheap.DomainsDNSHostRecord{
		HostName: namecheap.String("@"), RecordType: namecheap.String(namecheap.RecordTypeMX),
		Address: namecheap.String("mx-acc-fwd.example.com."), MXPref: namecheap.UInt8(10), TTL: namecheap.Int(1799),
	}
	if _, err := dns.SetHostsWithContext(ctx(t), &namecheap.DomainsDNSSetHostsArgs{
		Domain:    namecheap.String(domain),
		Records:   &[]namecheap.DomainsDNSHostRecord{mx},
		EmailType: namecheap.String(namecheap.EmailTypeMX),
	}); err != nil {
		t.Fatalf("put the zone on MX with one MX record: %v", err)
	}
	start := readZone(t, client, domain)
	if start.emailType != namecheap.EmailTypeMX || len(start.records) != 1 {
		t.Fatalf("zone before setEmailForwarding = %s with %d records, want MX with the one MX record",
			start.emailType, len(start.records))
	}

	if _, err := dns.SetEmailForwardingWithContext(ctx(t), domain, accForwards); err != nil {
		t.Fatalf("setEmailForwarding on an MX zone: %v", err)
	}

	after := readZone(t, client, domain)
	t.Logf("after setEmailForwarding on an MX zone: EmailType = %s, %d records", after.emailType, len(after.records))
	for _, r := range after.records {
		t.Logf("  kept %s", describe(r))
	}
	wantZone(t, after, namecheap.EmailTypeMX, []namecheap.DomainsDNSHostRecord{mx})
	wantForwards(t, getForwards(t, dns, domain), accForwards)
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
