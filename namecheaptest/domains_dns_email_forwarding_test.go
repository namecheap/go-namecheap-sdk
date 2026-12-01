package namecheaptest_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	namecheap "github.com/namecheap/go-namecheap-sdk/v2/namecheap"
	"github.com/namecheap/go-namecheap-sdk/v2/namecheaptest"
)

// TestDomainsDNSEmailForwardingFromCapturedResponses replays the sandbox
// setEmailForwarding and getEmailForwarding responses that TestAcc_EmailForwarding
// captures while its two rules are in place. getEmailForwarding returns the
// destination as the text of each Forward element, with mailbox and mailboxid
// attributes, so the SDK must return both rules with their ids, not a nil result.
func TestDomainsDNSEmailForwardingFromCapturedResponses(t *testing.T) {
	t.Parallel()
	srv := namecheaptest.NewServer(t)
	srv.StubFixture("namecheap.domains.dns.setEmailForwarding", "domains_dns_setEmailForwarding")
	srv.StubFixture("namecheap.domains.dns.getEmailForwarding", "domains_dns_getEmailForwarding")
	client := srv.Client()

	rules := []namecheap.EmailForward{
		{Mailbox: "acc-fwd-1", ForwardTo: "acc-fwd-1@example.com"},
		{Mailbox: "acc-fwd-2", ForwardTo: "acc-fwd-2@example.com"},
	}

	set, err := client.DomainsDNS.SetEmailForwardingWithContext(context.Background(), "example.com", rules)
	if !assert.NoError(t, err) {
		return
	}
	srv.AssertCalled(t, "namecheap.domains.dns.setEmailForwarding", map[string]string{
		"DomainName": "example.com",
		"mailbox1":   "acc-fwd-1",
		"ForwardTo1": "acc-fwd-1@example.com",
		"mailbox2":   "acc-fwd-2",
		"ForwardTo2": "acc-fwd-2@example.com",
	})
	if !assert.NotNil(t, set.DomainDNSSetEmailForwardingResult, "setEmailForwarding result") {
		return
	}
	if ok := set.DomainDNSSetEmailForwardingResult.IsSuccess; assert.NotNil(t, ok, "IsSuccess") {
		assert.True(t, *ok)
	}

	got, err := client.DomainsDNS.GetEmailForwardingWithContext(context.Background(), "example.com")
	if !assert.NoError(t, err) {
		return
	}
	res := got.DomainDNSGetEmailForwardingResult
	if !assert.NotNil(t, res, "getEmailForwarding result") {
		return
	}
	if assert.NotNil(t, res.Domain) {
		assert.NotEmpty(t, *res.Domain)
	}
	if !assert.NotNil(t, res.Forwards) {
		return
	}
	forwards := make([]namecheap.EmailForward, 0, len(*res.Forwards))
	for _, f := range *res.Forwards {
		assert.NotEmpty(t, f.MailboxID, "mailboxid of %q", f.Mailbox)
		f.MailboxID = ""
		forwards = append(forwards, f)
	}
	assert.ElementsMatch(t, rules, forwards)
}
