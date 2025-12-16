---
description: "Task list for Interactive Chat Mode implementation"
---

# Tasks: Interactive Chat Mode

**Input**: Design documents from `/specs/001-chat-mode/`
**Prerequisites**: plan.md (required), spec.md (required), research.md

**Tests**: Following constitution principle II (Test-First NON-NEGOTIABLE), all tests MUST be written BEFORE implementation.

**Organization**: Tasks grouped by user story for independent implementation and testing.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (US1, US2)
- Include exact file paths in descriptions

## Path Conventions

Single project structure at repository root:
- Source files: `*.go` at root
- Test files: `*_test.go` at root

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Basic configuration structure for chat mode

- [X] T001 Add Chat bool field to Config struct in config.go after line 197
- [X] T002 Add help text entry for --chat flag in help map in config.go around line 31

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [X] T003 Add --chat flag registration in initFlags() function in main.go around line 289

**Checkpoint**: Foundation ready - user story implementation can now begin

---

## Phase 3: User Story 1 - Simple Interactive Q&A (Priority: P1) 🎯 MVP

**Goal**: Enable basic interactive Q&A loop with cursor prompt, input reading, AI response, and loop continuation

**Independent Test**: Run `mods --chat`, verify cursor appears, type "hello", press enter, verify AI responds, verify cursor reappears

### Tests for User Story 1 (MANDATORY per constitution) ⚠️

> **NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [X] T004 [P] [US1] Write test for --chat flag parsing in main_test.go
- [X] T005 [P] [US1] Write test for chat mode entry condition in main_test.go
- [X] T006 [P] [US1] Write test for prompt display in chat_test.go (new file)
- [X] T007 [P] [US1] Write test for input reading from scanner in chat_test.go
- [X] T008 [P] [US1] Write test for message appending to conversation history in chat_test.go
- [X] T009 [P] [US1] Write test for response display via Mods model in chat_test.go
- [X] T010 [P] [US1] Write test for multi-turn conversation (5+ exchanges) in chat_test.go

**Constitution Gate**: Verify all tests FAIL before proceeding to implementation

### Implementation for User Story 1

- [X] T011 [US1] Implement runChatMode() function in chat.go (new file) with scanner loop and prompt display
- [X] T012 [US1] Add chat mode condition check in rootCmd.RunE in main.go to call runChatMode when config.Chat is true
- [X] T013 [US1] Implement input trimming and empty input handling in runChatMode() in chat.go
- [X] T014 [US1] Implement message construction from user input in runChatMode() in chat.go
- [X] T015 [US1] Implement Mods model execution for each message in runChatMode() in chat.go
- [X] T016 [US1] Implement conversation context preservation between messages in runChatMode() in chat.go

**Checkpoint**: At this point, User Story 1 should be fully functional - basic Q&A loop works end-to-end

---

## Phase 4: User Story 2 - Exit Chat Gracefully (Priority: P2)

**Goal**: Provide clean exit mechanisms via "exit"/"quit" commands and signal handling

**Independent Test**: Enter chat mode, type "exit", verify clean termination without errors

### Tests for User Story 2 (MANDATORY per constitution) ⚠️

- [X] T017 [P] [US2] Write test for "exit" command termination in chat_test.go
- [X] T018 [P] [US2] Write test for "quit" command termination in chat_test.go
- [X] T019 [P] [US2] Write test for EOF (Ctrl+D) handling via scanner.Err() in chat_test.go

**Constitution Gate**: Verify all tests FAIL before proceeding to implementation

### Implementation for User Story 2

- [X] T020 [US2] Add exit command check ("exit"/"quit") in runChatMode() loop in chat.go
- [X] T021 [US2] Add EOF error handling after scanner loop in runChatMode() in chat.go

**Checkpoint**: At this point, User Stories 1 AND 2 both work independently - full chat mode with graceful exit

---

## Phase 5: Polish & Cross-Cutting Concerns

**Purpose**: Verification, documentation, integration testing

