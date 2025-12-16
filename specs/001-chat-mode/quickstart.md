# Quickstart: Interactive Chat Mode

**Feature**: 001-chat-mode
**Last Updated**: 2025-12-07

## What is Chat Mode?

Interactive terminal session for back-and-forth conversations with AI. Type question, press enter, get answer, repeat.

## Quick Start

```bash
# Start chat mode with default settings
mods --chat

# Start chat with specific model
mods --chat --model gpt-4

# Start chat with role
mods --chat --role shell

# Exit chat
> exit
# or
> quit
# or press Ctrl+C or Ctrl+D
```

## Basic Usage

1. **Start chat**:
   ```bash
   mods --chat
   ```

2. **Type your question** and press Enter:
   ```
   > what is Go?

   Go is a statically typed, compiled programming language...

   > tell me more about goroutines

   Goroutines are lightweight threads managed by Go runtime...
   ```

3. **Exit when done**:
   ```
   > exit
   ```

## Examples

### Development Help
```bash
mods --chat --role shell
> how do I list files recursively
find . -type f

> show hidden files too
ls -la
```

### Learning Session
```bash
mods --chat --model gpt-4
> explain kubernetes pods

[detailed explanation]

> how do they differ from containers?

[comparison explanation]

> give me an example yaml

[sample configuration]
```

## Flags Compatibility

All standard mods flags work with `--chat`:

```bash
# Custom model
mods --chat --model claude-3

# Output formatting
mods --chat --format --format-as json

# Token limits
mods --chat --max-tokens 1000

# Temperature control
mods --chat --temp 0.7

# Custom role
mods --chat --role code-reviewer
```

## Behavior Notes

- **Context preserved**: Previous messages in the session inform later responses
- **No persistence**: Conversation history lost when exiting (not saved with --title)
- **Streaming**: Responses stream to terminal just like non-chat mode
- **Empty input**: Pressing Enter without typing anything shows prompt again
- **Errors**: Network/API errors displayed, chat continues (can retry)

## Tips

1. **Keep it focused**: Start new chat session for new topics
2. **Use roles**: `--role` applies to entire chat session
3. **Model selection**: Choose model before starting (can't change mid-chat)
4. **Quick exit**: Ctrl+C works anytime
5. **Long responses**: Scroll normally, terminal handles overflow

## Differences from Regular mods

| Feature | Regular mods | Chat Mode |
|---------|--------------|-----------|
| Invocation | One-shot command | Interactive loop |
| Context | Single prompt | Multi-turn conversation |
| Exit | Automatic after response | Manual (exit/quit/Ctrl+C) |
| Persistence | Optional with --title | None (ephemeral) |
| Input | Command args + stdin | Interactive typing |

## Troubleshooting

**Chat doesn't start**:
- Check API key configured: `mods --settings`
- Verify model available: `mods --api <api-name>`

**Responses seem wrong**:
- Context is preserved - earlier messages affect later ones
- Start fresh chat for new topic

**Can't exit**:
- Type `exit` or `quit`
- Press Ctrl+C
- Press Ctrl+D (EOF)

**Want to save conversation**:
- Chat mode doesn't save automatically
- Copy/paste important exchanges manually
- For persistent conversations, use regular mods with `--continue` flag instead
