# 5. License: AGPL-3.0

Date: 2026-12-03
Status: Accepted

## Context

Nawdd is public and open source. It is network software: someone
could modify it and offer it to others as a hosted service. The goal
is that improvements made that way come back to the project.

The repository was created with GPL-3.0. GPL-3.0 only requires sharing
changes when the software is distributed, not when it is offered over
a network, so it does not cover that case.

## Decision

We will license Nawdd under the GNU Affero General Public License
v3.0 (AGPL-3.0), as stated in the [LICENSE](../../LICENSE) file. The license was switched from GPL-3.0 before any
external contribution, so no other copyright holder had to agree.

## Alternatives considered

- **MIT or Apache-2.0.** Permissive licenses that maximize adoption.
  Rejected: anyone could build a closed product or service on top of
  Nawdd without sharing their changes.
- **GPL-3.0.** The original license. Rejected: it does not require
  sharing changes when the software is offered over a network.

## Consequences

- Anyone who modifies Nawdd and lets others use it over a network
  must offer them the source code of that modified version.
- Some companies do not allow AGPL software, which may reduce
  corporate adoption and contributions.
- Dependencies must have licenses compatible with AGPL-3.0. Tailscale
  (BSD-3-Clause) is compatible.
- Contributions are licensed under AGPL-3.0. Changing the license
  later would require the agreement of every contributor.
