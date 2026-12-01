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
// Observed on the sandbox, 2026-11-30 and 2026-12-01 (TestAcc_EmailForwarding
// and TestAcc_EmailForwardingOnMailZone):
//
//   - Only a zone in EmailTypeNone is switched, to EmailTypeForward (FWD), as a
//     side effect, so the rules take effect.
//   - A zone in any other mode keeps it: MX and MXE zones keep their mode and
//     their MX or MXE records, and GMAIL and OX zones stay on their preset.
//     There the rules are stored but forward no mail. Switch the zone to FWD
//     with SetHostsWithContext to put them in effect, which drops any MX
//     records (MX records live only under EmailTypeMX).
//   - An empty forwards slice deletes every rule and leaves the mode as it is;
//     a zone on FWD stays on FWD.
//   - Every rule gets a new MailboxID, including a rule written back unchanged.
//
// Observed on production, 2026-11-30 and 2026-12-01:
//
//   - A GMAIL zone stays on GMAIL, and the nameserver keeps serving Google's MX.
//   - The nameserver serves the MX of the mode: only the zone's own MX records
//     under EmailTypeMX, and eforward1-5.registrar-servers.com under
//     EmailTypeForward. That is why the rules need FWD to receive mail.
//   - Switching a GMAIL zone to FWD with SetHostsWithContext keeps the rules.
//   - Under FWD, mail to an address with no rule is rejected when it is
//     delivered (554 5.1.1, "Recipient address rejected"), so the sender gets
//     a bounce: there is no catch-all unless a rule makes one.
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
