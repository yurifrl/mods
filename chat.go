package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/mods/internal/cache"
	"github.com/charmbracelet/x/exp/ordered"
)

// initializeChatSession sets up session IDs for chat mode
// T009-T010: Session initialization
func initializeChatSession(cfg *Config) error {
	// Skip session setup in tests (db is nil)
	if db == nil {
		cfg.cacheWriteToID = newConversationID()
		cfg.cacheWriteToTitle = cfg.Title
		cfg.cacheReadFromID = ""
		return nil
	}

	continueLast := cfg.ContinueLast || (cfg.Continue != "" && cfg.Title == "")
	readID := ordered.First(cfg.Continue, cfg.Show)
	writeID := ordered.First(cfg.Title, cfg.Continue)
	title := writeID

	// Find existing conversation if continuing
	if readID != "" || continueLast || cfg.ShowLast {
		convo, err := db.Find(readID)
		if err == nil && convo != nil {
			readID = convo.ID
		}
	}

	// If continuing last, use same ID for read and write
	if continueLast {
		writeID = readID
	}

	// Generate new ID if needed
	if writeID == "" {
		writeID = newConversationID()
	}

	// Handle title-based lookup
	if !sha1reg.MatchString(writeID) {
		convo, err := db.Find(writeID)
		if err != nil {
			// New conversation with title
			writeID = newConversationID()
		} else {
			writeID = convo.ID
		}
	}

	// Apply to config
	cfg.cacheWriteToID = writeID
	cfg.cacheWriteToTitle = title
	cfg.cacheReadFromID = readID

	return nil
}

// runChatMode implements the interactive chat loop for mods --chat
// T011: Main function with scanner loop and prompt display
func runChatMode(ctx context.Context, cfg *Config, input io.Reader, output io.Writer) error {
	scanner := bufio.NewScanner(input)

	// Initialize conversation cache
	convoCache, err := cache.NewConversations(cfg.CachePath)
	if err != nil {
		return modsError{err, "Couldn't initialize conversation cache."}
	}

	// T009-T010: Initialize session IDs for chat
	if err := initializeChatSession(cfg); err != nil {
		return err
	}

	// T011: Load existing messages if continuing
	// Note: Messages will be loaded by setupStreamContext on first run
	// After first message, clear readID to prevent reloading stale cache
	initialReadID := cfg.cacheReadFromID

	// T015: Create Mods instance once to maintain conversation history
	mods := newMods(ctx, stderrRenderer(), cfg, db, convoCache)

	// Display initial prompt
	fmt.Fprint(output, "> ")

	// T013: Main loop with input trimming and empty input handling
	for scanner.Scan() {
		input := strings.TrimSpace(scanner.Text())

		// T013: Handle empty input
		if input == "" {
			fmt.Fprint(output, "> ")
			continue
		}

		// T020: Check for exit commands (US2)
		if input == "exit" || input == "quit" {
			return nil
		}

		// Echo user input for persistence
		fmt.Fprintln(output, input)

		// T014: Construct message from user input
		cfg.Prefix = input
		mods.Config.Prefix = input

		// Set Raw mode to prevent bubbletea from auto-printing (we handle output)
		mods.Config.Raw = true

		// Reset state for next message (configLoadedState skips Init/session setup)
		mods.state = configLoadedState
		mods.Output = ""
		mods.Input = ""

		// T002-T003: Set up tea program options without alternate screen
		opts := []tea.ProgramOption{
			tea.WithInput(nil),       // No interactive input during response
			tea.WithoutRenderer(),    // No alternate screen - direct output for persistence
		}

		// Run the Mods model to get response
		p := tea.NewProgram(mods, opts...)
		m, err := p.Run()
		if err != nil {
			return modsError{err, "Couldn't run Mods program."}
		}

		// Check for errors from the model execution
		mods = m.(*Mods)
		if mods.Error != nil {
			// Display error but continue chat session
			fmt.Fprintf(output, "Error: %v\n", mods.Error)
			fmt.Fprint(output, "> ")
			continue
		}

		// T004: AI response already printed by bubbletea streaming (View()->fmt.Print)
		// With WithoutRenderer(), View() is called and prints m.content directly to stdout
		// No need to print again (would duplicate)

		// Clear readID after first message to prevent reloading stale cache
		// Messages are now in memory (mods.messages), don't reload from disk
		if initialReadID != "" {
			cfg.cacheReadFromID = ""
			mods.Config.cacheReadFromID = ""
			initialReadID = "" // Only clear once
		}

		// T012: Save conversation after each message exchange
		if db != nil {
			if err := saveConversation(mods); err != nil {
				// Log error but continue chat
				fmt.Fprintf(output, "\nWarning: Could not save conversation: %v\n", err)
			}
		}

		// T016: Conversation context is preserved through mods.messages
		// The Mods model maintains message history internally

		// Display next prompt
		fmt.Fprint(output, "\n> ")
	}

	// T013: Final save before exit
	if db != nil {
		if err := saveConversation(mods); err != nil {
			// Return error on final save failure
			return err
		}
	}

	// T021: Handle EOF (Ctrl+D) - scanner.Err() returns nil on EOF
	if err := scanner.Err(); err != nil {
		return err
	}

	return nil
}
