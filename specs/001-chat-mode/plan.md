# Implementation Plan: Interactive Chat Mode

**Branch**: `001-chat-mode` | **Date**: 2025-12-07 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/001-chat-mode/spec.md`

## Summary

Add `--chat` flag to enable interactive terminal Q&A loop. User types question, presses enter, sees response, repeats. Reuses existing mods LLM integration, message handling, and streaming. Minimal changes to codebase - single new flag, simple input loop, standard exit handling.

## Technical Context

**Language/Version**: Go 1.21+
**Primary Dependencies**: github.com/charmbracelet/bubbletea (existing), github.com/spf13/cobra (existing)
**Storage**: In-memory conversation history (no persistence)
**Testing**: Go standard testing package (`*_test.go` files)
**Target Platform**: macOS/Linux/Windows CLI
**Project Type**: Single CLI project
**Performance Goals**: Sub-second response to start chat mode
**Constraints**: Must not break existing mods functionality, backward compatible
**Scale/Scope**: Single new flag + loop function

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

### ✅ I. Respect the Original
- **Status**: PASS
- Reuses existing patterns: Cobra flag registration (main.go:246-289), Config struct field (config.go:140-197), bubbletea model (mods.go)
- No reinvention: Uses existing message handling, LLM integration, streaming
- Minimal scope: Single optional flag, simple loop

### ✅ II. Test-First (NON-NEGOTIABLE)
- **Status**: PENDING - Tests must be written FIRST
- Test plan: Write tests for flag parsing, loop behavior, exit conditions
- Pattern: Follow existing *_test.go structure (main_test.go, flag_test.go, mods_test.go)
- Gate: Tests must FAIL before implementation begins

### ✅ III. Minimal, Focused Changes
- **Status**: PASS
- Scope: Only --chat flag + input loop function
- No refactoring: Uses existing command execution path
- No abstractions: Direct stdio read/write for simplicity

### ✅ IV. Preserve CLI Compatibility
- **Status**: PASS
- New flag only: `--chat` is optional, defaults to false
- No behavior changes: Existing commands unaffected
- Flag compatibility: All flags work with --chat (per FR-010)

### ✅ V. Follow Go Patterns
- **Status**: PASS
- Cobra flag: Use flags.BoolVar pattern (main.go:248)
- Go idioms: Standard bufio.Scanner for input, fmt for output
- Testing: Use testing.T, table-driven tests per existing patterns

## Project Structure

### Documentation (this feature)

```text
specs/001-chat-mode/
├── plan.md              # This file
├── research.md          # Phase 0 output (next)
├── data-model.md        # N/A - no data entities
├── quickstart.md        # Phase 1 output
├── contracts/           # N/A - no API contracts
├── checklists/          # Existing quality checks
│   └── requirements.md
└── spec.md              # Feature specification
```

### Source Code (repository root)

```text
# Existing single-project structure - minimal changes only
.
├── main.go              # Add --chat flag, initFlags() line ~286
├── config.go            # Add Chat bool field to Config struct
├── mods.go              # Potentially reuse existing model or add simple loop
├── chat.go              # NEW: Chat mode implementation (if needed)
├── main_test.go         # Add tests for chat flag
├── chat_test.go         # NEW: Tests for chat mode behavior
└── go.mod               # No new dependencies needed
```

**Structure Decision**: Single-project structure with minimal new files. Following constitution principle of reusing existing patterns (main.go flag registration, config.go struct fields). Chat implementation may fit in main.go or separate chat.go file depending on code size during implementation.

## Complexity Tracking

> No constitution violations - this section left empty as required.

---

## Phase 0: Research - COMPLETE ✅

**Status**: All technical unknowns resolved
**Output**: research.md created

**Key Findings**:
- Input: bufio.Scanner (standard Go, no dependencies)
- Context: Reuse existing []proto.Message in Mods struct
- Exit: String comparison + context cancellation (already handled)
- Display: Reuse existing bubbletea Mods model execution
- Prompt: Simple fmt.Print("> ")
- Testing: Table-driven tests with mocked I/O

---

## Phase 1: Design - COMPLETE ✅

**Status**: Design complete, no data entities or API contracts needed
**Output**: quickstart.md created

**Design Summary**:
- Single new flag: `--chat` (bool)
- Single new function: Chat loop with scanner + Mods model calls
- No new data structures (reuse existing)
- No new dependencies
- Testing follows existing *_test.go patterns

**Constitution Re-Check (Post-Design)**:
- ✅ **Respect Original**: 100% reuse of existing patterns, zero reinvention
- ✅ **Test-First**: Test structure defined in research.md, ready for implementation
- ✅ **Minimal Changes**: ~5 file changes total (config field, flag, loop, tests)
- ✅ **CLI Compatibility**: Optional flag only, no breaking changes
- ✅ **Go Patterns**: Standard library only, idiomatic Go, Cobra conventions

---

## Next Steps

Run `/speckit.tasks` to generate implementation task list.
