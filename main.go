package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

type commitOptions struct {
	AuthorName  string
	AuthorEmail string
}

var (
	rootCmd = &cobra.Command{
		Use:   "gc",
		Short: "gc is a Git commit tool with AI-assisted message generation.",
		Long: `A Git commit tool written in Go that helps you create conventional commits
and can optionally generate commit messages based on your staged changes
using a large language model.

Configuration is loaded from $HOME/.config/gc/config.yaml or environment variables.`,
		Run: func(cmd *cobra.Command, args []string) {
			// Check if inside a Git repository
			if !isGitRepository() {
				fmt.Fprintln(os.Stderr, "Error: Not a Git repository. Please run gc within a Git repository.")
				os.Exit(1)
			}

			// Default behavior: interactive commit
			fmt.Println("Starting interactive commit...")
			commitMsg, err := promptForCommitMessage()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error prompting for commit message: %v\n", err)
				os.Exit(1)
			}

			fullMessage := formatCommitMessage(commitMsg)
			fmt.Printf("\nGenerated Commit Message:\n%s\n", fullMessage)

			// Get author details from config
			opts := commitOptions{
				AuthorName:  viper.GetString("git.author.name"),
				AuthorEmail: viper.GetString("git.author.email"),
			}

			fmt.Printf("DEBUG: Passing to commitChanges (rootCmd): AuthorName: %s, AuthorEmail: %s\n", opts.AuthorName, opts.AuthorEmail)

			err = commitChanges(fullMessage, opts)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error committing changes: %v\n", err)
				os.Exit(1)
			}

			fmt.Printf("Config file used: %s\n", viper.ConfigFileUsed())
		},
	}
	// Variable to hold commit options
	commitOpts commitOptions

	// Flag for AI command to indicate it's running as a Git hook
	aiAsGitHook bool
)

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.AddCommand(aiCmd)
	rootCmd.AddCommand(installHookCmd) // Add the install-hook subcommand

	// Define the --git-hook flag for the aiCmd
	aiCmd.Flags().BoolVar(&aiAsGitHook, "git-hook", false, "Run AI command as a Git hook")
}

func initConfig() {
	var configPath string

	// Determine config file path based on OS
	if runtime.GOOS == "windows" {
		configHome, err := os.UserConfigDir()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error getting user config directory: %v\n", err)
			os.Exit(1)
		}
		configPath = fmt.Sprintf("%s/gc", configHome)
	} else { // For Unix-like systems (Linux, macOS)
		homeDir, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error getting user home directory: %v\n", err)
			os.Exit(1)
		}
		configPath = fmt.Sprintf("%s/.config/gc", homeDir)
	}

	viper.AddConfigPath(configPath)
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")

	// Set default values for configurable options BEFORE reading the config file
	viper.SetDefault("llm.enabled", false)
	viper.SetDefault("llm.model", "gemini-2.5-flash")
	viper.SetDefault("llm.api_key", "") // Should ideally come from env
	viper.SetDefault("commit.add_emoji", false)
	viper.SetDefault("commit.show_scope", false)
	viper.SetDefault("commit.extra_questions", false)

	// Read config file
	viper.AutomaticEnv() // Read environment variables
	if err := viper.ReadInConfig(); err == nil {
		fmt.Println("Using config file:", viper.ConfigFileUsed())
	} else {
		fmt.Printf("No config file found or error reading config: %v\n", err)
		// Create a default config file if not found
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			fmt.Println("Creating default config file...")
			createDefaultConfigFile(configPath)
		}
	}

	// Get Git user.name and user.email for default commit author
	gitUserName, err := getGitConfig("user.name")
	if err != nil {
		fmt.Printf("DEBUG: Error getting git config user.name: %v\n", err)
	} else {
		fmt.Printf("DEBUG: Git config user.name: %s\n", gitUserName)
	}
	gitUserEmail, err := getGitConfig("user.email")
	if err != nil {
		fmt.Printf("DEBUG: Error getting git config user.email: %v\n", err)
	} else {
		fmt.Printf("DEBUG: Git config user.email: %s\n", gitUserEmail)
	}

	// Explicitly set Git author values, overriding any from config file if valid Git config is found
	if gitUserName != "" {
		viper.Set("git.author.name", gitUserName)
	} else {
		viper.Set("git.author.name", "GC User")
	}

	if gitUserEmail != "" {
		viper.Set("git.author.email", gitUserEmail)
	} else {
		viper.Set("git.author.email", "augists@duck.com") // Default email if not found in git config
	}

	fmt.Printf("DEBUG: Final Viper git.author.name: %s\n", viper.GetString("git.author.name"))
	fmt.Printf("DEBUG: Final Viper git.author.email: %s\n", viper.GetString("git.author.email"))
}

