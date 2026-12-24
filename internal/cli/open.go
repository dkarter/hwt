package cli

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/dkarter/hwt/internal/session"
	"github.com/dkarter/hwt/internal/worktree"
	"github.com/spf13/cobra"
)

func (a *app) openCommand() *cobra.Command {
	var cwd string
	var focus, jsonOutput bool
	cmd := &cobra.Command{
		Use:   "open",
		Short: "Open an existing linked checkout in Rex without rerunning setup",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			backend, err := a.worktreeBackend(cmd)
			if err != nil {
				return err
			}
			if backend.rex == nil {
				return errors.New("hwt open requires a Rex terminal")
			}
			path, gitDir, err := worktree.LinkedCheckout(cwd)
			if err != nil {
				return err
			}
			result, err := backend.openCheckout(path, gitDir, filepath.Base(path), focus, nil)
			if err != nil {
				return err
			}
			if jsonOutput {
				return worktree.EncodeResult(cmd.OutOrStdout(), struct {
					session.RexIDs
					Path string `json:"path"`
				}{RexIDs: result.RexIDs, Path: path})
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Opened %s%s\n", path, sessionSuffix("", "", result.RexWindowID))
			return nil
		},
	}
	cmd.Flags().StringVar(&cwd, "cwd", "", "linked worktree path (defaults to the current directory)")
	cmd.Flags().BoolVar(&focus, "focus", false, "focus the Rex tab")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "print machine-readable output")
	return cmd
}
