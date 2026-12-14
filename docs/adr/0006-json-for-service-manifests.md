# 6. JSON for service manifests

Date: 2026-12-14
Status: Accepted

## Context

Nawdd needs to know which services to expect on the server: their
name, who manages them, their local port and how to check their
health. Later, the same description will hold each service's
allowlist. This information is written by people, by hand, and read
by Nawdd. The format must:

- be easy to read and edit by hand;
- avoid external dependencies where possible (see
  [ADR 4](0004-go-as-the-implementation-language.md));
- be strict: a misspelled key in a security-relevant field, such as
  an allowlist, must not be silently ignored.

## Decision

Each service is described by a manifest: one JSON file per service,
with the same format for Nawdd's own apps and for third-party ones. A
`kind` field says who manages the service (`process`,
`windows-service`, `systemd` or `docker`). Keys are written in
camelCase.

Manifests are read with `encoding/json` from the standard library,
and unknown keys are rejected.

## Alternatives considered

- **YAML.** The most common format for configuration, and it allows
  comments. Rejected: it needs an external dependency, it infers types
  in surprising ways (YAML 1.1 reads an unquoted `NO` as `false`), and
  it is
  sensitive to indentation.
- **TOML.** Readable, allows comments and has explicit types.
  Rejected for now: it needs an external dependency, and JSON is
  enough for manifests this small.
- **Configuration in Go code.** Rejected: every change would require
  rebuilding Nawdd, and manifests for third-party apps are written by
  the people who run the server, not by Nawdd's developers.
- **Separate formats for own and third-party apps.** Rejected: both
  need the same information to be supervised and reached through
  Nawdd. The differences fit in the `kind` field.

## Consequences

- Reading manifests adds no dependencies.
- JSON does not allow comments. Fields must be explained outside the
  files: in the examples, in the code and in the
  [design document](../design.md).
- Misspelled keys are reported when the manifest is loaded, instead of
  being silently ignored.
- A JSON Schema can be published later, so that editors can complete
  and validate manifests.
- Only the loading code knows about JSON. The rest of Nawdd works with
  the `Manifest` type, so changing the format later would be contained.
