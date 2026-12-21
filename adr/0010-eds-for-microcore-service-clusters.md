# ADR-0010: EDS for Microcore Service Clusters

**Status:** Accepted

## Context

Microcore services may run multiple instances simultaneously. Their availability changes dynamically as instances register, send heartbeats, become unavailable, or are removed from the system.

Gateway routing must be able to distribute traffic across available instances without requiring users to configure each instance as an individual upstream endpoint.

The Controller already maintains service instance registration and availability information. This makes it the appropriate source for determining which instances should receive Gateway traffic.

Envoy provides Endpoint Discovery Service (EDS), which allows endpoint assignments to be updated independently of the corresponding Cluster configuration.

The architecture must connect Microcore's service discovery lifecycle to Envoy's endpoint discovery mechanism while keeping Envoy-specific details outside the domain model.

## Alternatives Considered

### 1. Configure Each Service Instance as a Separate STATIC Endpoint

Generate static endpoint assignments from the instances currently known to the Controller.

This approach is straightforward but does not provide a clear separation between cluster configuration and dynamically changing endpoint membership. It also requires regenerating cluster resources whenever instance availability changes.

### 2. Use STRICT_DNS for Microcore Services

Represent each service through a DNS-based cluster and rely on DNS records to discover its instances.

This approach delegates endpoint discovery to DNS but requires an external DNS mechanism that accurately reflects Microcore instance registration and availability.

It also introduces an additional dependency between service lifecycle management and DNS record maintenance.

### 3. Use EDS for Microcore Service Clusters

Maintain one logical cluster per Microcore service and publish its available instances through EDS.

This approach separates stable cluster configuration from dynamically changing endpoint membership and directly integrates with Controller-managed instance discovery.

## Decision

Automatically discovered Microcore services use Envoy Endpoint Discovery Service (EDS).

The Controller creates a logical upstream cluster for each eligible Microcore service.

Each cluster represents the service rather than an individual instance. Its endpoint assignment contains the currently eligible instances of that service.

The Controller derives endpoint membership from its service instance registry and availability state.

Only instances considered active by the Controller are included in the corresponding EDS endpoint assignment.

When the available instance set changes, the Controller regenerates the endpoint assignment while preserving the logical identity of the service cluster.

A service with no active instances retains its logical cluster but receives an empty endpoint assignment.

This allows the Gateway configuration to continue representing the service even when no instances are currently available.

The Envoy adapter is responsible for translating Microcore service instance information into Envoy EDS resources.

## Consequences

**Benefits:**

- Service clusters remain independent of individual instance lifecycles.
- Endpoint membership can change without redefining the logical service cluster.
- Gateway traffic is directed only to instances considered active by the Controller.
- Microcore service discovery integrates directly with Envoy's native endpoint discovery mechanism.
- Services with temporarily unavailable instances remain represented in Gateway configuration.

**Trade-offs and constraints:**

- The Controller must maintain accurate instance availability information.
- Endpoint assignments must be regenerated when relevant instance state changes.
- An empty endpoint assignment means the cluster has no available destinations and cannot successfully forward traffic.
- The Controller must handle endpoint discovery and address resolution failures.
- Cluster identity and EDS assignment identity must remain consistent.

## References

- ADR-0009: Hybrid Cluster Discovery
- ADR-0011: Inline Endpoints for User-Defined Clusters
- ADR-0012: Active Instance Endpoint Discovery

- [Envoy Endpoint Discovery Service](https://www.envoyproxy.io/docs/envoy/latest/api-v3/service/discovery/v3/eds.proto)
- [Envoy Cluster Configuration](https://www.envoyproxy.io/docs/envoy/latest/api-v3/config/cluster/v3/cluster.proto)