# Research: Interactive Chat Mode

**Feature**: 001-chat-mode
**Date**: 2025-12-07
**Purpose**: Resolve technical unknowns and establish implementation approach

## Decisions

### 1. Input Reading Approach

**Decision**: Use `bufio.Scanner` with stdin

**Rationale**:
- Standard Go idiom for line-by-line reading
- Handles newlines automatically
- No external dependencies needed
- Simple, predictable behavior

**Alternatives considered**:
- `bufio.Reader.ReadString('\n')`: More verbose, manual newline trimming
- Third-party input library: Violates "Respect the Original" principle
- Bubbletea text input: Over-engineered for simple line reading

**Code pattern**:
```go
scanner := bufio.NewScanner(os.Stdin)
for scanner.Scan() {
    input := scanner.Text()
    // process input
}
```

### 2. Conversation Context Management

**Decision**: Append messages to existing `[]proto.Message` slice in Mods struct

**Rationale**:
- Mods struct already has `messages []proto.Message` field (mods.go:64)
- Existing LLM providers already consume this format
- No new data structures needed
- Follows existing message handling patterns

**Alternatives considered**:
- New conversation struct: Unnecessary duplication
- Separate history tracking: Would need to convert to messages anyway
- In-memory database: Over-engineered for ephemeral sessions

**Reference**: See mods.go:64 and existing message construction in loadMessages()

### 3. Loop Exit Strategy

**Decision**: Check for "exit"/"quit" strings + handle signals via context cancellation

**Rationale**:
- Simple string comparison for command detection
- Cobra/bubbletea already handle Ctrl+C via context
- Scanner.Err() catches Ctrl+D (EOF) naturally
- Minimal code, predictable behavior

**Alternatives considered**:
- Signal handling library: Already handled by existing code
- Complex exit state machine: Over-engineered

**Code pattern**:
```go
input := strings.TrimSpace(scanner.Text())
if input == "exit" || input == "quit" {
    return nil
}
```

### 4. Response Display

**Decision**: Reuse existing Mods bubbletea model execution per message

**Rationale**:
- Preserves existing streaming, formatting, error handling
- No code duplication
- Maintains consistency with non-chat mode behavior
- Respects "Reuse existing patterns" principle

**Alternatives considered**:
- Direct API call without bubbletea: Would lose streaming, formatting
- New response renderer: Code duplication, maintenance burden
- Custom output formatting: Breaks consistency with existing mods output

**Implementation note**: Create new Mods instance per message or reset state between messages

### 5. Cursor/Prompt Display

**Decision**: Use fmt.Print("> ") for prompt, no special cursor handling

**Rationale**:
- Terminal already shows blinking cursor at input position
- Simple, no dependencies
- Matches typical CLI tool patterns (psql, mysql, etc.)
- User requested "simple, minimal"

**Alternatives considered**:
- ANSI escape codes: Unnecessary complexity
- Readline library: External dependency, over-engineered
- Custom prompt rendering: Violates minimalism principle

### 6. Testing Approach

**Decision**: Table-driven tests with mocked stdin/stdout

**Rationale**:
- Standard Go testing pattern seen in existing *_test.go files
- Can test flag parsing, loop behavior, exit conditions independently
- No special testing framework needed

**Test categories**:
1. Flag parsing: --chat flag recognized
2. Input reading: Message sent to LLM
3. Exit commands: "exit"/"quit" terminate cleanly
4. EOF handling: Ctrl+D exits gracefully
5. Empty input: Ignored, prompt returns

**Reference**: See existing test patterns in flag_test.go, main_test.go

## Implementation Dependencies

### Required Changes (Minimal)
1. Add `Chat bool` field to Config struct (config.go)
2. Add `--chat` flag registration in initFlags() (main.go)
3. Add chat mode entry point in rootCmd.RunE (main.go)
4. Implement chat loop function (main.go or new chat.go)

### No Changes Needed
- Message handling: Reuse existing proto.Message
- LLM integration: Reuse existing Mods model
- Streaming: Handled by existing code
- Configuration: Existing API/model selection works

## Best Practices Applied

1. **Test-First**: Tests written before implementation
2. **Minimal Changes**: Only add what's needed for chat mode
3. **Pattern Reuse**: Leverage existing Mods, Config, message structures
4. **No Dependencies**: Use standard library (bufio, fmt, strings)
5. **Simple Design**: Avoid over-engineering (no special cursor, no persistence)

## Open Questions

None - all technical decisions resolved through codebase analysis.
