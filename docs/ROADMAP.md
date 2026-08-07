# Roadmap

This roadmap outlines the planned evolution of Mipe toward its first stable release.

## M1 — Foundation

**Goal**

Establish Mipe as a reusable runtime for AI-assisted development.

**Focus**

- Ready-to-use development runtime
- Project customization
- Official toolchains
- Documentation

**Success Criteria**

- Developers can start AI-assisted development with minimal setup
- The same runtime can be reused across multiple projects
- Projects can extend the runtime without modifying it
- Official Java and Node.js toolchains are available

---

## M2 — Skills

**Goal**

Enable projects to declare and consume reusable skill packages.

**Focus**

- OCI artifact distribution
- Skill package declaration
- Artifact caching and extraction

**Success Criteria**

- Projects can declare skill packages in Mipe configuration
- Mipe pulls and caches declared OCI skill artifacts
- Declared skills are exposed to supported agents
- Both tags and immutable digests are supported

---

## M3 — Discovery

**Goal**

Enable Mipe to discover development sessions.

**Focus**

- Backend API
- Session lifecycle
- Session API

**Success Criteria**

- Mipe identifies the active development session
- Mipe detects completed sessions
- Current session information is available through the backend API

---

## M4 — Observation

**Goal**

Enable developers to observe the current development session in real time.

**Focus**

- Current session view
- Backend integration
- Live session data

**Success Criteria**

- The current session is displayed in the web application
- Session status and usage metrics are updated while the session is running
- The transcript is updated in real time

## M5 — Persistence

**Goal**

Enable developers to revisit completed development sessions.

**Focus**

- Session persistence
- Session history
- Session browsing

**Success Criteria**

- Completed sessions are persisted
- Previous sessions are listed in the web application
- Session details, including transcript and usage metrics, are available

## M6 — Automation

**Goal**

Enable automated post-session processing through built-in skills.

**Focus**

- Skill execution
- Artifact generation
- Built-in summary

**Success Criteria**

- Skills are executed after a session completes
- Generated artifacts are persisted with the session
- Session summaries are available in the web application

## M7 — Release

**Goal**

Deliver the first stable release of Mipe.

**Focus**

- Stability
- Documentation
- User experience
- Release readiness

**Success Criteria**

- All previous milestones are complete
- The platform is stable for everyday use
- Documentation is complete
- Mipe v1.0.0 is released
