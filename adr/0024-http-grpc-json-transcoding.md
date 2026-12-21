# ADR-0024: HTTP/gRPC JSON Transcoding

**Status:** Accepted

## Context

Microcore services expose gRPC APIs defined through Protocol Buffer service contracts.

Although gRPC provides a strongly typed service-to-service communication model, external HTTP clients and browser-based applications may require a conventional JSON/HTTP interface.

Maintaining separate HTTP and gRPC implementations for the same service operations would introduce duplicated API logic and increase the risk of behavioral inconsistencies.

Microcore already uses Protocol Buffer service descriptors as part of its service contract model. These descriptors can provide the information required to translate HTTP requests into gRPC calls.

The Gateway therefore needs a mechanism to expose HTTP/JSON access to gRPC services without requiring each service to implement a separate HTTP API.

## Alternatives Considered

### 1. Require Services to Implement Separate HTTP APIs

Each service independently exposes HTTP endpoints alongside its gRPC API.

This provides maximum implementation flexibility but duplicates transport handling and increases maintenance overhead.

### 2. Implement Custom HTTP-to-gRPC Translation in the Controller

Build and maintain a Microcore-specific transcoding engine based on service descriptors and HTTP annotations.

This provides control over translation behavior but duplicates functionality already available in established proxy infrastructure.

### 3. Use Infrastructure-Level gRPC-JSON Transcoding

Delegate HTTP/JSON translation to the Gateway infrastructure using Protocol Buffer descriptors and HTTP mapping annotations.

This avoids duplicating API implementations and keeps transport translation outside application services.

## Decision

Microcore uses infrastructure-level gRPC-JSON transcoding to expose HTTP endpoints for gRPC services.

The Envoy adapter configures the Envoy gRPC-JSON transcoder HTTP filter using Protocol Buffer service descriptors and HTTP mapping annotations.

HTTP mappings are defined through `google.api.http` annotations in service contracts.

The Gateway translates matching HTTP requests into gRPC requests and forwards them to the corresponding upstream service.

Application services remain responsible for their business logic and gRPC API implementation. They do not need to implement separate HTTP handlers for operations exposed through transcoding.

The transcoding mechanism is an infrastructure adapter capability and does not introduce Envoy-specific configuration into the Gateway domain model.

## Consequences

**Benefits:**

- HTTP/JSON clients can access gRPC service operations.
- Services maintain a single application API implementation.
- HTTP endpoint definitions remain part of the service contract.
- The Gateway centralizes transport translation.
- Business logic remains independent of HTTP-specific handling.

**Trade-offs and constraints:**

- HTTP accessibility depends on appropriate HTTP annotations in service contracts.
- The infrastructure adapter must have access to the relevant Protocol Buffer descriptors.
- Transcoding behavior depends on the capabilities and semantics of the target infrastructure.
- HTTP and gRPC clients must account for differences between their respective transport representations.
- Services without suitable HTTP mappings remain accessible through their native gRPC interfaces but are not automatically exposed as equivalent HTTP endpoints.

## References

- ADR-0003: Envoy xDS as Configuration Adapter
- ADR-0005: xDS Snapshot-Based Configuration

- [Google API HTTP Annotations](https://cloud.google.com/endpoints/docs/grpc-service-config/reference/rpc/google.api)
- [Envoy gRPC-JSON Transcoder Filter](https://www.envoyproxy.io/docs/envoy/latest/configuration/http/http_filters/grpc_json_transcoder_filter)
- [Protocol Buffers](https://protobuf.dev/)