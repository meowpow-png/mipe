# Changelog

All notable changes to Mipe will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/2.0.0/),
and Mipe adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [runtime-0.2.0] - 2026-08-07

### Added

- Skill package declaration via `mipe.yml`, referencing OCI artifacts
- Ability to pull, verify, and cache skill packages by tag or immutable digest
- Registry authentication with Docker-format credential file at `/mipe/config.json`
- Support for local authored skill loading from `<workspace>/.mipe/skills`

### Changed

- Changed runtime examples to demonstrate variants and skill package wiring
- Bumped Chromium version to `151.0.7922.71-1~deb12u1`
- Bumped Codex version to `0.147.0`
- Bumped Claude Code version to `2.1.224`
- Bumped Playwright MCP version to `0.0.79`

## [runtime-0.1.0] - 2026-07-21

### Added

- A bootstrap CLI that validates configuration and starts agents in a ready-to-use workspace
- Shared agent configuration installed safely before switching to local developer user
- Optional project setup via `<workspace>/.mipe/init/setup.sh`
- Mipe runtime images for dedicated agent environments:
  - Codex — Codex 0.144.6
  - Claude — Claude Code 2.1.216
  - Codex Java — Codex 0.144.6 and Temurin 21
  - Claude Java — Claude Code 2.1.216 and Temurin 21
  - Codex Web — Codex 0.144.6, Chromium, and Playwright MCP
  - Claude Web — Claude Code 2.1.216, Chromium, and Playwright MCP

[Unreleased]: https://github.com/meowpow-png/mipe/compare/runtime/v0.2.0...HEAD
[runtime-0.2.0]: https://github.com/meowpow-png/mipe/releases/tag/runtime/v0.2.0
[runtime-0.1.0]: https://github.com/meowpow-png/mipe/releases/tag/runtime/v0.1.0
