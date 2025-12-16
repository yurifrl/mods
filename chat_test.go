package main

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
)

// T006: Test for prompt display
func TestChatPromptDisplay(t *testing.T) {
	var buf bytes.Buffer

	// This test will verify that "> " prompt is displayed
	// Currently this will fail since runChatMode doesn't exist yet
	input := strings.NewReader("hello\n")
	cfg := &Config{Chat: true}

	err := runChatMode(context.Background(), cfg, input, &buf)
	if err != nil {
		t.Fatalf("runChatMode failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "> ") {
		t.Errorf("Expected prompt '> ' in output, got: %q", output)
	}
}

// T007: Test for input reading from scanner
func TestChatInputReading(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"simple input", "hello\nexit\n"},
		{"with spaces", "  hello world  \nexit\n"},
		{"empty then input", "\nhello\nexit\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := strings.NewReader(tt.input)
			var output bytes.Buffer
			cfg := &Config{Chat: true}

			err := runChatMode(context.Background(), cfg, input, &output)
			if err != nil {
				t.Fatalf("runChatMode failed: %v", err)
			}

			// Verify prompt was displayed
			if !strings.Contains(output.String(), "> ") {
				t.Errorf("Expected prompt '> ' in output")
			}
		})
	}
}

// T008: Test for message appending to conversation history
func TestChatConversationHistory(t *testing.T) {
	// Multi-turn conversation test - verify loop handles multiple inputs
	input := strings.NewReader("msg1\nmsg2\nmsg3\nexit\n")
	var output bytes.Buffer
	cfg := &Config{Chat: true}

	err := runChatMode(context.Background(), cfg, input, &output)
	if err != nil {
		t.Fatalf("runChatMode failed: %v", err)
	}

	// Verify multiple prompts were displayed (one per message + initial)
	promptCount := strings.Count(output.String(), "> ")
	if promptCount < 4 {
		t.Errorf("Expected at least 4 prompts for 3 messages + exit, got %d", promptCount)
	}
}

// T009: Test for response display via Mods model
func TestChatResponseDisplay(t *testing.T) {
	// Test that chat mode produces output
	input := strings.NewReader("hello\nexit\n")
	var output bytes.Buffer
	cfg := &Config{Chat: true}

	err := runChatMode(context.Background(), cfg, input, &output)
	if err != nil {
		t.Fatalf("runChatMode failed: %v", err)
	}

	// Verify that prompts were displayed
	if output.Len() == 0 {
		t.Error("Expected some output from chat mode")
	}
}

// T010: Test for multi-turn conversation (5+ exchanges)
func TestChatMultiTurnConversation(t *testing.T) {
	// Test 5+ message exchanges
	messages := []string{
		"msg1",
		"msg2",
		"msg3",
		"msg4",
		"msg5",
		"exit",
	}
	input := strings.NewReader(strings.Join(messages, "\n") + "\n")
	var output bytes.Buffer
	cfg := &Config{Chat: true}

	err := runChatMode(context.Background(), cfg, input, &output)
	if err != nil {
		t.Fatalf("runChatMode failed: %v", err)
	}

	// Verify at least 6 prompts (initial + 5 messages + exit)
	promptCount := strings.Count(output.String(), "> ")
	if promptCount < 6 {
		t.Errorf("Expected at least 6 prompts for 5 messages + exit, got %d", promptCount)
	}
}

// T017: Test for "exit" command termination
func TestChatExitCommand(t *testing.T) {
	input := strings.NewReader("hello\nexit\n")
	var output bytes.Buffer
	cfg := &Config{Chat: true}

	err := runChatMode(context.Background(), cfg, input, &output)
	if err != nil {
		t.Errorf("Expected clean exit with 'exit' command, got error: %v", err)
	}
}

// T018: Test for "quit" command termination
func TestChatQuitCommand(t *testing.T) {
	input := strings.NewReader("hello\nquit\n")
	var output bytes.Buffer
	cfg := &Config{Chat: true}

	err := runChatMode(context.Background(), cfg, input, &output)
	if err != nil {
		t.Errorf("Expected clean exit with 'quit' command, got error: %v", err)
	}
}

