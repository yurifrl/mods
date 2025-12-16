# Research: Persist Chat Messages & Session

**Feature**: 002-persist-chat-messages
**Date**: 2025-12-07
**Purpose**: Root cause analysis and session integration research

## Problem Analysis

### Issue 1: Display Persistence (FIXED)

**Problem**: Messages flash briefly then disappear
**Root Cause**: Alternate screen mode (line 58: `tea.WithOutput(os.Stderr)`)
**Solution**: Use `tea.WithoutRenderer()` always, output to stdout
**Status**: ✅ IMPLEMENTED

### Issue 2: Conversation Memory (NEW REQUIREMENT)

**Problem**: AI doesn't remember previous messages in chat session
**User Requirement**: "it should have memory... create a session at the beginning and use that session"
**Solution**: Integrate with existing mods conversation cache system

## Session Management Research

### Existing Mods Session Flow

**Location**: main.go, mods.go, db.go, internal/cache

**How Sessions Work**:
1. `findCacheOpsDetails()` (mods.go:534) - Determines session IDs
   - Generates new ID via `newConversationID()` if fresh session
   - Returns `cacheDetailsMsg{WriteID, Title, ReadID, API, Model}`
   - Handles --continue, --continue-last, --title logic

2. Mods receives `cacheDetailsMsg` in Update() (mods.go:128-131)
   - Sets `cacheWriteToID`, `cacheWriteToTitle`, `cacheReadFromID`

3. If continuing, reads messages (stream.go:51-52)
   - `cache.Read(cacheReadFromID, &messages)`

4. After completion, saves conversation (main.go:723)
   - `cache.Write(id, &messages)` - Writes messages to file
   - `db.Save(id, title, api, model)` - Saves metadata to SQLite

### Decision 1: Session Initialization

**Decision**: Call mods.findCacheOpsDetails() equivalent in chat mode

**Rationale**:
- Reuses existing session ID generation
- Handles --title, --continue flags automatically
- Returns proper WriteID and ReadID

**Implementation**:
- Extract logic from findCacheOpsDetails() or call directly via Mods instance
- Apply WriteID/ReadID to cfg before chat loop
- Load existing messages if ReadID is set (--continue mode)

**Alternatives considered**:
- Manual SHA1 generation: Duplicates newConversationID() logic
- Ignore existing cache system: Violates "Respect Original" principle

### Decision 2: Message Saving Strategy

**Decision**: Call saveConversation(mods) after each message exchange

**Rationale**:
- Incremental saves prevent loss on crash/Ctrl+C
- Reuses existing function (main.go:723)
- Handles NoCache flag, error reporting, db.Save() automatically

**Implementation**:
```go
// After each successful response
if err := saveConversation(mods); err != nil {
    // Log error but continue chat
}
```

**Alternatives considered**:
- Save only on exit: Loses conversation if crash/kill
- Direct cache.Write() calls: Bypasses NoCache check, error handling
- Batch saves every N messages: Complex, violates minimalism

### Decision 3: Continue Mode Integration

**Decision**: Check cfg.Continue/ContinueLast at chat start, load existing messages

**Rationale**:
- --continue already works with Mods
- Just need to set cacheReadFromID before creating Mods instance
- Messages auto-load in Mods.Init() via existing code (stream.go:51)

**Implementation**:
```go
// In runChatMode(), before creating Mods:
// Call findCacheOpsDetails equivalent to get ReadID/WriteID
// If ReadID set, messages will auto-load
mods := newMods(...)  // Messages already loaded via cfg.cacheReadFromID
```

**Alternatives considered**:
- Manual message loading: Duplicates existing stream.go:51 logic
- Disable continue in chat: Doesn't meet user requirement

### Decision 4: Title Handling

**Decision**: Use cfg.Title directly (already set from --title flag)

**Rationale**:
- --title flag already exists and populated
- saveConversation() already reads cfg.cacheWriteToTitle
- No changes needed

**Alternatives considered**:
- Generate auto-title: Contradicts user --title choice
- Prompt for title in chat: Interrupts UX flow

## Technical Integration Points

### Required Changes

**chat.go modifications**:
1. Remove alternate screen conditional (display fix)
2. Call findCacheOpsDetails() equivalent on startup
3. Set cfg.cacheWriteToID, cfg.cacheReadFromID
4. Call saveConversation(mods) after each message
5. Write mods.Output to stdout for persistence

**No changes needed**:
- main.go::saveConversation() - works as-is
- main.go::findCacheOpsDetails() - may need to extract or make accessible
- cache.Write/Read - already compatible
- db.Save() - already handles chat sessions

### Session Flow

```
Start chat →
  findCacheOpsDetails() →
    Generate/Load session ID →
      Create Mods with session ID →
        Load existing messages if --continue →
          Loop:
            User input →
            Process message →
            Save conversation →
            Display output →
          End loop →
        Final save on exit
```

## Open Questions

None - existing cache system fully supports chat mode requirements.
