package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/gospecify/gospecify/internal/domain"
	"github.com/gospecify/gospecify/internal/guard"
	"github.com/gospecify/gospecify/internal/i18n"
	"github.com/spf13/cobra"
)

// maxHookInput bounds the payload read from the hook; Write calls carry the whole file.
const maxHookInput = 32 << 20

type hookResponse struct {
	Permission   string `json:"permission"`
	UserMessage  string `json:"user_message,omitempty"`
	AgentMessage string `json:"agent_message,omitempty"`
}

func newGuardCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "guard",
		Short: "Block agent edits to protected paths (called by the Cursor hook)",
		Long:  "Read a preToolUse hook payload from stdin and deny edits to the paths listed in .specify/protected-paths.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return json.NewEncoder(cmd.OutOrStdout()).Encode(runGuard(cmd.InOrStdin()))
		},
	}
}

// runGuard fails closed: whatever cannot be verified is denied.
func runGuard(stdin io.Reader) hookResponse {
	cwd, err := os.Getwd()
	if err != nil {
		return denyResponse(i18n.T("guard.deny.error", err.Error()))
	}
	projectRoot, err := domain.FindProjectRoot(cwd)
	if err != nil {
		return hookResponse{Permission: "allow"}
	}

	payload, err := io.ReadAll(io.LimitReader(stdin, maxHookInput+1))
	if err == nil && len(payload) > maxHookInput {
		err = errors.New("hook input too large")
	}
	if err != nil {
		return denyResponse(i18n.T("guard.deny.error", err.Error()))
	}

	decision, err := guard.Evaluate(projectRoot, payload)
	if err != nil {
		return denyResponse(i18n.T("guard.deny.error", err.Error()))
	}
	switch decision.Reason {
	case guard.Protected:
		return denyResponse(i18n.T("guard.deny.protected", decision.Tool, decision.Path))
	case guard.SelfProtected:
		return denyResponse(i18n.T("guard.deny.self", decision.Tool, decision.Path))
	default:
		return hookResponse{Permission: "allow"}
	}
}

// denyResponse logs the denial to stderr and repeats the message in both fields,
// because Cursor hands user_message to the agent for file tools.
func denyResponse(message string) hookResponse {
	fmt.Fprintln(os.Stderr, "gospecify guard: "+message)
	return hookResponse{Permission: "deny", UserMessage: message, AgentMessage: message}
}
