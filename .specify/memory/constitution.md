<!--
Sync Impact Report
==================
Version change: NONE → 1.0.0
Modified principles: N/A (Initial constitution)
Added sections: All core principles, Development Workflow, Governance
Removed sections: N/A
Templates requiring updates:
  ✅ plan-template.md - Constitution Check section already references this file
  ✅ spec-template.md - User scenarios align with test-first principle
  ✅ tasks-template.md - Test-first workflow embedded in task structure
Follow-up TODOs: None
-->

# Mods Fork Constitution

## Core Principles

### I. Respect the Original

This is a fork of charmbracelet/mods. The upstream codebase is sacred. We build on their foundation with respect and restraint.

**Rules**:
- MUST preserve backward compatibility unless explicitly justified
- MUST reuse existing patterns, abstractions, and architecture before creating new ones
- MUST NOT reinvent what already works in the upstream codebase
- MUST reference upstream code patterns when implementing new features
- MUST keep changes minimal and focused

**Rationale**: Forked codebases diverge catastrophically when contributors ignore the original design. Respecting the upstream patterns ensures easier merging, reduces technical debt, and honors the work of the original maintainers.

### II. Test-First (NON-NEGOTIABLE)

No code is written without a test. Period.

**Rules**:
- MUST write tests BEFORE implementation
- MUST get user approval on test design before writing production code
- MUST verify tests FAIL before implementing the feature
- MUST follow Red-Green-Refactor cycle strictly
- Tests MUST use existing test patterns found in `*_test.go` files

**Rationale**: Test-first development catches bugs early, clarifies requirements, and serves as living documentation. In a fork, it also prevents breaking existing functionality.

### III. Minimal, Focused Changes

Add only what is requested. No feature creep, no "improvements", no refactoring unless explicitly requested.

**Rules**:
- MUST implement only the requested parameter or feature
- MUST NOT refactor surrounding code unless it blocks the implementation
- MUST NOT add error handling for scenarios that cannot happen
- MUST NOT add abstractions, helpers, or utilities for one-time operations
- MUST NOT add documentation, comments, or type annotations to unchanged code

**Rationale**: Complexity is the enemy of maintainability. Every added line is a maintenance burden. Keep it simple.

### IV. Preserve CLI Compatibility

Command-line parameters are a contract with users. Breaking them is unacceptable.

**Rules**:
- MUST maintain backward compatibility for all existing flags and parameters
- MUST NOT change default behavior of existing commands
- New parameters MUST be optional with sensible defaults
- MUST use existing parameter patterns from flag.go

**Rationale**: Users build scripts and workflows around CLI tools. Breaking changes destroy trust and cause production failures.

### V. Follow Go Patterns

This is a Go project using standard Go idioms and the Cobra CLI framework.

**Rules**:
- MUST follow existing Go conventions in the codebase
- MUST use Cobra patterns for new CLI flags (see flag.go)
- MUST write Go tests using the standard testing package
- MUST run `go test ./...` before considering work complete

**Rationale**: Consistency with Go idioms and the existing codebase reduces cognitive load and makes the code easier to understand and maintain.

## Development Workflow

### Test-Driven Implementation

1. **Understand**: Read existing code to understand patterns
2. **Test Design**: Write failing tests that define the new behavior
3. **User Approval**: Get sign-off on test design
4. **Verify Failure**: Confirm tests fail as expected
5. **Implement**: Write minimal code to make tests pass
6. **Verify Success**: Confirm tests pass
7. **Integration**: Verify existing tests still pass (`go test ./...`)

### Quality Gates

Before marking work complete:
- All new tests MUST pass
- All existing tests MUST still pass
- No compiler warnings or errors
- Code follows existing patterns in the codebase

## Governance

**Authority**: This constitution supersedes all other development practices for this fork.

**Amendments**: Constitution changes require:
1. Documentation of rationale
2. User approval
3. Version bump according to semantic versioning
4. Update to dependent templates

**Compliance**: All contributions MUST adhere to these principles. Violations require explicit justification and user approval.

**Complexity Justification**: Any violation of "Minimal, Focused Changes" or "Respect the Original" principles MUST be documented in implementation plans with specific reasoning why simpler alternatives are insufficient.

**Version**: 1.0.0 | **Ratified**: 2025-12-07 | **Last Amended**: 2025-12-07
