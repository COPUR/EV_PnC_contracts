# EV_PnC_contracts

Shared EV PnC contracts, governed by [ADR-0026](https://github.com/COPUR/EV_PNC_docs/blob/main/docs/adr/0026-context-per-repository-standard.md).

This repository uses independent semantic versions. The current version is in VERSION. Consumers pin a release tag matching that version, prefixed with v, or the Maven artifact com.evpnc:ev-pnc-contracts. Incompatible changes require a major version and review by the consuming contexts.

| Directory | Contents |
|---|---|
| protocols/ocpi/2.2.1/ | Initial OCPI 2.2.1 session subset |
| protocols/ocpp/2.0.1/ | Initial OCPP 2.0.1 heartbeat and transaction event subsets |
| protocols/iso15118/2/ | Internal subset of ISO 15118-2 authorization data |
| openapi/, asyncapi/ | Cross-context APIs and events |
| kernel/ | Money, foreign-exchange rates and identifiers |
| src/main/java/ | Java 25 shared-kernel value objects and contract-loading port |
| consumers/ | Consumer expectations and synthetic fixtures |

**Scope of this initial version:** the protocol files are original adapter subsets. They are not complete OCPI, OCPP or ISO 15118 specifications, and licensed upstream specifications are not redistributed here. Existing repositories, including EV_PNC_ocpi-model, EV_PNC_hub-contracts and the Consent-specific EV_PnC_Consent_contracts, remain unchanged.

Every field carrying personal data is marked with pii set to true. Telemetry anonymizes data at its edge, and ML consumes only the anonymized telemetry event through a separate port.

## Tests

    go -C tools test ./...
    mvn -B verify

Add or update a consumer file in consumers/ when a context starts consuming a contract. The tests check that every field required by each consumer remains present, required by the provider, and of the expected type. They also validate synthetic fixtures and personal-data annotations.

## Licence

Apache-2.0. See [LICENSE](LICENSE).
