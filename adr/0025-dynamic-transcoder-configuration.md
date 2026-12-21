# ADR-0025: Dynamic Transcoder Configuration

**Status:** Accepted

## Context

Microcore Gateway uses gRPC-JSON transcoding to expose HTTP/JSON access to service operations.

The set of available services and their Protocol Buffer contracts changes as services are registered, updated, or removed.

Embedding service descriptors directly into static Envoy configuration would require rebuilding or manually updating Gateway configuration whenever the available service contracts change.

Microcore Controller already manages service registration and discovery. Registered service instances provide the descriptors needed to construct the Gateway's transcoding configuration.

The Gateway therefore needs a dynamic mechanism to derive and distribute transcoder configuration from the currently available service contracts.

## Alternatives Considered

### 1. Use Static Descriptor Configuration

Package all service descriptors into a static Gateway configuration and update them through deployment procedures.

This is straightforward for fixed environments but requires manual configuration updates and does not naturally follow service lifecycle changes.

### 2. Maintain Transcoder Configuration Independently

Introduce a separate manually managed descriptor registry dedicated to HTTP/gRPC transcoding.

This separates descriptor management from service discovery but creates another source of truth and additional synchronization requirements.

### 3. Derive Transcoder Configuration from Registered Service Descriptors

Use descriptors reported by registered Microcore service instances to dynamically construct and publish the transcoder configuration.

This reuses existing service contract information and allows the Gateway configuration to follow the service lifecycle managed by the Controller.

## Decision

Microcore Controller dynamically derives gRPC-JSON transcoder configuration from Protocol Buffer service descriptors reported by registered non-system service instances.

The Controller collects and merges the available `FileDescriptorSet` definitions, maintaining consistency by file name. Conflicting definitions for the same file name are treated as configuration errors rather than silently merged.

Multiple instances of the same service are expected to expose identical descriptors. Therefore, the Controller uses one instance's descriptor set as the representative contract for that service.

The resulting descriptor configuration is used to generate the Envoy gRPC-JSON transcoder extension configuration.

The extension is distributed dynamically through xDS Extension Configuration Discovery Service (ECDS).

Service registration and descriptor changes therefore participate in the normal Gateway configuration generation and publication lifecycle.

## Consequences

**Benefits:**

- Transcoder configuration follows registered service contracts.
- Static descriptor deployment is not required for every service change.
- The Controller reuses existing service discovery information.
- Descriptor conflicts are detected instead of producing ambiguous transcoder configuration.
- Envoy receives updated transcoder configuration through the existing xDS control plane.

**Trade-offs and constraints:**

- Service instances must report valid and consistent Protocol Buffer descriptors.
- Descriptor collection and merging become part of Gateway configuration generation.
- Conflicting definitions can prevent generation of a valid configuration.
- Changes to registered services may trigger transcoder configuration updates.
- The Controller must maintain consistency between generated routes and the descriptors available to the transcoder.
- Dynamic extension delivery depends on the target infrastructure supporting an equivalent configuration-discovery mechanism.

## References

- ADR-0003: Envoy xDS as Configuration Adapter
- ADR-0005: xDS Snapshot-Based Configuration
- ADR-0006: xDS Aggregated Discovery Service
- ADR-0024: HTTP/gRPC JSON Transcoding

- [Envoy Extension Configuration Discovery Service](https://www.envoyproxy.io/docs/envoy/latest/configuration/overview/xds_api.html)
- [Envoy gRPC-JSON Transcoder Filter](https://www.envoyproxy.io/docs/envoy/latest/configuration/http/http_filters/grpc_json_transcoder_filter)
- [Protocol Buffers — Descriptor Sets](https://protobuf.dev/programming-guides/descriptor/)