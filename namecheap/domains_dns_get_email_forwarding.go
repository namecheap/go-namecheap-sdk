package namecheap

import (
	"context"
	"encoding/xml"
)

type DomainsDNSGetEmailForwardingResponse struct {
	XMLName *xml.Name `xml:"ApiResponse"`
	Errors  *[]struct {
		Message *string `xml:",chardata"`
		Number  *string `xml:"Number,attr"`
	} `xml:"Errors>Error"`
	CommandResponse *DomainsDNSGetEmailForwardingCommandResponse `xml:"CommandResponse"`
}

type DomainsDNSGetEmailForwardingCommandResponse struct {
	DomainDNSGetEmailForwardingResult *DomainDNSGetEmailForwardingResult `xml:"DomainDNSGetEmailForwardingResult"`
}

type DomainDNSGetEmailForwardingResult struct {
	Domain   *string         `xml:"Domain,attr"`
	Forwards *[]EmailForward `xml:"Forward"`
}

// EmailForward represents a single email forwarding rule: an alias mailbox and its destination.
//
// The get and set commands name the destination differently. getEmailForwarding
// returns it as the text of the Forward element, for example
// <Forward mailboxid="106551" mailbox="info">user@gmail.com</Forward>, while
// setEmailForwarding takes it as the ForwardTo[n] parameter. The field keeps the
// set-side name ForwardTo.
type EmailForward struct {
	Mailbox string `xml:"mailbox,attr"`
	// MailboxID is the server-side id of the rule. GetEmailForwarding fills it;
	// SetEmailForwarding does not send it. It is not a stable identity: every
	// setEmailForwarding replaces the whole rule set and the server assigns new
	// ids, even to a rule written back unchanged (sandbox, 2026-11-30). Identify
	// a rule by Mailbox instead.
	MailboxID string `xml:"mailboxid,attr"`
	ForwardTo string `xml:",chardata"`
}

// GetEmailForwardingWithContext returns the email forwarding rules configured for the domain.
// The domain must use Namecheap default DNS (FreeDNS).
//
// The rules are stored apart from the zone's mail mode (EmailType): switching
// the zone off FWD with setHosts keeps them, and this method still returns them
// (sandbox, 2026-11-30). Mail is forwarded only while the zone is on
// EmailTypeForward, so a caller that needs to know whether forwarding is in
// effect must also read the mode from GetHostsWithContext.
//
// Namecheap doc: https://www.namecheap.com/support/api/methods/domains-dns/get-email-forwarding/
func (dds *DomainsDNSService) GetEmailForwardingWithContext(ctx context.Context, domain string) (*DomainsDNSGetEmailForwardingCommandResponse, error) {
	var response DomainsDNSGetEmailForwardingResponse

	params := map[string]string{
		"Command":    "namecheap.domains.dns.getEmailForwarding",
		"DomainName": domain,
	}

	_, err := dds.client.DoXMLWithContext(ctx, params, &response)
	if err != nil {
		return nil, err
	}
	return response.CommandResponse, nil
}

// GetEmailForwarding returns the email forwarding rules configured for the domain.
//
// Deprecated: GetEmailForwarding runs without a context. Use
// GetEmailForwardingWithContext. It is retained for backward compatibility and
// will be removed in v3.
func (dds *DomainsDNSService) GetEmailForwarding(domain string) (*DomainsDNSGetEmailForwardingCommandResponse, error) {
	return dds.GetEmailForwardingWithContext(context.Background(), domain)
}
