# ADR-0020: Independent HTTP and HTTPS Endpoints

**Status:** Accepted

## Context

Microcore Gateway supports plaintext HTTP and gRPC listeners and allows TLS Profiles to extend them with encrypted endpoints.

A common deployment pattern is to expose HTTP and HTTPS through a single endpoint, automatically redirecting plaintext requests to HTTPS.

However, this behavior is not universally appropriate. Some deployments require both endpoints to remain independently accessible, for example when internal clients use plaintext HTTP while external clients use HTTPS.

The Gateway must support encrypted access without implicitly changing the availability or behavior of the original plaintext endpoint.

## Alternatives Considered

### 1. Replace the Plaintext Endpoint When TLS Is Enabled

Enabling a TLS Profile replaces the original Listener endpoint with an encrypted endpoint.

This simplifies endpoint configuration but removes the ability to serve plaintext and encrypted traffic independently.

### 2. Automatically Redirect Plaintext Traffic to HTTPS

Keep the plaintext endpoint active but redirect incoming HTTP requests to the corresponding HTTPS endpoint whenever TLS is configured.

This provides a convenient secure-by-default behavior but makes TLS configuration implicitly control request redirection.

### 3. Preserve Independent Plaintext and TLS Endpoints

Keep the original Listener endpoint active and expose an additional encrypted endpoint through its TLS Profile.

This separates endpoint availability from redirection policy and supports deployments with different transport requirements.

## Decision

A TLS Profile adds an independent encrypted endpoint to its parent Listener.

The original Listener endpoint remains available with its original transport configuration.

For an HTTP Listener, this allows HTTP and HTTPS endpoints to coexist.

For a gRPC Listener, this allows plaintext gRPC and gRPC over TLS to coexist.

Enabling TLS does not automatically disable, replace, or redirect traffic from the original endpoint.

HTTP-to-HTTPS redirection is an independent Gateway behavior and must be configured separately.

## Consequences

**Benefits:**

- Plaintext and encrypted endpoints can coexist.
- TLS configuration does not implicitly alter existing endpoint availability.
- Internal and external clients can use different connection requirements.
- Deployments retain control over HTTP-to-HTTPS redirection.
- The same Listener transport configuration can serve both endpoint types.

**Trade-offs and constraints:**

- Deployments must explicitly manage the exposure and security implications of plaintext endpoints.
- Additional endpoints require independent address and port allocation.
- Infrastructure adapters must represent both endpoints without conflating their transport identities.
- Enabling TLS alone does not guarantee that all client traffic uses encryption.

## References

- ADR-0013: Transport-Oriented Gateway Listeners
- ADR-0019: TLS Profile as a Listener Extension

- [Envoy Listener Configuration](https://www.envoyproxy.io/docs/envoy/latest/api-v3/config/listener/v3/listener.proto)
- [Envoy Downstream TLS Configuration](https://www.envoyproxy.io/docs/envoy/latest/intro/arch_overview/security/ssl.html)