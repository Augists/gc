package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/charmbracelet/log"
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
				log.Error("Not a Git repository. Please run gc within a Git repository.")
				os.Exit(1)
			}

			// Default behavior: interactive commit
			log.Info("Starting interactive commit...")
			commitMsg, err := promptForCommitMessage()
			if err != nil {
				log.Fatalf("Error prompting for commit message: %v", err)
			}

			fullMessage := formatCommitMessage(commitMsg)
			log.Infof("\nGenerated Commit Message:\n%s\n", fullMessage)

			// Get author details from config
			opts := commitOptions{
				AuthorName:  viper.GetString("git.author.name"),
				AuthorEmail: viper.GetString("git.author.email"),
			}

			log.Debugf("Passing to commitChanges (rootCmd): AuthorName: %s, AuthorEmail: %s", opts.AuthorName, opts.AuthorEmail)

			err = commitChanges(fullMessage, opts)
			if err != nil {
				log.Fatalf("Error committing changes: %v", err)
			}

			log.Infof("Config file used: %s", viper.ConfigFileUsed())
		},
	}
	// Variable to hold commit options
	commitOpts commitOptions

	// Flag for AI command to indicate it's running as a Git hook
	aiAsGitHook bool

	// Verbosity flag
	verboseCount int
)

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().CountVarP(&verboseCount, "verbose", "v", "Enable verbose logging (e.g., -v for INFO, -vv for DEBUG)")

	rootCmd.AddCommand(aiCmd)
	rootCmd.AddCommand(installHookCmd) // Add the install-hook subcommand

	// Define the --git-hook flag for the aiCmd
	aiCmd.Flags().BoolVar(&aiAsGitHook, "git-hook", false, "Run AI command as a Git hook")
}

func initConfig() {
	setupLogger(verboseCount)

	var configPath string

	// Determine config file path based on OS
	if runtime.GOOS == "windows" {
		configHome, err := os.UserConfigDir()
		if err != nil {
			log.Fatalf("Error getting user config directory: %v", err)
		}
		configPath = filepath.Join(configHome, "gc")
	} else { // For Unix-like systems (Linux, macOS)
		homeDir, err := os.UserHomeDir()
		if err != nil {
			log.Fatalf("Error getting user home directory: %v", err)
		}
		configPath = filepath.Join(homeDir, ".config", "gc")
	}

	viper.AddConfigPath(configPath)
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")

	// Set default values for configurable options BEFORE reading the config file
	viper.SetDefault("llm.enabled", false)
	viper.SetDefault("llm.model", "gemini-1.5-flash")
	viper.SetDefault("llm.api_key", "") // Should ideally come from env
	viper.SetDefault("commit.add_emoji", false)
	viper.SetDefault("commit.show_scope", false)
	viper.SetDefault("commit.extra_questions", false)

	// Read config file
	viper.AutomaticEnv() // Read environment variables
	if err := viper.ReadInConfig(); err == nil {
		log.Infof("Using config file: %s", viper.ConfigFileUsed())
	} else {
		log.Warnf("No config file found or error reading config: %v", err)
		// Create a default config file if not found
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			log.Info("Creating default config file...")
			createDefaultConfigFile(configPath)
		}
	}

	// Get Git user.name and user.email for default commit author
	gitUserName, err := getGitConfig("user.name")
	if err != nil {
		log.Debugf("Error getting git config user.name: %v", err)
	} else {
		log.Debugf("Git config user.name: %s", gitUserName)
	}
	gitUserEmail, err := getGitConfig("user.email")
	if err != nil {
		log.Debugf("Error getting git config user.email: %v", err)
	} else {
		log.Debugf("Git config user.email: %s", gitUserEmail)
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

	log.Debugf("Final Viper git.author.name: %s", viper.GetString("git.author.name"))
	log.Debugf("Final Viper git.author.email: %s", viper.GetString("git.author.email"))
}

