# Quickstart: Chat Persistence & Session Memory

**Feature**: 002-persist-chat-messages
**Last Updated**: 2025-12-07

## What's New?

Chat mode now has full memory and session persistence:
1. **Display persistence**: Messages stay visible on screen
2. **Conversation memory**: AI remembers previous messages
3. **Session saving**: Conversations saved for later continuation

## Quick Start

```bash
# Start new chat (auto-creates session)
mods --chat

> hello
Hello! How can I help you?

> what was my last message?
Your last message was "hello"

> exit
# Session automatically saved

# Continue the conversation later
mods --continue-last
# Loads previous chat, continues where you left off
```

## Session Management

### Save with Title
```bash
mods --chat --title "go learning"
> explain goroutines
[conversation...]
> exit

# Later, continue by title
mods --continue "go learning"
```

### List Chat Sessions
```bash
mods --list
# Shows all saved conversations including chat sessions
```

### Continue Previous Chat
```bash
# Continue last conversation
mods --continue-last

# Continue specific conversation
mods --continue <title or SHA>

# Continue in chat mode
mods --chat --continue <title>
```

## How It Works

### Session Lifecycle

1. **Start**: `mods --chat`
   - Creates new session ID
   - Initializes empty message history

2. **Chat**: Questions and answers
   - Each exchange saved incrementally
   - Full context preserved for AI
   - Messages persist on screen

3. **Exit**: Type "exit", "quit", or Ctrl+C
   - Final save with all messages
   - Session available via --continue

### Session Storage

- **Location**: Same as regular mods conversations
- **Format**: Compatible with non-chat sessions
- **Metadata**: Stored in SQLite DB with title, model, API
- **Messages**: Cached in files, readable by --show, --continue

## Examples

### Example 1: Multi-Day Discussion
```bash
# Monday
mods --chat --title "project planning"
> what are best practices for Go CLI tools?
[discussion...]
> exit

# Tuesday
mods --chat --continue "project planning"
> based on yesterday's discussion, how should I structure my code?
[AI remembers Monday's context]
```

### Example 2: Quick Chat (No Title)
```bash
mods --chat
> quick question about syntax
[answer]
> thanks
> exit

# Later
mods --continue-last
# Continues the quick chat
```

### Example 3: Review Chat History
```bash
# Show saved chat
mods --show <title or SHA>

# List all chats
mods --list
```

## Flags Compatibility

All session flags work with --chat:

```bash
# Named session
mods --chat --title "my session"

# Continue existing
mods --chat --continue "my session"
mods --chat --continue-last

# Don't save (ephemeral)
mods --chat --no-cache

# Show session
mods --show "my session"
```

## Before vs After

### Before
```
> hello
[Response]
> what was my last message?
I don't have access to previous messages
# No memory ❌
# Messages disappear ❌
```

### After
```
> hello
Hello! How can I help you?
> what was my last message?
Your last message was "hello"
# Has memory ✅
# Messages persist ✅
# Can continue later ✅
```

## Technical Details

### Display Persistence
- Removed alternate screen mode
- Direct stdout output
- Terminal scrollback preserves history

### Session Memory
- Calls existing findCacheOpsDetails()
- Saves after each exchange via saveConversation()
- Loads previous messages if --continue used
- Full integration with mods cache system

## Verification

- [ ] Messages stay visible during chat
- [ ] AI remembers previous messages
- [ ] Exit and --continue-last works
- [ ] --title saves with name
- [ ] --list shows chat sessions
- [ ] --show displays chat history
