package applescript

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// Executor はAppleScriptコマンドを実行するヘルパーです
type Executor struct{}

// NewExecutor は新しいExecutorを作成します
func NewExecutor() *Executor {
	return &Executor{}
}

// Execute はAppleScriptコマンドを実行します
func (e *Executor) Execute(script string) (string, error) {
	cmd := exec.Command("osascript", "-e", script)
	
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	
	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("AppleScript execution failed: %w\nStderr: %s", err, stderr.String())
	}
	
	output := strings.TrimSpace(stdout.String())
	return output, nil
}

// ExecuteMultiline は複数行のAppleScriptを実行します
func (e *Executor) ExecuteMultiline(scriptLines ...string) (string, error) {
	script := strings.Join(scriptLines, "\n")
	return e.Execute(script)
}

// ExecuteFile はAppleScriptファイルを実行します
func (e *Executor) ExecuteFile(filePath string) (string, error) {
	cmd := exec.Command("osascript", filePath)
	
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	
	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("AppleScript file execution failed: %w\nStderr: %s", err, stderr.String())
	}
	
	output := strings.TrimSpace(stdout.String())
	return output, nil
}

// Escape はAppleScript文字列内の特殊文字をエスケープします
func (e *Executor) Escape(s string) string {
	// AppleScriptでは、ダブルクォートとバックスラッシュをエスケープする必要がある
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\"", "\\\"")
	return s
}

// QuoteString はAppleScript用の文字列をクォートします
func (e *Executor) QuoteString(s string) string {
	return fmt.Sprintf("\"%s\"", e.Escape(s))
}
