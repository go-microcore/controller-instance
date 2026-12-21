# ADR-0015: Listener-Scoped Route Configurations

**Status:** Accepted

## Context

Microcore Gateway supports multiple Listeners, each potentially serving multiple Virtual Hosts and their associated routes.

The domain model establishes that every Virtual Host belongs to exactly one Listener. Consequently, routing configuration must preserve this ownership relationship when translated into infrastructure-specific resources.

Envoy uses RouteConfiguration resources to group Virtual Hosts and their routes. HTTP Connection Managers reference these resources through the Route Discovery Service (RDS).

A RouteConfiguration is not inherently an HTTP or HTTPS resource. It represents a routing configuration that can be consumed by compatible HTTP Connection Managers.

The Controller must determine how domain-level Virtual Hosts and routes are grouped into infrastructure-level routing configurations without introducing unnecessary duplication or coupling to individual connection endpoints.

## Alternatives Considered

### 1. Create a Separate RouteConfiguration for Every Virtual Host

Generate one RouteConfiguration per Virtual Host and associate it with the corresponding Listener.

This approach provides strong isolation between Virtual Hosts but increases the number of routing resources and prevents them from being grouped naturally according to their Listener ownership.

### 2. Create One Global RouteConfiguration

Place all Virtual Hosts and routes into a single RouteConfiguration shared by every Listener.

This approach minimizes the number of routing resources but mixes unrelated routing contexts and makes Listener-specific configuration more difficult to maintain.

### 3. Create One RouteConfiguration per Listener

Group all Virtual Hosts belonging to the same Listener into a single RouteConfiguration.

This approach preserves domain ownership, allows multiple Virtual Hosts to share a routing configuration, and avoids unnecessary duplication.

## Decision

Microcore generates a separate RouteConfiguration for each Listener that has routing configuration.

All Virtual Hosts belonging to the same Listener are included in that Listener's RouteConfiguration, together with their associated routes.

This establishes a direct mapping between the domain-level Listener ownership hierarchy and the generated routing configuration.

HTTP Connection Managers associated with the same Listener may reference the corresponding RouteConfiguration through RDS.

The RouteConfiguration represents hostname-based routing configuration and is not modeled as an HTTP or HTTPS-specific domain resource.

If multiple infrastructure-level listeners represent different security endpoints derived from the same domain Listener, they may reference the same logical routing configuration when their routing semantics are identical.

Infrastructure-specific resource names and references remain the responsibility of the corresponding adapter.

## Consequences

**Benefits:**

- Routing resources follow the domain ownership relationship between Listeners and Virtual Hosts.
- Multiple Virtual Hosts can share one routing configuration.
- Routing configuration is not unnecessarily duplicated across compatible endpoints.
- HTTP and TLS-enabled endpoints can reuse the same logical routing configuration.
- The model avoids introducing transport-security concepts into routing ownership.

**Trade-offs and constraints:**

- The adapter must group Virtual Hosts and routes by their parent Listener.
- Changes to a Listener's routing configuration may require regenerating its complete RouteConfiguration.
- Resource references must remain consistent across generated HTTP Connection Managers.
- Virtual Hosts belonging to different Listeners must not be merged into the same Listener-scoped routing configuration.
- Target infrastructure constraints may impose additional restrictions on shared routing resources.

## References

- ADR-0013: Transport-Oriented Gateway Listeners
- ADR-0014: Virtual Host-Based Routing

- [Envoy Route Configuration](https://www.envoyproxy.io/docs/envoy/latest/api-v3/config/route/v3/route.proto)
- [Envoy HTTP Connection Manager](https://www.envoyproxy.io/docs/envoy/latest/api-v3/config/filter/network/http_connection_manager/v2/http_connection_manager.proto)
- [Envoy Route Discovery Service](https://www.envoyproxy.io/docs/envoy/latest/api-v3/service/route/v3/rds.proto)