func createDefaultConfigFile(configPath string) {
	// Ensure the directory exists
	err := os.MkdirAll(configPath, 0o755)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating config directory: %v\n", err)
		return
	}

	// Write default config content
	defaultConfigContent := []byte(`
llm:
  enabled: false
  model: gemini-1.5-flash
  api_key: ""

commit:
  add_emoji: true
  show_scope: true
  extra_questions: false

git:
  author:
    name: "GC User" # Will be overwritten by git config user.name if available
    email: "crush@charm.land" # Will be overwritten by git config user.email if available
`)

	configFilePath := fmt.Sprintf("%s/config.yaml", configPath)
	err = os.WriteFile(configFilePath, defaultConfigContent, 0o644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error writing default config file: %v\n", err)
		return
	}
	fmt.Printf("Default config file created at %s\n", configFilePath)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error executing command: %v\n", err)
		os.Exit(1)
	}
}

var aiCmd = &cobra.Command{
	Use:   "ai",
	Short: "Generate commit message using AI",
	Long:  `Generates a Git commit message based on staged changes using a configured LLM.`,
	Run: func(cmd *cobra.Command, args []string) {
		// Check if inside a Git repository
		if !aiAsGitHook && !isGitRepository() {
			fmt.Fprintln(os.Stderr, "Error: Not a Git repository. Please run gc within a Git repository.")
			os.Exit(1)
		}

		fmt.Println("Generating commit message with AI...")

		stagedDiff, err := getStagedDiff()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error getting staged diff: %v\n", err)
			// If running as a hook, don't exit, just return empty to let user write manually
			if aiAsGitHook {
				fmt.Fprintln(os.Stderr, "Error getting staged diff for AI. Proceeding with manual commit.")
				return
			}
			os.Exit(1)
		}

		if stagedDiff == "" {
			fmt.Println("No staged changes found. Please stage changes before generating a commit message with AI.")
			// If running as a hook, don't exit, just return empty to let user write manually
			if aiAsGitHook {
				return
			}
			return
		}

		llmEnabled := viper.GetBool("llm.enabled")
		if !llmEnabled {
			fmt.Println("LLM integration is disabled in config. To enable, set 'llm.enabled: true' in your config.yaml.")
			// If running as a hook, don't exit, just return empty to let user write manually
			if aiAsGitHook {
				return
			}
			return
		}

		commitMessage, err := generateCommitMessageWithAI(stagedDiff)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error generating commit message with AI: %v\n", err)
			// If running as a hook, don't exit, just return empty to let user write manually
			if aiAsGitHook {
				fmt.Fprintln(os.Stderr, "Error generating AI message. Proceeding with manual commit.")
				return
			}
			return
		}

		fmt.Printf("\nAI Generated Commit Message:\n%s\n", commitMessage)

		// If running as a git hook, print the message to stdout so the hook script can capture it.
		// Otherwise, proceed with direct commit.
		if aiAsGitHook {
			fmt.Print(commitMessage)
		} else {
			// Get author details from config
			opts := commitOptions{
				AuthorName:  viper.GetString("git.author.name"),
				AuthorEmail: viper.GetString("git.author.email"),
			}

			fmt.Printf("DEBUG: Passing to commitChanges (aiCmd): AuthorName: %s, AuthorEmail: %s\n", opts.AuthorName, opts.AuthorEmail)

			err = commitChanges(commitMessage, opts)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error committing AI generated changes: %v\n", err)
				os.Exit(1)
			}
		}
	},
}

var installHookCmd = &cobra.Command{
	Use:   "install-hook",
	Short: "Installs the gc prepare-commit-msg Git hook",
	Long:  `Installs a Git 'prepare-commit-msg' hook that uses 'gc ai' to generate commit messages.`,
	Run: func(cmd *cobra.Command, args []string) {
		// Check if inside a Git repository
		if !isGitRepository() {
			fmt.Fprintln(os.Stderr, "Error: Not a Git repository. Please run install-hook within a Git repository.")
			os.Exit(1)
		}

		gitHooksPath, err := getGitHooksPath()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error getting Git hooks path: %v\n", err)
			os.Exit(1)
		}

		hookFilePath := filepath.Join(gitHooksPath, "prepare-commit-msg")

		executablePath, err := os.Executable()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error getting gc executable path: %v\n", err)
			os.Exit(1)
		}

		hookContent := fmt.Sprintf(`#!/bin/sh
# gc prepare-commit-msg hook

COMMIT_EDITMSG=$1

# Generate AI message and write to COMMIT_EDITMSG
# Using the full path to gc executable
"%s" ai --git-hook > "$COMMIT_EDITMSG"

# Fallback to default if AI generation fails or is disabled
if [ ! -s "$COMMIT_EDITMSG" ]; then
  echo "" > "$COMMIT_EDITMSG" # Ensure file is empty if no content
fi

`, executablePath)

		err = os.WriteFile(hookFilePath, []byte(hookContent), 0o755) // 0o755 gives read/write/execute for owner, read/execute for others
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error writing hook file: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Successfully installed gc prepare-commit-msg hook at %s\n", hookFilePath)
	},
}
