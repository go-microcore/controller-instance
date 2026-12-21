# ADR-0019: TLS Profile as a Listener Extension

**Status:** Accepted

## Context

Microcore Gateway must support encrypted downstream connections without coupling application transport identity to transport security.

HTTP and gRPC are distinct application transport types with different processing requirements. Both may require encrypted and unencrypted access.

Modeling HTTPS and gRPC-over-TLS as separate Listener types would duplicate transport configuration and mix application protocol semantics with security configuration.

The Gateway therefore needs a way to extend an existing Listener with TLS capabilities while preserving its original transport identity and configuration.

## Alternatives Considered

### 1. Introduce Separate HTTPS and GRPCS Listener Types

Represent encrypted HTTP and gRPC endpoints as additional Listener types.

This makes security configuration explicit at the Listener level but duplicates transport concepts and complicates shared behavior between encrypted and unencrypted endpoints.

### 2. Add TLS Configuration Directly to the Listener

Place all certificate and TLS-specific properties directly on the Listener entity.

This keeps the configuration in one resource but mixes transport configuration with security configuration and makes TLS lifecycle management less explicit.

### 3. Model TLS as a Dedicated Listener Child Resource

Introduce a TLS Profile associated with an existing Listener. The profile defines an additional encrypted endpoint and its TLS configuration.

This preserves the distinction between application transport and security while providing an explicit lifecycle boundary for TLS configuration.

## Decision

Microcore models TLS configuration through a dedicated TLS Profile associated with a Listener.

A Listener retains its original transport type:

- `HTTP`
- `GRPC`

A TLS Profile extends that Listener with an additional encrypted endpoint, defined by its own address and port, together with the TLS certificate configuration required to terminate downstream connections.

The relationship between a Listener and its TLS Profile is one-to-one.

The presence of a TLS Profile does not change the Listener's transport identity and does not implicitly enable HTTP-to-HTTPS redirection.

The infrastructure adapter is responsible for translating the TLS Profile into the target platform's downstream TLS configuration.

## Consequences

**Benefits:**

- Application transport identity remains independent of transport security.
- HTTP and gRPC can support TLS without introducing additional Listener types.
- Plaintext and encrypted endpoints can coexist.
- TLS configuration has an explicit domain resource and lifecycle.
- Infrastructure-specific TLS implementation details remain outside the domain model.

**Trade-offs and constraints:**

- TLS Profile lifecycle must remain consistent with its parent Listener.
- Infrastructure adapters must translate TLS configuration according to target-specific capabilities.
- Certificate and private-key handling requires appropriate security controls.
- TLS enablement and HTTP-to-HTTPS redirection remain separate configuration concerns.
- The model currently defines downstream TLS termination; it does not imply upstream TLS support.

## References

- ADR-0001: Infrastructure-Agnostic Gateway Model
- ADR-0002: Infrastructure Adapter Architecture
- ADR-0013: Transport-Oriented Gateway Listeners

- [Envoy Downstream TLS Configuration](https://www.envoyproxy.io/docs/envoy/latest/intro/arch_overview/security/ssl.html)
- [Envoy Listener Configuration](https://www.envoyproxy.io/docs/envoy/latest/api-v3/config/listener/v3/listener.proto)