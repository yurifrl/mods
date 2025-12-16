# Implementation Plan: Persist Chat Messages & Session

**Branch**: `002-persist-chat-messages` | **Date**: 2025-12-07 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/002-persist-chat-messages/spec.md`

## Summary

Fix two issues: (1) Message display persistence - remove alternate screen mode, output directly to stdout; (2) Conversation memory - integrate with existing mods cache system to save/load sessions. Chat mode must call findCacheOpsDetails() on start to establish session ID, then saveConversation() after each exchange to persist messages incrementally.

## Technical Context

**Language/Version**: Go 1.21+
**Primary Dependencies**: github.com/charmbracelet/bubbletea (existing), internal/cache (existing)
**Storage**: Existing mods conversation cache (SQLite DB + cache files)
**Testing**: Go standard testing package (`*_test.go` files)
**Target Platform**: macOS/Linux/Windows CLI
**Project Type**: Single CLI project
**Performance Goals**: No added latency (session ops <10ms)
**Constraints**: Must not break existing non-chat mods functionality
**Scale/Scope**: Single file changes (chat.go, main.go)

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

### ✅ I. Respect the Original
- **Status**: PASS
- Reuses existing session management: findCacheOpsDetails(), saveConversation(), cache.Write()
- No reinvention: Leverages all existing conversation cache infrastructure
- Minimal scope: Integrate chat with existing patterns

### ✅ II. Test-First (NON-NEGOTIABLE)
- **Status**: PENDING - Tests must be written FIRST
- Test plan: (1) Display persistence test, (2) Session save/load tests
- Pattern: Follow existing chat_test.go and main_test.go structures
- Gate: Tests must FAIL before implementation begins

### ✅ III. Minimal, Focused Changes
- **Status**: PASS
- Scope: Fix display + add session calls (2 distinct fixes)
- No refactoring: Use existing saveConversation() as-is
- No abstractions: Direct integration with existing cache APIs

### ✅ IV. Preserve CLI Compatibility
- **Status**: PASS
- No new flags: --title, --continue already exist and work
- Behavior change: Chat sessions now save (improvement, not breaking)
- Backward compatible: Non-chat mode unchanged

### ✅ V. Follow Go Patterns
- **Status**: PASS
- Go idioms: Reuse existing functions, standard error handling
- Testing: Use testing.T, table-driven tests
- Mods patterns: Follow findCacheOpsDetails() → process → saveConversation() flow

## Project Structure

### Documentation (this feature)

```text
specs/002-persist-chat-messages/
├── plan.md              # This file
├── research.md          # Phase 0 output (next)
├── quickstart.md        # Phase 1 output
├── checklists/
│   └── requirements.md
└── spec.md              # Feature specification (updated with clarifications)
```

### Source Code (repository root)

```text
.
├── chat.go              # MODIFY: Fix display + add session management
├── chat_test.go         # MODIFY: Add session persistence tests
└── main.go              # Reference: Existing saveConversation() function
```

**Structure Decision**: Minimal modifications to chat.go. Reuse existing main.go::saveConversation() without changes.

## Complexity Tracking

> No constitution violations - this section left empty as required.

---

## Phase 0: Research - COMPLETE ✅

**Status**: Both issues analyzed, integration approach defined
**Output**: research.md created

**Key Findings**:
1. **Display Issue**: Alternate screen mode (stderr) causes message disappearance
   - Solution: Use tea.WithoutRenderer(), output to stdout
2. **Memory Issue**: Need session integration with existing cache system
   - Solution: Call findCacheOpsDetails() → saveConversation() using existing functions
3. **Integration Points**: mods.go:534 (session setup), main.go:723 (save), stream.go:51 (load)

---

## Phase 1: Design - COMPLETE ✅

**Status**: Design complete, session integration mapped
**Output**: quickstart.md created

**Design Summary**:
1. **Display Fix**: Remove conditional, always use WithoutRenderer(), write Output to stdout
2. **Session Setup**: Call existing session initialization logic at chat start
3. **Message Loading**: Leverage existing --continue flag support (cfg.cacheReadFromID)
4. **Incremental Saves**: Call saveConversation() after each message
5. **Exit Handling**: Final save on clean exit

**Constitution Re-Check (Post-Design)**:
- ✅ **Respect Original**: 100% reuse of existing session/cache functions
- ✅ **Test-First**: Test structure defined for both display and session
- ✅ **Minimal Changes**: chat.go only, call existing functions
- ✅ **CLI Compatibility**: --title, --continue flags already work
- ✅ **Go Patterns**: Standard function calls, existing error handling

---

## Next Steps

Run `/speckit.tasks` to generate implementation task list with session integration tasks.
