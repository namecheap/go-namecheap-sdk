package namecheap

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDomainsDNSService_GetEmailForwarding(t *testing.T) {
	t.Parallel()
	// Shape follows a sandbox capture of 2026-11-30: the destination is the
	// element text and each rule carries a mailboxid attribute.
	fakeResponse := `
		<?xml version="1.0" encoding="utf-8"?>
		<ApiResponse Status="OK" xmlns="http://api.namecheap.com/xml.response">
			<Errors />
			<Warnings />
			<RequestedCommand>namecheap.domains.dns.getemailforwarding</RequestedCommand>
			<CommandResponse Type="namecheap.domains.dns.getEmailForwarding">
				<DomainDNSGetEmailForwardingResult Domain="example.com">
					<Forward mailboxid="106551" mailbox="info">user@gmail.com</Forward>
					<Forward mailboxid="106552" mailbox="support">support@company.com</Forward>
				</DomainDNSGetEmailForwardingResult>
			</CommandResponse>
			<Server>PHX01SBAPIEXT06</Server>
			<GMTTimeDifference>--4:00</GMTTimeDifference>
			<ExecutionTime>0.123</ExecutionTime>
		</ApiResponse>
	`

	t.Run("request_command", func(t *testing.T) {
		t.Parallel()
		var sentBody url.Values

		mockServer := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			body, _ := io.ReadAll(request.Body)
			query, _ := url.ParseQuery(string(body))
			sentBody = query
			_, _ = writer.Write([]byte(fakeResponse))
		}))
		defer mockServer.Close()

		client := setupClient(nil)
		client.BaseURL = mockServer.URL

		_, err := client.DomainsDNS.GetEmailForwardingWithContext(context.Background(), "example.com")
		if err != nil {
			t.Fatal("Unable to get email forwarding", err)
		}

		assert.Equal(t, "namecheap.domains.dns.getEmailForwarding", sentBody.Get("Command"))
	})

	t.Run("request_data_domain", func(t *testing.T) {
		t.Parallel()
		var sentBody url.Values

		mockServer := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			body, _ := io.ReadAll(request.Body)
			query, _ := url.ParseQuery(string(body))
			sentBody = query
			_, _ = writer.Write([]byte(fakeResponse))
		}))
		defer mockServer.Close()

		client := setupClient(nil)
		client.BaseURL = mockServer.URL

		_, err := client.DomainsDNS.GetEmailForwardingWithContext(context.Background(), "example.com")
		if err != nil {
			t.Fatal("Unable to get email forwarding", err)
		}

		assert.Equal(t, "example.com", sentBody.Get("DomainName"))
	})

	t.Run("correct_parsing_forwarding_rules", func(t *testing.T) {
		t.Parallel()
		mockServer := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			_, _ = writer.Write([]byte(fakeResponse))
		}))
		defer mockServer.Close()

		client := setupClient(nil)
		client.BaseURL = mockServer.URL

		result, err := client.DomainsDNS.GetEmailForwardingWithContext(context.Background(), "example.com")
		if err != nil {
			t.Fatal("Unable to get email forwarding", err)
		}

		assert.Equal(t, "example.com", *result.DomainDNSGetEmailForwardingResult.Domain)
		assert.Len(t, *result.DomainDNSGetEmailForwardingResult.Forwards, 2)

		forwards := *result.DomainDNSGetEmailForwardingResult.Forwards
		assert.Equal(t, []EmailForward{
			{Mailbox: "info", MailboxID: "106551", ForwardTo: "user@gmail.com"},
			{Mailbox: "support", MailboxID: "106552", ForwardTo: "support@company.com"},
		}, forwards)
	})

	t.Run("empty_forwarding_list", func(t *testing.T) {
		t.Parallel()
		emptyResponse := `
			<?xml version="1.0" encoding="utf-8"?>
			<ApiResponse Status="OK" xmlns="http://api.namecheap.com/xml.response">
				<Errors />
				<Warnings />
				<RequestedCommand>namecheap.domains.dns.getEmailForwarding</RequestedCommand>
				<CommandResponse Type="namecheap.domains.dns.getEmailForwarding">
					<DomainDNSGetEmailForwardingResult Domain="example.com" />
				</CommandResponse>
				<Server>PHX01SBAPIEXT06</Server>
				<GMTTimeDifference>--4:00</GMTTimeDifference>
				<ExecutionTime>0.123</ExecutionTime>
			</ApiResponse>
		`

		mockServer := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			_, _ = writer.Write([]byte(emptyResponse))
		}))
		defer mockServer.Close()

		client := setupClient(nil)
		client.BaseURL = mockServer.URL

		result, err := client.DomainsDNS.GetEmailForwardingWithContext(context.Background(), "example.com")
		if err != nil {
			t.Fatal("Unable to get email forwarding", err)
		}

		assert.Equal(t, "example.com", *result.DomainDNSGetEmailForwardingResult.Domain)
		assert.Nil(t, result.DomainDNSGetEmailForwardingResult.Forwards)
	})

	t.Run("doxml_failure_bad_url", func(t *testing.T) {
		t.Parallel()
		client := setupClient(nil)
		client.BaseURL = "://bad"

		_, err := client.DomainsDNS.GetEmailForwardingWithContext(context.Background(), "example.com")
		assert.Error(t, err)
	})

	t.Run("server_respond_with_error", func(t *testing.T) {
		t.Parallel()
		errorResponse := `
			<?xml version="1.0" encoding="utf-8"?>
			<ApiResponse Status="ERROR" xmlns="http://api.namecheap.com/xml.response">
				<Errors>
					<Error Number="2019166">Domain is not associated with your account</Error>
				</Errors>
				<Warnings />
				<RequestedCommand>namecheap.domains.dns.getEmailForwarding</RequestedCommand>
				<CommandResponse />
				<Server>PHX01SBAPIEXT06</Server>
				<GMTTimeDifference>--4:00</GMTTimeDifference>
				<ExecutionTime>0.123</ExecutionTime>
			</ApiResponse>
		`

		mockServer := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			_, _ = writer.Write([]byte(errorResponse))
		}))
		defer mockServer.Close()

		client := setupClient(nil)
		client.BaseURL = mockServer.URL

		_, err := client.DomainsDNS.GetEmailForwardingWithContext(context.Background(), "example.com")
		assert.EqualError(t, err, "Domain is not associated with your account (2019166)")
	})
}
