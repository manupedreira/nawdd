# Nawdd design

This document describes what Nawdd is meant to be and how its parts
fit together. It is rewritten as the design changes. The reasoning
behind each decision lives in the [ADRs](adr/README.md).

**Status:** early development. Only the foundations (phase 0) are in
place; see [Phases](#phases) for what comes next.

## Problem

A home server usually ends up running several services: a media
server, a download client, personal web apps. Reaching them from
outside the home is where things get messy:

- each service is exposed on its own, with its own port and its own
  (often weak) authentication;
- there is no single place to see which devices can reach the server,
  or to revoke one that was lost;
- services crash or stop silently, and nobody notices until they are
  needed;
- ports get opened for a quick test and are never closed again.

Tools exist for each of these problems separately, but someone running
a personal server should not need to be a network administrator to
solve them all.

## Goals

- Be the single entry point to the server's services over a private
  network, with no ports open on the router.
- Know who is behind every connection, and decide per service who is
  allowed in.
- List the devices that can reach the server, and revoke them.
- Supervise the expected services: report their health, restart them,
  and stop, enable, disable or remove them.
- Detect listening ports that no service declares.
- Offer a console to do all of the above, from inside and outside the
  home.
- Run on Windows, macOS and Linux as a single binary.

## Non-goals

- **Replacing Tailscale.** Nawdd builds on top of it.
- **Being a container orchestrator.** Nawdd supervises a handful of
  known services on one machine; it does not schedule workloads across
  machines.
- **Public hosting.** Services are private by default. Any public
  access would be an explicit, later decision.
- **Configuring third-party apps.** Nawdd reports when an app listens
  where it should not, but changing its configuration is up to the
  user.
- **Replacing the OS firewall.** Nawdd checks it, but does not manage
  it.

## Architecture

Nawdd is a single program that runs as a system service on the server.

    Device ──tailnet──▶ Nawdd (tsnet node) ──▶ 127.0.0.1:port ──▶ App
                           │
                           ├─ Gateway       routes and authorizes requests
                           ├─ Supervisor    starts and watches services
                           ├─ Manifests     describe each expected service
                           ├─ Devices       Tailscale API (list, revoke)
                           ├─ Port scanner  finds undeclared listeners
                           └─ Console       web UI over all of the above

- **tsnet node.** Nawdd joins the tailnet as its own node with tsnet,
  and uses WhoIs to identify every connection. See
  [ADR 2](adr/0002-tailscale-as-the-network-layer.md) and
  [ADR 3](adr/0003-embed-tailscale-with-tsnet.md).
- **Manifests.** One JSON file per expected service, with the same
  format for Nawdd's own apps and third-party ones (see
  [ADR 6](adr/0006-json-for-service-manifests.md)). A `kind` field says how
  the service is managed: `process`, `windows-service`, `systemd` or
  `docker`. Each manifest declares the service's name, local port,
  health check, supported operating systems, allowlist and, for own
  apps, how to start it.
- **Supervisor.** Starts own apps as child processes and controls
  third-party services through the adapter for their `kind`.
- **Gateway.** Receives every request from the tailnet and proxies it
  to the right service on loopback.
- **Devices.** Uses the Tailscale API, through Nawdd's own OAuth
  client, to list and revoke devices.
- **Port scanner.** Compares the ports the machine listens on with the
  ones the manifests declare, and reports the rest.
- **Console.** A web UI served by Nawdd itself.

## Request flow

1. A device sends a request to a service name on the tailnet, such as
   `media.example.ts.net`.
2. **Tailscale's policy** decides whether that device may reach
   `tag:nawdd` at all. If not, the connection never arrives.
3. Nawdd finds the manifest for the requested name.
4. Nawdd asks WhoIs who is connecting (a user, a device or a tag) and
   checks it against the manifest's allowlist. If it is not allowed:
   `403 Forbidden`.
5. Nawdd checks the service's health. If it is down:
   `503 Service Unavailable`.
6. Nawdd proxies the request to `127.0.0.1:<port>`.

Two layers decide access: Tailscale decides who reaches Nawdd, and
Nawdd decides who reaches each service.

## Security model

- **Secrets.** The tsnet state directory (the node's keys) and the
  OAuth client secret. Both stay on the server and are never committed.
- **Loopback only.** Services listen on `127.0.0.1`, so the only way in
  is through Nawdd. Third-party apps must be configured that way (for
  Docker: `127.0.0.1:8096:8096`).
- **Least privilege.** Nawdd's OAuth client only has the scopes it
  needs, and its node is identified by its own tag.
- **Allowlists by tag.** Allowlists accept users, devices and tags.
  Tags are recommended, because they survive device changes.
- **Devices that cannot join the tailnet.** A smart TV without
  Tailscale cannot reach services behind Nawdd. It needs a device that
  can join the tailnet connected to it.

## Phases

| Phase | Scope | ADRs |
| --- | --- | --- |
| 0. Foundations | Repository, license, language and network layer. | [1](adr/0001-record-architecture-decisions.md), [2](adr/0002-tailscale-as-the-network-layer.md), [3](adr/0003-embed-tailscale-with-tsnet.md), [4](adr/0004-go-as-the-implementation-language.md), [5](adr/0005-license-agpl-3.0.md) |
| 1. Read-only | List devices, report service status and unknown ports. | [6](adr/0006-json-for-service-manifests.md). Expected: adapters, unknown ports, OAuth client and tag, firewall as a check only. |
| 2. Service and supervisor | Nawdd as a system service; stop, enable, disable and remove services. | Expected: supervisor with child processes, only the agent as an OS service, cross-platform support. |
| 3. Gateway | One name per service; apps moved to `127.0.0.1`. | Expected: loopback-only single entry point, one name per service, two-layer authorization. |
| 4. External access | Access from outside the tailnet. | Pending: see [Open questions](#open-questions). |

The core of the gateway (phase 3) is being built before the rest of
phase 1, to check early that identity, policy and destination can be
kept apart. Phase 1 resumes after that.

## Open questions

- **External access.** Either only apps with embedded Tailscale, or
  also a browser through Tailscale Funnel, with a passkey and
  re-authentication for destructive actions.
- **VPN interference.** Whether Nawdd should detect other VPN clients
  on the server that break Tailscale connectivity.
