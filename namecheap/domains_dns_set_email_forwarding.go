package namecheap

import (
	"context"
	"encoding/xml"
	"strconv"
)

type DomainsDNSSetEmailForwardingResponse struct {
	XMLName *xml.Name `xml:"ApiResponse"`
	Errors  *[]struct {
		Message *string `xml:",chardata"`
		Number  *string `xml:"Number,attr"`
	} `xml:"Errors>Error"`
	CommandResponse *DomainsDNSSetEmailForwardingCommandResponse `xml:"CommandResponse"`
}

type DomainsDNSSetEmailForwardingCommandResponse struct {
	DomainDNSSetEmailForwardingResult *DomainDNSSetEmailForwardingResult `xml:"DomainDNSSetEmailForwardingResult"`
}

type DomainDNSSetEmailForwardingResult struct {
	Domain    *string `xml:"Domain,attr"`
	IsSuccess *bool   `xml:"IsSuccess,attr"`
}

// SetEmailForwardingWithContext configures email forwarding rules for the domain, replacing all existing rules.
// The domain must use Namecheap default DNS (FreeDNS).
// Each EmailForward maps a local mailbox alias (e.g. "info") to a destination address.
// EmailForward.MailboxID is not sent.
//
// Observed on the sandbox, 2026-11-30 (TestAcc_EmailForwarding and
// TestAcc_EmailForwardingOnMXZone):
//
//   - On a zone in EmailTypeNone the call switches the mail mode to
//     EmailTypeForward (FWD) as a side effect, so the rules take effect.
//   - On a zone in EmailTypeMX it does not: the zone stays on MX with its MX
//     records, and the rules are stored but forward no mail. Switch the zone
//     to FWD with SetHostsWithContext to put them in effect, which drops the
//     MX records (MX records live only under EmailTypeMX).
//   - An empty forwards slice deletes every rule and leaves the mode as it is;
//     a zone on FWD stays on FWD.
//   - Every rule gets a new MailboxID, including a rule written back unchanged.
//
// Observed on production, 2026-11-30:
//
//   - On a zone in EmailTypeGmail the call leaves the zone on GMAIL, and the
//     nameserver keeps serving Google's MX, so the rules are stored only.
//   - The nameserver serves the MX of the mode: only the zone's own MX records
//     under EmailTypeMX, and eforward1-5.registrar-servers.com under
//     EmailTypeForward. That is why the rules need FWD to receive mail.
//
// Zones on EmailTypeMXE or EmailTypePrivate are untested.
//
// Namecheap doc: https://www.namecheap.com/support/api/methods/domains-dns/set-email-forwarding/
func (dds *DomainsDNSService) SetEmailForwardingWithContext(ctx context.Context, domain string, forwards []EmailForward) (*DomainsDNSSetEmailForwardingCommandResponse, error) {
	var response DomainsDNSSetEmailForwardingResponse

	params := map[string]string{
		"Command":    "namecheap.domains.dns.setEmailForwarding",
		"DomainName": domain,
	}

	for i, fwd := range forwards {
		n := strconv.Itoa(i + 1)
		params["mailbox"+n] = fwd.Mailbox
		params["ForwardTo"+n] = fwd.ForwardTo
	}

	_, err := dds.client.DoXMLWithContext(ctx, params, &response)
	if err != nil {
		return nil, err
	}
	return response.CommandResponse, nil
}

// SetEmailForwarding configures email forwarding rules for the domain, replacing all existing rules.
//
// Deprecated: SetEmailForwarding runs without a context. Use
// SetEmailForwardingWithContext. It is retained for backward compatibility and
// will be removed in v3.
func (dds *DomainsDNSService) SetEmailForwarding(domain string, forwards []EmailForward) (*DomainsDNSSetEmailForwardingCommandResponse, error) {
	return dds.SetEmailForwardingWithContext(context.Background(), domain, forwards)
}
