# 4. Go as the implementation language

Date: 2026-12-03
Status: Accepted

## Context

[ADR 3](0003-embed-tailscale-with-tsnet.md) requires embedding Tailscale in Nawdd, and tsnet only exists for
Go. Beyond that, Nawdd must:

- run on Windows, macOS and Linux;
- install as a system service with as few dependencies as possible;
- launch and watch processes, proxy HTTP traffic and do many things
  concurrently.

## Decision

We will write Nawdd in Go. The minimum version in [`go.mod`](../../go.mod) is set to
the minor release (`go 1.27`), not a specific patch release.

## Alternatives considered

- **Rust.** Rejected: no tsnet equivalent, so it would need
  libtailscale through C bindings or the system client, and a steeper
  learning curve for this project.
- **Node.js or Python.** Rejected: no tsnet equivalent, and they need
  a runtime installed on the server, which makes running Nawdd as a
  system service harder.
- **C# (.NET).** Rejected: very good on Windows, but no tsnet
  equivalent either.

## Consequences

- Nawdd builds into a single binary with no runtime dependencies, and
  can be cross-compiled for every platform from any machine
  (`GOOS=windows go build`).
- The standard library covers most needs: `os/exec` for supervising
  processes, `net/http` and `httputil.ReverseProxy` for the gateway,
  and goroutines for concurrency.
- The module path is `github.com/manupedreira/nawdd`, which is also
  where it is downloaded from. Renaming the repository would break it.
- tsnet follows recent Go releases, so the minimum Go version will
  rise over time.
- Code that differs between operating systems (such as installing a
  system service) must be isolated with build tags.
