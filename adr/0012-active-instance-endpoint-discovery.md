# ADR-0012: Active Instance Endpoint Discovery

**Status:** Accepted

## Context

Microcore Controller maintains the lifecycle and availability state of registered service instances.

An instance may be registered successfully but later become unavailable because of missed heartbeats, process failure, network interruption, or other operational conditions.

Gateway endpoint discovery must reflect the current availability state of service instances rather than treating every registered instance as an eligible traffic destination.

The Controller maintains instance lifecycle information and applies availability transitions based on heartbeat monitoring. The Envoy adapter must use this information when generating EDS endpoint assignments.

The architecture must also distinguish between temporary unavailability and permanent removal so that endpoint membership accurately reflects the Controller's service discovery state.

## Alternatives Considered

### 1. Include Every Registered Instance

Publish all registered instances as Gateway endpoints regardless of their current availability state.

This approach minimizes filtering and preserves all known instances in the endpoint assignment.

However, registered instances may no longer be able to process traffic, resulting in requests being routed to unavailable destinations.

### 2. Delegate Availability Detection Exclusively to Envoy

Publish all registered instances and rely on Envoy health checks and outlier detection to identify unavailable endpoints.

This approach delegates runtime health assessment to the data plane but does not fully reflect Microcore's own instance lifecycle and availability decisions.

It also introduces differences between Controller-managed service availability and Envoy-observed endpoint health.

### 3. Publish Only Active Instances

Use the Controller's authoritative instance availability state to determine which instances are included in EDS endpoint assignments.

This approach aligns Gateway endpoint membership with Microcore service discovery and avoids publishing instances already considered unavailable by the Controller.

## Decision

Microcore publishes only active service instances as endpoints for automatically discovered service clusters.

The Controller's instance lifecycle and availability state is the authoritative source for determining endpoint eligibility.

Instances that are not active are excluded from the generated EDS endpoint assignments.

When an instance becomes active, it becomes eligible for inclusion in the corresponding service endpoint assignment.

When an instance transitions to a stale or otherwise unavailable state, it is excluded from subsequent endpoint assignments.

When an instance is permanently removed, it is likewise absent from the generated endpoint assignment.

A service with no active instances retains its logical cluster and receives an empty endpoint assignment.

This decision establishes Controller-managed availability as the basis for EDS endpoint membership. Envoy may still apply its own health checks and runtime endpoint health mechanisms, but those mechanisms do not replace Microcore's service discovery lifecycle.

## Consequences

**Benefits:**

- Gateway endpoint membership reflects Microcore's service availability decisions.
- Instances known to be unavailable are not intentionally published as eligible traffic destinations.
- Temporary instance failures can be reflected through endpoint assignment updates.
- Service clusters remain stable even when their active endpoint count changes.
- Controller and Gateway service discovery semantics remain aligned.

**Trade-offs and constraints:**

- Endpoint availability depends on the accuracy and timeliness of Controller instance state.
- Heartbeat monitoring and availability transitions affect Gateway routing.
- Changes in instance state require corresponding endpoint assignment updates.
- An empty endpoint assignment leaves the service without available upstream destinations.
- Controller-managed availability and Envoy runtime health assessment remain separate mechanisms and must not be treated as interchangeable.

## References

- ADR-0009: Hybrid Cluster Discovery
- ADR-0010: EDS for Microcore Service Clusters

- [Envoy Endpoint Discovery Service](https://www.envoyproxy.io/docs/envoy/latest/api-v3/service/discovery/v3/eds.proto)
- [Envoy Endpoint Health Status](https://www.envoyproxy.io/docs/envoy/latest/api-v3/config/core/v3/health_check.proto)