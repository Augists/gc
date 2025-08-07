package main

import (
	"fmt"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/viper"
)

type CommitMessage struct {
	Type    string
	Scope   string
	Subject string
	Body    string
	Breaking bool
	Issues  string
}

// emojiMap defines emojis for conventional commit types.
var emojiMap = map[string]string{
	"feat":    "✨",
	"fix":     "🐛",
	"docs":    "📚",
	"style":   "🎨",
	"refactor": "♻️",
	"test":    "✅",
	"chore":   "⚙️",
	"build":   "📦",
	"ci":      "🚀",
	"perf":    "⚡️",
}

// promptForCommitMessage interactively prompts the user for commit message details.
func promptForCommitMessage() (CommitMessage, error) {
	message := CommitMessage{}

	// Prompt for Type
	types := []string{"feat", "fix", "docs", "style", "refactor", "test", "chore", "build", "ci", "perf"}
	typePrompt := &survey.Select{
		Message: "Select the commit type:",
		Options: types,
	}
	err := survey.AskOne(typePrompt, &message.Type)
	if err != nil {
		return message, fmt.Errorf("failed to get commit type: %w", err)
	}

	// Prompt for Scope
	showScope := viper.GetBool("commit.show_scope")
	if showScope {
		scopePrompt := &survey.Input{
			Message: "Enter the scope of this change (optional):",
		}
		err = survey.AskOne(scopePrompt, &message.Scope)
		if err != nil {
			return message, fmt.Errorf("failed to get commit scope: %w", err)
		}
	}

	// Prompt for Subject
	subjectPrompt := &survey.Input{
		Message: "Enter a concise subject line:",
		Help:    "Keep it under 50 characters. Describes the change in imperative mood.",
	}
	err = survey.AskOne(subjectPrompt, &message.Subject, survey.WithValidator(survey.Required), survey.WithValidator(survey.MaxLength(100)))
	if err != nil {
		return message, fmt.Errorf("failed to get commit subject: %w", err)
	}

	// Only ask for body, breaking, issues if extra_questions is enabled
	extraQuestions := viper.GetBool("commit.extra_questions")
	if extraQuestions {
		// Prompt for Body
		bodyPrompt := &survey.Editor{
			Message: "Enter a detailed body (optional, press Ctrl+D to finish):\n",
		}
		err = survey.AskOne(bodyPrompt, &message.Body)
		if err != nil {
			return message, fmt.Errorf("failed to get commit body: %w", err)
		}

		// Prompt for Breaking Change
		breakingPrompt := &survey.Confirm{
			Message: "Does this commit introduce a BREAKING CHANGE?",
			Default: false,
		}
		err = survey.AskOne(breakingPrompt, &message.Breaking)
		if err != nil {
			return message, fmt.Errorf("failed to get breaking change info: %w", err)
		}

		// Prompt for Issues
		issuesPrompt := &survey.Input{
			Message: "Enter issue references (e.g., #123, Fixes #456) (optional):",
		}
		err = survey.AskOne(issuesPrompt, &message.Issues)
		if err != nil {
			return message, fmt.Errorf("failed to get issue references: %w", err)
		}
	}

	return message, nil
}

// formatCommitMessage formats the CommitMessage into a conventional commit string.
func formatCommitMessage(msg CommitMessage) string {
	var sb strings.Builder

	addEmoji := viper.GetBool("commit.add_emoji")
	if addEmoji {
		if emoji, ok := emojiMap[msg.Type]; ok {
			sb.WriteString(emoji + " " + msg.Type)
		} else {
			sb.WriteString(msg.Type)
		}
	} else {
		sb.WriteString(msg.Type)
	}

	if msg.Scope != "" {
		sb.WriteString("(" + msg.Scope + ")")
	}
	sb.WriteString(": " + msg.Subject)

	if msg.Body != "" {
		sb.WriteString("\n\n" + msg.Body)
	}

	if msg.Breaking {
		sb.WriteString("\n\nBREAKING CHANGE: ")
		if msg.Body != "" && strings.HasPrefix(msg.Body, "BREAKING CHANGE: ") {
			sb.WriteString(strings.TrimPrefix(msg.Body, "BREAKING CHANGE: "))
		} else {
			sb.WriteString("This commit introduces a breaking change.") // TODO: Prompt for breaking change details
		}
	}

	if msg.Issues != "" {
		sb.WriteString("\n\n" + msg.Issues)
	}

	return sb.String()
}