- [X] T022 Run `go test ./...` to verify all new tests pass
- [X] T023 Run `go test ./...` to verify all existing tests still pass (backward compatibility check)
- [X] T024 Run `go build` to verify no compiler errors
- [ ] T025 Manual test: Run `mods --chat` and verify quickstart.md scenarios work
- [ ] T026 Manual test: Verify existing mods commands unaffected (e.g., `mods "hello"` still works)

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion - BLOCKS all user stories
- **User Stories (Phase 3+)**: All depend on Foundational phase completion
  - User Story 1 (P1): Can start after Foundational - No dependencies on other stories
  - User Story 2 (P2): Can start after Foundational - No dependencies on User Story 1 (independent)
- **Polish (Phase 5)**: Depends on all user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Foundational (Phase 2) - Completely independent
- **User Story 2 (P2)**: Can start after Foundational (Phase 2) - Completely independent (just adds exit handling)

### Within Each User Story

**CRITICAL**: Per constitution principle II, tests MUST be written first:

1. **Tests FIRST** (T004-T010 for US1, T017-T019 for US2)
   - Write all tests for the user story
   - Verify tests FAIL (red phase)
   - Get user approval on test design

2. **Then Implementation** (T011-T016 for US1, T020-T021 for US2)
   - Implement minimal code to make tests pass (green phase)
   - Verify tests pass
   - Refactor if needed (refactor phase)

### Parallel Opportunities

- **Phase 1 (Setup)**: Both tasks can run in parallel (different sections of same file)
- **Tests for US1**: All test tasks (T004-T010) marked [P] can run in parallel (independent test cases)
- **Tests for US2**: All test tasks (T017-T019) marked [P] can run in parallel (independent test cases)
- **User Stories**: US1 and US2 can be implemented in parallel by different developers after Foundational phase

---

## Parallel Example: User Story 1 Tests

```bash
# Launch all tests for User Story 1 together:
# Note: These must ALL be written BEFORE any implementation starts
Task: "Write test for --chat flag parsing in main_test.go"
Task: "Write test for chat mode entry condition in main_test.go"
Task: "Write test for prompt display in chat_test.go"
Task: "Write test for input reading from scanner in chat_test.go"
Task: "Write test for message appending to conversation history in chat_test.go"
Task: "Write test for response display via Mods model in chat_test.go"
Task: "Write test for multi-turn conversation in chat_test.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup (config field, help text)
2. Complete Phase 2: Foundational (flag registration)
3. **Write ALL tests for User Story 1** (T004-T010)
4. **Verify tests FAIL** (constitution gate)
5. **Get user approval** on test design
6. Complete Phase 3: User Story 1 implementation (T011-T016)
7. **Verify tests PASS**
8. **STOP and VALIDATE**: Test User Story 1 independently with quickstart scenarios
9. Ready for user acceptance

### Incremental Delivery

1. Complete Setup + Foundational → Foundation ready
2. **Tests for US1** → Verify fail → **Implement US1** → Verify pass → Test independently → Deploy/Demo (MVP!)
3. **Tests for US2** → Verify fail → **Implement US2** → Verify pass → Test independently → Deploy/Demo
4. Run Phase 5 polish tasks → Complete feature

### Parallel Team Strategy

With multiple developers:

1. Team completes Setup + Foundational together
2. Once Foundational is done:
   - Developer A: **Write tests** for User Story 1 → Get approval → **Implement** User Story 1
   - Developer B: **Write tests** for User Story 2 → Get approval → **Implement** User Story 2
3. Both stories complete and integrate independently

---

## Notes

- **Constitution Compliance**: Test-first is NON-NEGOTIABLE - all tests before any implementation
- **Test Approval Gate**: User must approve test design before implementation begins
- **Red-Green-Refactor**: Tests must fail first (red), then pass after implementation (green)
- [P] tasks = different files or independent test cases, no dependencies
- [Story] label maps task to specific user story for traceability
- Each user story independently completable and testable
- Commit after each task or logical group
- Stop at any checkpoint to validate story independently
- Backward compatibility: Existing tests must still pass (T023)
