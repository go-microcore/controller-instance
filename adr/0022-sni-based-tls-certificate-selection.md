# ADR-0022: SNI-Based TLS Certificate Selection

**Status:** Accepted

## Context

Microcore Gateway supports TLS Profiles containing multiple downstream TLS certificates.

A single encrypted endpoint may serve multiple hostnames, each requiring a different certificate. Selecting the appropriate certificate must happen during the TLS handshake, before HTTP request routing takes place.

TLS Server Name Indication (SNI) provides the hostname information required to select a certificate during this process.

The Gateway therefore needs a certificate-selection strategy that supports multiple hostnames on the same TLS endpoint without requiring separate Listeners or TLS Profiles for every certificate.

## Alternatives Considered

### 1. Restrict Each TLS Profile to One Certificate

Require a separate TLS Profile and encrypted endpoint for every certificate.

This simplifies certificate selection but introduces unnecessary endpoint duplication and makes multi-domain deployments more difficult to manage.

### 2. Select Certificates After HTTP Routing

Terminate TLS using a default certificate and select application-specific certificates after the HTTP request has been processed.

This is not viable for normal TLS certificate selection because the certificate must be presented during the handshake, before HTTP routing can occur.

### 3. Select Certificates Using SNI

Allow a TLS Profile to contain multiple certificates and select the appropriate certificate according to the SNI hostname supplied by the client.

This supports multiple TLS identities on one endpoint and uses a standard TLS protocol mechanism.

## Decision

Microcore uses SNI-based certificate selection for TLS Profiles containing multiple certificates.

Each certificate defines the server names for which it is valid.

The infrastructure adapter translates these names into target-specific TLS certificate-selection configuration.

For Envoy, the adapter uses TLS Inspector and SNI-based filter-chain matching to select the appropriate downstream TLS configuration.

Certificate server names must be consistent with the certificate's Subject Alternative Names (SANs).

Conflicting or overlapping server-name definitions within the same TLS Profile must be rejected during configuration validation to avoid ambiguous certificate selection.

Certificate selection is performed during the TLS handshake and remains independent of subsequent HTTP Virtual Host and route matching.

## Consequences

**Benefits:**

- Multiple certificates can share one TLS endpoint.
- Deployments can serve multiple TLS identities without creating additional Listeners.
- Certificate selection follows a standard TLS protocol mechanism.
- TLS certificate selection remains separate from application-level routing.
- The domain model does not depend on Envoy filter-chain structures.

**Trade-offs and constraints:**

- Clients must provide an appropriate SNI hostname for deterministic certificate selection.
- Certificate SANs and configured server names must remain consistent.
- Ambiguous server-name configurations must be rejected.
- Infrastructure adapters must support equivalent SNI-based selection or document their limitations.
- Certificate selection does not replace HTTP Virtual Host matching or application authorization.

## References

- ADR-0019: TLS Profile as a Listener Extension
- ADR-0020: Independent HTTP and HTTPS Endpoints

- [RFC 6066 — Transport Layer Security Extensions](https://www.rfc-editor.org/rfc/rfc6066)
- [Envoy TLS Inspector](https://www.envoyproxy.io/docs/envoy/latest/configuration/listeners/listener_filters/tls_inspector)
- [Envoy SNI-Based Filter Chain Matching](https://www.envoyproxy.io/docs/envoy/latest/intro/arch_overview/listeners/listener_filters.html)