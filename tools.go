package domaintrips

import "context"

// WhoisLookup returns the registration record of a domain: registrar, key dates,
// status codes with explanations, nameservers and DNSSEC.
func (c *Client) WhoisLookup(ctx context.Context, domain string) (*Result, error) {
	return c.Call(ctx, "whois-lookup", map[string]string{"domain": domain})
}

// DNSLookup returns DNS records for a host. recordType is optional, for example "MX".
func (c *Client) DNSLookup(ctx context.Context, domain, recordType string) (*Result, error) {
	in := map[string]string{"domain": domain}
	if recordType != "" {
		in["type"] = recordType
	}
	return c.Call(ctx, "dns-lookup", in)
}

// SSLChecker audits a TLS server and grades it from A+ to F.
func (c *Client) SSLChecker(ctx context.Context, host string) (*Result, error) {
	return c.Call(ctx, "ssl-checker", map[string]string{"host": host})
}

// IPLookup returns location, network owner, ASN and reverse DNS for an IP address, domain or ASN.
func (c *Client) IPLookup(ctx context.Context, query string) (*Result, error) {
	return c.Call(ctx, "ip-lookup", map[string]string{"query": query})
}
