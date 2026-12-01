# Contributors and AI-assisted development

## Project maintainer

- **[Proginji2000](https://github.com/Proginji2000)** — project ownership, requirements, physical AYN Thor and Windows testing, execution of device-side procedures, field feedback, acceptance of the reference configuration, release decisions and publication.

## AI-assisted engineering

This project was developed with AI assistance. Credit is given here by role rather than by inventing Git authorship.

- **ChatGPT (OpenAI)** — assisted technical investigation, firmware and diagnostic-log analysis, patch development and qualification planning, Windows Go installer and graphical interface implementation, compatibility checks, portable logging, stabilization handling, automated test development, documentation, localization and release preparation.
- **Claude (Anthropic)** — assisted the early diagnostic and recovery investigation, including the experimental PCI runtime-power-management/framework-restart approach, and planning for a maintainable, reproducible correction, testing and rollback. The initial PCI workaround was superseded by the permanent correction. A precise file-by-file attribution to Claude is not established.
- **Claude Code and Codex** — referenced as development tools in the repository's agent instructions. Separate implementation contributions to this particular release have not been established; no specific commits are attributed to them without evidence.

AI assistance does not replace execution evidence. The maintainer performed the physical tests on the reference device; automated tests and their limitations are documented in [the release status](docs/V1_RELEASE.md). Independent device qualification remains outstanding.

GitHub's automatically generated Contributors panel is based on commit history, not a complete record of tools or assistance. These credits do not alter existing commit authorship or imply endorsement by OpenAI or Anthropic.

## macOS port

- **[izdat-sl4w](https://github.com/izdat-sl4w)** — native macOS host (AppKit/WKWebView), universal packaging, dependency panel, macOS CI and build documentation, local build and physical-device testing on the maintainer's unit. The macOS-port contributions in [pull request #5](https://github.com/Proginji2000/ayn-thor-wifi-fix/pull/5) are provided under the project's MIT license.

### AI assistance for the macOS port

- **DeepSeek V4.1 Flash via OpenCode** — assisted implementation, tests, documentation and review follow-up for the macOS port. As with the other AI credits, this is a role credit, not an independent qualification.

## Upstream and third-party acknowledgments

See [third-party notices](docs/THOR_V43_THIRD_PARTY_NOTICES.md) and [license scope](docs/LICENSE_SCOPE.md) for AOSP, firmware suppliers, Qualcomm and Magisk. The historical recovery project [JoelMomo/AYN-Thor-WiFi-Recovery](https://github.com/JoelMomo/AYN-Thor-WiFi-Recovery) is acknowledged as a reference, not as a contributor to this repository. AI-development credits are separate from third-party licenses and permissions.