func createDefaultConfigFile(configPath string) {
	// Ensure the directory exists
	err := os.MkdirAll(configPath, 0o755)
	if err != nil {
		log.Errorf("Error creating config directory: %v", err)
		return
	}

	// Write default config content
	defaultConfigContent := []byte(`
# gc config.example.yaml

# LLM (Large Language Model) integration settings
llm:
  enabled: true           # Set to true to enable AI commit message generation
  model: gemini-2.5-flash # Specify the LLM model (e.g., gemini-1.5-flash, gpt-4o)
  # api_key: ""           # Your API key for the LLM. It's recommended to set this via
                          # an environment variable (e.g., GEMINI_API_KEY) for security.
                          # If both are provided, the environment variable takes precedence.
  prompt_template: "Given the following git diff, generate a concise and conventional commit message.
Follow the Conventional Commits specification (type(scope): subject\n\nbody).
Keep the subject line under 50 characters if possible. The body should explain the 'why' and 'how'.

%s

Git Diff:
%s

Commit Message:"


# Commit message generation settings
commit:
  add_emoji: true         # Whether to prepend commit types with emojis (e.g., ✨feat:)
  show_scope: true        # Whether to prompt for a commit scope (e.g., feat(parser):)
  extra_questions: false  # Enable additional interactive questions for commit body, breaking changes, etc.

# Git settings
git:
  author:
    name: ""              # Default Git author name. If not set, gc will try to read from 'git config user.name'.
                          # If git config is also not set, this default will be used.
    email: ""             # Default Git author email. If not set, gc will try to read from 'git config user.email'.
                          # If git config is also not set, this default will be used.
`)

	configFilePath := filepath.Join(configPath, "config.yaml")
	err = os.WriteFile(configFilePath, defaultConfigContent, 0o644)
	if err != nil {
		log.Errorf("Error writing default config file: %v", err)
		return
	}
	log.Infof("Default config file created at %s", configFilePath)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		log.Fatalf("Error executing command: %v", err)
	}
}

var aiCmd = &cobra.Command{
	Use:   "ai",
	Short: "Generate commit message using AI",
	Long:  `Generates a Git commit message based on staged changes using a configured LLM.`,
	Run: func(cmd *cobra.Command, args []string) {
		// Check if inside a Git repository
		if !aiAsGitHook && !isGitRepository() {
			log.Error("Not a Git repository. Please run gc within a Git repository.")
			os.Exit(1)
		}

		log.Info("Generating commit message with AI...")

		stagedDiff, err := getStagedDiff()
		if err != nil {
			log.Errorf("Error getting staged diff: %v", err)
			// If running as a hook, don't exit, just return empty to let user write manually
			if aiAsGitHook {
				log.Error("Error getting staged diff for AI. Proceeding with manual commit.")
				return
			}
			os.Exit(1)
		}

		if stagedDiff == "" {
			log.Info("No staged changes found. Please stage changes before generating a commit message with AI.")
			// If running as a hook, don't exit, just return empty to let user write manually
			if aiAsGitHook {
				return
			}
			return
		}

		llmEnabled := viper.GetBool("llm.enabled")
		if !llmEnabled {
			log.Info("LLM integration is disabled in config. To enable, set 'llm.enabled: true' in your config.yaml.")
			// If running as a hook, don't exit, just return empty to let user write manually
			if aiAsGitHook {
				return
			}
			return
		}

		commitMessage, err := generateCommitMessageWithAI(stagedDiff)
		if err != nil {
			log.Errorf("Error generating commit message with AI: %v", err)
			// If running as a hook, don't exit, just return empty to let user write manually
			if aiAsGitHook {
				log.Error("Error generating AI message. Proceeding with manual commit.")
				return
			}
			return
		}

		log.Infof("\nAI Generated Commit Message:\n%s\n", commitMessage)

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

			log.Debugf("Passing to commitChanges (aiCmd): AuthorName: %s, AuthorEmail: %s", opts.AuthorName, opts.AuthorEmail)

			err = commitChanges(commitMessage, opts)
			if err != nil {
				log.Fatalf("Error committing AI generated changes: %v", err)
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
			log.Error("Not a Git repository. Please run install-hook within a Git repository.")
			os.Exit(1)
		}

		gitHooksPath, err := getGitHooksPath()
		if err != nil {
			log.Fatalf("Error getting Git hooks path: %v", err)
		}

		hookFilePath := filepath.Join(gitHooksPath, "prepare-commit-msg")

		executablePath, err := os.Executable()
		if err != nil {
			log.Fatalf("Error getting gc executable path: %v", err)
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
			log.Fatalf("Error writing hook file: %v", err)
		}

		log.Infof("Successfully installed gc prepare-commit-msg hook at %s", hookFilePath)
	},
}
