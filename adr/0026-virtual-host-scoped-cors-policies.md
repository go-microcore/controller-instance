# ADR-0026: Virtual Host-Scoped CORS Policies

**Status:** Accepted

## Context

Microcore Gateway must support Cross-Origin Resource Sharing (CORS) for browser-based clients accessing services through HTTP endpoints.

Different applications and hostnames may require different cross-origin access policies. A single global CORS configuration would not provide sufficient isolation between independently configured Virtual Hosts.

CORS is a browser-facing HTTP access policy. It does not define upstream service discovery, transport security, or application authorization.

The Gateway therefore needs an explicit ownership boundary for CORS configuration that allows policies to vary between independently routed hostnames.

## Alternatives Considered

### 1. Global Gateway-Level CORS Policy

Apply one CORS policy to all HTTP traffic handled by the Gateway.

This simplifies configuration but prevents different applications from defining independent origin and header restrictions.

### 2. Listener-Scoped CORS Policies

Associate CORS policies with Listeners so that all Virtual Hosts served by the same endpoint share one policy.

This provides separation between endpoints but does not support different CORS requirements for hostnames sharing a Listener.

### 3. Virtual Host-Scoped CORS Policies

Associate CORS policies with individual Virtual Hosts.

This aligns CORS configuration with hostname-based routing and allows each Virtual Host to define its own browser access policy.

## Decision

Microcore associates CORS Policies with Virtual Hosts.

A Virtual Host may have its own CORS Policy, allowing origin restrictions and other CORS settings to be configured independently for each hostname-based routing context.

CORS Policies are supported only for HTTP Listeners. They are not applicable to native gRPC Listener configuration.

The Envoy adapter translates each Virtual Host's CORS Policy into the corresponding Virtual Host-scoped filter configuration using the HTTP CORS filter and per-filter configuration.

The CORS filter is configured in the HTTP Connection Manager, while the policy itself is associated with the relevant Virtual Host.

This preserves the distinction between filter availability and policy ownership.

## Consequences

**Benefits:**

- Different Virtual Hosts can enforce independent CORS policies.
- CORS configuration follows the hostname-based routing model.
- Applications sharing a Listener do not need to share the same browser access policy.
- CORS remains separate from application authorization and upstream service configuration.
- The domain model does not depend on Envoy-specific filter configuration structures.

**Trade-offs and constraints:**

- CORS Policies require an HTTP Virtual Host.
- Infrastructure adapters must translate Virtual Host-scoped policies into their target-specific configuration mechanisms.
- Requests must be associated with the appropriate Virtual Host for its policy to apply.
- Policy changes may require regeneration and publication of the corresponding routing configuration.
- A configured CORS policy does not replace server-side authorization or access control.

## References

- ADR-0001: Infrastructure-Agnostic Gateway Model
- ADR-0014: Virtual Host-Based Routing
- ADR-0015: Listener-Scoped Route Configurations

- [RFC 6454 — The Web Origin Concept](https://www.rfc-editor.org/rfc/rfc6454)
- [MDN — Cross-Origin Resource Sharing (CORS)](https://developer.mozilla.org/en-US/docs/Web/HTTP/CORS)
- [Envoy CORS Filter](https://www.envoyproxy.io/docs/envoy/latest/configuration/http/http_filters/cors_filter)