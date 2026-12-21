# ADR-0013: Transport-Oriented Gateway Listeners

**Status:** Accepted

## Context

Microcore Gateway must support both HTTP-based traffic and native gRPC communication.

Although gRPC uses HTTP/2 as its transport, HTTP and gRPC represent different application-level communication requirements and may require different Gateway processing behavior.

The Gateway must support independent listener configuration for these traffic types, including different connection manager behavior and protocol-specific processing.

At the same time, TLS must remain an independent configuration concern rather than introducing additional transport types such as HTTPS or GRPCS into the primary Listener model.

The domain model therefore needs a clear distinction between supported application transports without becoming coupled to the underlying Envoy listener and filter architecture.

## Alternatives Considered

### 1. Use a Single Generic Listener Type

Represent every incoming connection through one generic Listener type and infer the required protocol behavior from associated configuration.

This approach minimizes the number of domain concepts but makes transport-specific behavior less explicit and increases the complexity of configuration validation.

### 2. Model HTTP, HTTPS, gRPC, and gRPCS as Separate Listener Types

Define a separate Listener type for every combination of application protocol and transport security.

This approach makes each configuration combination explicit but duplicates concepts and couples transport identity to TLS configuration.

It also makes future security-related extensions more difficult to model independently.

### 3. Use HTTP and GRPC Listener Types with Independent TLS Configuration

Represent application transport through two Listener types: HTTP and GRPC. Model TLS separately as an optional extension of a Listener.

This approach separates application protocol semantics from transport security and avoids duplicating Listener types.

## Decision

Microcore Gateway defines two Listener types:

- `HTTP`
- `GRPC`

The Listener type identifies the application protocol behavior expected by the Gateway.

HTTP and gRPC listeners are independently configurable and may use different processing pipelines.

TLS is modeled separately through an associated TLS Profile rather than through additional Listener types.

Consequently, an HTTP Listener may have a corresponding TLS endpoint for HTTPS traffic, while a GRPC Listener may have a corresponding TLS endpoint for gRPC over TLS.

The original plaintext endpoint remains independently defined. The presence of TLS configuration does not change the Listener's application protocol identity.

The domain model must not introduce `HTTPS` or `GRPCS` as additional Listener types merely to represent transport security.

Infrastructure adapters are responsible for translating these transport and security concepts into the listener structures required by their target platforms.

## Consequences

**Benefits:**

- Application protocol and transport security remain separate concerns.
- HTTP and gRPC processing behavior can be configured independently.
- TLS support does not require additional domain Listener types.
- The model avoids duplicating configuration concepts for plaintext and encrypted endpoints.
- Infrastructure-specific listener representations remain isolated within adapters.

**Trade-offs and constraints:**

- Infrastructure adapters must translate a single domain Listener into the appropriate platform-specific endpoints when TLS is configured.
- HTTP and gRPC listeners may require different protocol-specific configuration and validation.
- TLS configuration must preserve the application protocol semantics of its parent Listener.
- The domain model does not directly represent every possible infrastructure-level listener configuration.

## References

- ADR-0001: Infrastructure-Agnostic Gateway Model
- ADR-0002: Infrastructure Adapter Architecture
- ADR-0019: TLS Profile as Listener Extension
- ADR-0020: Independent HTTP and HTTPS Endpoints

- [Envoy HTTP Connection Manager](https://www.envoyproxy.io/docs/envoy/latest/configuration/http/http_conn_man/http_conn_man)
- [gRPC over HTTP/2](https://github.com/grpc/grpc/blob/master/doc/PROTOCOL-HTTP2.md)