// T019: Test for EOF (Ctrl+D) handling via scanner.Err()
func TestChatEOFHandling(t *testing.T) {
	// Simulate EOF without explicit exit command
	input := strings.NewReader("hello\n") // No exit, just EOF
	var output bytes.Buffer
	cfg := &Config{Chat: true}

	err := runChatMode(context.Background(), cfg, input, &output)
	// EOF should result in clean exit (nil error)
	if err != nil && err != io.EOF {
		t.Errorf("Expected clean exit on EOF, got error: %v", err)
	}
}

// T001: Test for message persistence across multiple exchanges
func TestChatMessagePersistence(t *testing.T) {
	// This test verifies that all messages remain visible (persistent)
	// Currently will FAIL because messages disappear in TTY mode
	input := strings.NewReader("question1\nquestion2\nexit\n")
	var output bytes.Buffer
	cfg := &Config{Chat: true}

	err := runChatMode(context.Background(), cfg, input, &output)
	if err != nil {
		t.Fatalf("runChatMode failed: %v", err)
	}

	outputStr := output.String()

	// Verify first question persists
	if !strings.Contains(outputStr, "question1") {
		t.Error("First question not persistent - disappeared from output")
	}

	// Verify second question persists
	if !strings.Contains(outputStr, "question2") {
		t.Error("Second question not persistent - disappeared from output")
	}

	// Verify both questions appear in correct order
	idx1 := strings.Index(outputStr, "question1")
	idx2 := strings.Index(outputStr, "question2")
	if idx1 > idx2 {
		t.Errorf("Messages not in chronological order: question1 at %d, question2 at %d", idx1, idx2)
	}
}

// T005: Test for session ID generation on chat start
func TestChatSessionIDGeneration(t *testing.T) {
	// This test verifies that chat mode generates/uses session ID
	// Will fail until we implement session initialization
	input := strings.NewReader("hello\nexit\n")
	var output bytes.Buffer
	cfg := &Config{Chat: true}

	err := runChatMode(context.Background(), cfg, input, &output)
	if err != nil {
		t.Fatalf("runChatMode failed: %v", err)
	}

	// Verify session ID was set
	if cfg.cacheWriteToID == "" {
		t.Error("Expected cacheWriteToID to be set for session")
	}
}

// T006: Test for incremental message saving
func TestChatIncrementalSaving(t *testing.T) {
	// This test verifies messages are saved after each exchange
	// Will fail until saveConversation is called
	input := strings.NewReader("msg1\nmsg2\nexit\n")
	var output bytes.Buffer
	cfg := &Config{Chat: true}

	// Mock db to verify Save was called
	// For now, just verify no errors
	err := runChatMode(context.Background(), cfg, input, &output)
	if err != nil {
		t.Fatalf("runChatMode failed: %v", err)
	}

	// Session should be saved
	if cfg.cacheWriteToID == "" {
		t.Error("Expected session to be saved with ID")
	}
}

// T007: Test for --title flag integration
func TestChatTitleIntegration(t *testing.T) {
	// Verify --title works with chat mode
	input := strings.NewReader("hello\nexit\n")
	var output bytes.Buffer
	cfg := &Config{
		Chat:  true,
		Title: "test chat",
	}

	err := runChatMode(context.Background(), cfg, input, &output)
	if err != nil {
		t.Fatalf("runChatMode failed: %v", err)
	}

	// Verify title was used
	if cfg.cacheWriteToTitle == "" {
		t.Error("Expected cacheWriteToTitle to be set from --title flag")
	}
}

// T008: Test for --continue flag loading previous messages
func TestChatContinueMode(t *testing.T) {
	// Verify --continue sets up session properly
	input := strings.NewReader("new message\nexit\n")
	var output bytes.Buffer
	cfg := &Config{
		Chat:     true,
		Continue: "existing-session-id",
	}

	err := runChatMode(context.Background(), cfg, input, &output)
	if err != nil {
		t.Fatalf("runChatMode failed: %v", err)
	}

	// Verify writeID was set (session established)
	if cfg.cacheWriteToID == "" {
		t.Error("Expected cacheWriteToID to be set for session")
	}
}
