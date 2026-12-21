# ADR-0021: Configurable HTTPS Redirection

**Status:** Accepted

## Context

Microcore Gateway supports independent plaintext HTTP and encrypted HTTPS endpoints.

Although both endpoints may remain available simultaneously, deployments often need to redirect HTTP requests to HTTPS to enforce encrypted browser access.

TLS enablement and HTTP redirection represent different concerns:

- TLS determines whether an encrypted endpoint is available.
- Redirection determines how the plaintext HTTP endpoint handles incoming requests.

Coupling these behaviors would prevent deployments from enabling TLS while retaining independent HTTP access.

The Gateway therefore needs an explicit and configurable redirection policy.

## Alternatives Considered

### 1. Always Redirect HTTP When TLS Is Enabled

Automatically redirect every HTTP request to HTTPS whenever the associated Listener has a TLS Profile.

This provides a simple secure-by-default behavior but prevents deployments from independently controlling plaintext traffic.

### 2. Never Perform Gateway-Level Redirection

Leave HTTP and HTTPS behavior entirely to upstream applications or external infrastructure.

This avoids additional Gateway behavior but requires every deployment to implement and maintain its own redirection mechanism.

### 3. Make HTTP-to-HTTPS Redirection Independently Configurable

Allow deployments to enable or disable redirection separately from TLS endpoint configuration.

This preserves independent endpoint availability while providing centralized control over redirection behavior.

## Decision

HTTP-to-HTTPS redirection is an independent, configurable Gateway behavior.

The presence of a TLS Profile does not automatically enable redirection.

When redirection is enabled for an HTTP Listener with a configured TLS endpoint, the plaintext HTTP endpoint redirects eligible incoming requests to the corresponding HTTPS endpoint.

When redirection is disabled, the HTTP endpoint continues processing requests through its normal HTTP pipeline.

The redirection behavior is implemented by the infrastructure adapter using target-specific mechanisms.

This decision does not define automatic redirection for gRPC traffic.

## Consequences

**Benefits:**

- TLS enablement and redirection policy remain independent.
- Deployments can retain plaintext HTTP access when required.
- HTTP-to-HTTPS enforcement can be managed centrally.
- Redirection behavior does not need to be implemented independently by upstream services.
- Infrastructure-specific redirect mechanisms remain outside the Gateway domain model.

**Trade-offs and constraints:**

- Redirection requires a valid TLS endpoint.
- Deployments must explicitly choose their desired HTTP behavior.
- Redirect configuration must be translated consistently by infrastructure adapters.
- Incorrect external proxy or forwarded-header configuration may affect the determination of the original request scheme.
- This decision does not establish a universal redirect status code or method-preservation policy; those details belong to the relevant implementation contract.

## References

- ADR-0019: TLS Profile as a Listener Extension
- ADR-0020: Independent HTTP and HTTPS Endpoints

- [Envoy Redirect Configuration](https://www.envoyproxy.io/docs/envoy/latest/api-v3/config/route/v3/route_components.proto)
- [Envoy HTTP Connection Manager](https://www.envoyproxy.io/docs/envoy/latest/api-v3/extensions/filters/network/http_connection_manager/v3/http_connection_manager.proto)