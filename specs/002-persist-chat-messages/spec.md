# Feature Specification: Persist Chat Messages

**Feature Branch**: `002-persist-chat-messages`
**Created**: 2025-12-07
**Status**: Draft
**Input**: User description: "the output messages should persist, like a chat, they arent at the moment, they apear by a brief amout of time"

## Clarifications

### Session 2025-12-07

- Q: Should chat mode save conversation history for later continuation? → A: Yes, must create session at beginning and save conversation (reuse existing mods --continue feature)

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Persistent Message Display (Priority: P1)

User is in chat mode and types a question. After receiving the AI response, they want to see their previous questions and all AI responses remain visible on screen (scrollable history), not disappear. Currently messages flash briefly and vanish, making it impossible to review the conversation.

**Why this priority**: This is the fundamental issue - without persistent display, chat mode is unusable. Users cannot review what was discussed or maintain context.

**Independent Test**: Start chat, ask 2 questions, verify both questions and responses remain visible on screen after each exchange.

**Acceptance Scenarios**:

1. **Given** user starts `mods --chat`, **When** they type "what is Go?" and press enter, **Then** their question "what is Go?" remains visible on screen above the prompt
2. **Given** AI response is displayed for first question, **When** response completes, **Then** the response text remains visible on screen and doesn't disappear
3. **Given** user asks second question "tell me about goroutines", **When** second response appears, **Then** both previous question, previous response, and new question/response all remain visible
4. **Given** user has 5 exchanges in conversation, **When** they look at terminal, **Then** all 5 question-answer pairs are visible (scrollable if exceeds screen height)

---

### User Story 2 - Save Chat Session (Priority: P2)

User wants their chat session automatically saved so they can continue it later using mods' existing `--continue` feature. When chat mode starts, it should create a new conversation in the cache. When user exits, the conversation is saved with all message history.

**Why this priority**: Enables users to pause and resume conversations, preserving valuable context across terminal sessions.

**Independent Test**: Start chat, ask 2 questions, exit, run `mods --continue-last` to verify session can be continued.

**Acceptance Scenarios**:

1. **Given** user starts `mods --chat`, **When** chat mode initializes, **Then** a new conversation session is created in the cache
2. **Given** user has a chat session with 3 exchanges, **When** they type "exit", **Then** the conversation is saved with all 3 Q&A pairs
3. **Given** user previously exited a chat session, **When** they run `mods --continue-last`, **Then** they can see and continue the previous chat conversation
4. **Given** user wants to name their chat, **When** they run `mods --chat --title "my discussion"`, **Then** the session is saved with that title

---

### Edge Cases

- What happens when conversation history exceeds terminal height? (User can scroll up to see earlier messages)
- What happens with very long AI responses? (Text wraps naturally, user can scroll)
- What happens if terminal is resized during chat? (Messages reflow to new width)
- What happens if user exits chat without explicit "exit" command (Ctrl+C, terminal close)? (Session saved up to last completed exchange)
- What happens if user starts `mods --chat --continue <title>`? (Loads existing session and continues in chat mode)

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST keep all user questions visible on screen after they are entered
- **FR-002**: System MUST keep all AI responses visible on screen after they are generated
- **FR-003**: System MUST display conversation in chronological order (oldest at top, newest at bottom)
- **FR-004**: System MUST allow scrolling to review conversation history when it exceeds terminal height
- **FR-005**: System MUST preserve formatting of AI responses (markdown, code blocks, etc.) in persistent display
- **FR-006**: System MUST show new prompt ("> ") below the most recent response
- **FR-007**: System MUST create a conversation session when chat mode starts (reusing existing mods conversation cache)
- **FR-008**: System MUST save all messages to the session cache after each exchange
- **FR-009**: System MUST persist the conversation when user exits chat mode
- **FR-010**: System MUST support --title flag with --chat to name the saved conversation
- **FR-011**: System MUST allow users to continue chat sessions using existing --continue or --continue-last flags

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Users can review all previous messages in a chat session without any messages disappearing
- **SC-002**: 100% of user questions and AI responses remain visible until user exits chat
- **SC-003**: Users can scroll through conversation history when it exceeds one screen of content
- **SC-004**: Message display matches standard chat application behavior (persistent, scrollable, chronological)
- **SC-005**: Users can exit chat and successfully continue the conversation later using `mods --continue-last`
- **SC-006**: 100% of chat messages are saved to conversation cache for future access

## Assumptions

- Chat mode will reuse existing mods conversation cache infrastructure (no new storage mechanism)
- Conversation sessions follow same format as non-chat mods conversations (compatible with --continue)
- Terminal standard output buffer is used for in-session display persistence
- Long responses may require terminal scrollback buffer (standard terminal behavior)
- The display issue is that current implementation clears or overwrites output instead of appending to it
- Session saving happens automatically on each message (incremental) and on clean exit
- --title flag already exists in mods and works with --chat without modification
