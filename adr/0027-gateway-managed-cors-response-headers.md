# ADR-0027: Gateway-Managed CORS Response Headers

**Status:** Accepted

## Context

Microcore Gateway manages CORS policies at the Virtual Host level and uses the Envoy HTTP CORS filter to enforce those policies.

Upstream services may independently generate CORS response headers. If these headers are forwarded unchanged, they can conflict with the policy configured at the Gateway.

For example, an upstream service may return an `Access-Control-Allow-Origin` value that differs from the Gateway's configured policy. Forwarding both upstream and Gateway-generated CORS headers can produce ambiguous or invalid responses.

The Gateway therefore needs a clear ownership model for CORS response headers when a Virtual Host has an explicit CORS Policy.

## Alternatives Considered

### 1. Preserve All Upstream CORS Headers

Forward upstream CORS response headers without modification and allow the Gateway CORS filter to add its own headers.

This preserves application-level behavior but can produce conflicting headers and undermines centralized policy enforcement.

### 2. Always Remove Upstream CORS Headers

Remove upstream CORS response headers from every response, regardless of whether a Gateway CORS Policy is configured.

This establishes strict Gateway ownership but breaks applications that intentionally manage CORS themselves on Virtual Hosts without a Gateway policy.

### 3. Remove Upstream CORS Headers Only When a Gateway Policy Exists

When a Virtual Host has an explicit CORS Policy, remove upstream CORS response headers so that the Gateway policy remains authoritative. Otherwise, preserve upstream headers.

This provides centralized enforcement where explicitly configured without interfering with applications that manage their own CORS behavior.

## Decision

When a Virtual Host has a configured CORS Policy, the Envoy adapter configures the corresponding Virtual Host to remove upstream CORS response headers.

The Gateway CORS filter remains responsible for generating the applicable CORS response headers according to that Virtual Host's policy.

When no Gateway CORS Policy is configured, upstream CORS response headers are preserved.

This establishes conditional ownership:

- **Gateway CORS Policy configured:** Gateway-managed CORS response headers are authoritative.
- **No Gateway CORS Policy:** Upstream CORS response headers remain untouched.

The behavior is implemented through infrastructure-specific response-header configuration and does not introduce Envoy-specific fields into the Gateway domain model.

## Consequences

**Benefits:**

- Explicit Gateway CORS policies remain authoritative.
- Conflicting upstream CORS headers are prevented from overriding or contradicting Gateway policy.
- Applications retain the ability to manage CORS themselves when no Gateway policy is configured.
- CORS ownership is deterministic for each Virtual Host.
- Centralized CORS enforcement does not require changes to upstream application implementations.

**Trade-offs and constraints:**

- Applications cannot override Gateway-managed CORS response headers when a Gateway policy is configured.
- Upstream CORS behavior remains relevant for Virtual Hosts without a Gateway policy.
- Infrastructure adapters must support conditional response-header removal.
- Changes to CORS policy configuration must update the corresponding response-header behavior.
- Removing upstream CORS headers does not replace the Gateway's responsibility to correctly handle preflight and actual cross-origin requests.

## References

- ADR-0026: Virtual Host-Scoped CORS Policies

- [MDN — HTTP Access-Control Response Headers](https://developer.mozilla.org/en-US/docs/Web/HTTP/Headers#cors)
- [Envoy Route Configuration — Response Headers](https://www.envoyproxy.io/docs/envoy/latest/api-v3/config/route/v3/route_components.proto)
- [Envoy CORS Filter](https://www.envoyproxy.io/docs/envoy/latest/configuration/http/http_filters/cors_filter)