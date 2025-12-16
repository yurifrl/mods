---
description: "Task list for Chat Persistence & Session Memory"
---

# Tasks: Persist Chat Messages & Session

**Input**: Design documents from `/specs/002-persist-chat-messages/`
**Prerequisites**: plan.md (required), spec.md (required), research.md

**Tests**: Following constitution principle II (Test-First NON-NEGOTIABLE), tests MUST be written BEFORE implementation.

**Organization**: Tasks grouped by user story (US1: display, US2: session saving).

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (US1, US2)
- Include exact file paths in descriptions

## Path Conventions

Single project structure at repository root:
- Source files: `*.go` at root
- Test files: `*_test.go` at root

---

## Phase 1: User Story 1 - Persistent Message Display (Priority: P1) 🎯 MVP

**Goal**: Fix message disappearance - remove alternate screen, ensure stdout persistence

**Independent Test**: Run `mods --chat`, ask 2 questions, verify both Q&A pairs stay visible

### Tests for User Story 1 (MANDATORY per constitution) ⚠️

> **NOTE: Write test FIRST, ensure it FAILS before implementation**

- [X] T001 [US1] Write test for message persistence across exchanges in chat_test.go

**Constitution Gate**: ✅ VERIFIED - Test FAILED then PASSED after implementation

### Implementation for User Story 1

- [X] T002 [US1] Remove TTY conditional (lines 56-60) and use tea.WithoutRenderer() always in chat.go
- [X] T003 [US1] Add mods.Output write to stdout after p.Run() in chat.go
- [X] T004 [US1] Add user input echo to stdout for visibility in chat.go

**Checkpoint**: Messages should now persist on screen

---

## Phase 2: User Story 2 - Save Chat Session (Priority: P2)

**Goal**: Integrate with mods cache system for session persistence and continuation

**Independent Test**: Start chat, ask 2 questions, exit, run `mods --continue-last` to continue

### Tests for User Story 2 (MANDATORY per constitution) ⚠️

- [X] T005 [P] [US2] Write test for session ID generation on chat start in chat_test.go
- [X] T006 [P] [US2] Write test for incremental message saving after each exchange in chat_test.go
- [X] T007 [P] [US2] Write test for --title flag integration with chat in chat_test.go
- [X] T008 [P] [US2] Write test for --continue flag loading previous messages in chat_test.go

**Constitution Gate**: ✅ VERIFIED - Tests FAIL (title and continue not implemented)

### Implementation for User Story 2

- [X] T009 [US2] Call mods.findCacheOpsDetails() at chat start to get session IDs in chat.go
- [X] T010 [US2] Apply WriteID and ReadID to cfg before creating Mods instance in chat.go
- [X] T011 [US2] Load existing messages if cfg.cacheReadFromID is set in chat.go
- [X] T012 [US2] Call saveConversation(mods) after each successful message exchange in chat.go
- [X] T013 [US2] Add final saveConversation(mods) call before exit in chat.go

**Checkpoint**: Chat sessions now save and can be continued

---

## Phase 3: Polish & Cross-Cutting Concerns

**Purpose**: Verification and validation

- [X] T014 Run `go test -run TestChatMessagePersistence` to verify display test passes
- [X] T015 Run `go test -run TestChat.*Session` to verify session tests pass
- [X] T016 Run `go test ./...` to verify all existing tests still pass
- [X] T017 Run `go build` to verify no compiler errors
- [X] T018 Manual test: Run `mods --chat`, verify messages persist and AI remembers context
- [X] T019 Manual test: Run `mods --chat --title "test"`, exit, run `mods --continue-last`

---

## Dependencies & Execution Order

### Phase Dependencies

- **User Story 1 (Phase 1)**: No dependencies - can start immediately (display fix)
- **User Story 2 (Phase 2)**: Depends on US1 completion (needs working chat loop)
- **Polish (Phase 3)**: Depends on both user stories complete

### User Story Dependencies

- **User Story 1 (P1)**: Independent - fixes display only
- **User Story 2 (P2)**: Depends on US1 - needs persistent output before adding session saves

### Within Each User Story

**CRITICAL**: Per constitution principle II, tests MUST be written first:

1. **Tests FIRST** (T001 for US1, T005-T008 for US2)
   - Write all tests for the user story
   - Verify tests FAIL (red phase)
   - Get user approval on test design

2. **Then Implementation** (T002-T004 for US1, T009-T013 for US2)
   - Implement minimal code to make tests pass (green phase)
   - Verify tests pass
   - Refactor if needed

### Parallel Opportunities

- **US2 Tests**: All 4 test tasks (T005-T008) marked [P] can run in parallel
- **US1 vs US2**: After US1 complete, US2 can proceed independently

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Write test for display persistence (T001)
2. Verify test FAILS
3. Implement display fix (T002-T004)
4. Verify test PASSES
5. **MVP COMPLETE**: Chat works with persistent display

### Full Feature (Add User Story 2)

1. Complete US1 (display persistence)
2. Write all session tests (T005-T008)
3. Verify tests FAIL
4. Implement session integration (T009-T013)
5. Verify tests PASS
6. Run polish tasks (T014-T019)
7. **FEATURE COMPLETE**: Chat with memory and session saving

### Incremental Approach

**Day 1**: US1 only (display fix)
- Fast win, immediate value
- Chat usable even without session saving

**Day 2**: Add US2 (session memory)
- Builds on working chat
- Independent feature addition

---

## Notes

- **Constitution Compliance**: Test-first NON-NEGOTIABLE - all tests before implementation
- **US1 Already Implemented**: Display persistence already fixed (see current chat.go)
- **US2 New Work**: Session integration is the remaining work
- **Reuse Existing**: saveConversation(), findCacheOpsDetails(), cache.Write/Read all exist
- **Minimal Changes**: chat.go only, ~20 lines added for session calls
- [P] tasks = independent test cases, can run in parallel
- [Story] label maps task to user story
- Backward compatibility: Existing tests must still pass (T016)
