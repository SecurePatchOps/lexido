package commands

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// Regular expression to find @run[<COMMAND>]
var commandRegex = regexp.MustCompile(`@run\[(.*?)\]`)

var blockedCommandNames = map[string]struct{}{
	"bash":     {},
	"csh":      {},
	"dash":     {},
	"doas":     {},
	"fish":     {},
	"npx":      {},
	"node":     {},
	"perl":     {},
	"php":      {},
	"python":   {},
	"python2":  {},
	"python3":  {},
	"rsh":      {},
	"ruby":     {},
	"scp":      {},
	"sh":       {},
	"sftp":     {},
	"su":       {},
	"sudo":     {},
	"tcsh":     {},
	"tee":      {},
	"wget":     {},
	"zsh":      {},
	"curl":     {},
	"dd":       {},
	"fdisk":    {},
	"mkfs":     {},
	"mount":    {},
	"mv":       {},
	"parted":   {},
	"rm":       {},
	"rmdir":    {},
	"ssh":      {},
	"truncate": {},
	"umount":   {},
	"chattr":   {},
	"chgrp":    {},
	"chmod":    {},
	"chown":    {},
}

func isSafeCommand(cmdStr string) bool {
	parts := strings.Fields(cmdStr)
	if len(parts) == 0 {
		return false
	}

	name := strings.ToLower(filepath.Base(parts[0]))
	if _, blocked := blockedCommandNames[name]; blocked {
		return false
	}

	return true
}

func filterSafeCommands(commands []string) []string {
	safe := make([]string, 0, len(commands))
	for _, cmdStr := range commands {
		if isSafeCommand(cmdStr) {
			safe = append(safe, cmdStr)
			continue
		}

		log.Printf("Skipping unsafe command from model output: %q", cmdStr)
	}

	return safe
}

// Function to parse commands from the response @run[<COMMAND>]
func ParseCommands(responseContent string) []string {
	matches := commandRegex.FindAllStringSubmatch(responseContent, -1)

	var commands []string
	for _, match := range matches {
		// Each match is a slice where the first element is the whole match
		// and the second element is the captured group (the command)
		if len(match) > 1 {
			commands = append(commands, match[1]) // Append the command
		}
	}

	return filterSafeCommands(commands)
}

// Function to highlight all occurrences of @run[<COMMAND>] in the responseContent
func HighlightCommands(responseContent string) string {
	// ANSI color codes for highlighting
	startHighlight := "\033[34m"
	endHighlight := "\033[0m"

	// Replace matches with highlighted version
	highlightedContent := commandRegex.ReplaceAllStringFunc(responseContent, func(match string) string {
		return startHighlight + match[5:len(match)-1] + endHighlight
	})

	return highlightedContent
}

// Run commands from model
func RunCommands(commands []string) {
	for _, cmdStr := range filterSafeCommands(commands) {
		parts := strings.Fields(cmdStr)
		if len(parts) == 0 {
			continue
		}
		cmd := exec.Command(parts[0], parts[1:]...)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Run(); err != nil {
			log.Printf("Error running command %q: %v", cmdStr, err)
			continue
		}
	}
}

// Function to detect if any of the commands are being ran as sudo
func ContainsSudo(commands []string) bool {
	for _, cmdStr := range commands {
		if strings.HasPrefix(cmdStr, "sudo") {
			return true
		}
	}
	return false
}
