package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/Ameen-Sha-Cheerangan/GitDir/internal/git"
	"github.com/Ameen-Sha-Cheerangan/GitDir/internal/repourl"
	"github.com/Ameen-Sha-Cheerangan/GitDir/internal/version"
	"github.com/spf13/cobra"
)

// Basic ANSI Colors (0 dependencies)
const (
	colorReset  = "\033[0m"
	colorCyan   = "\033[36m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
)

var (
	destDir string
	force   bool
	quiet   bool
)

var rootCmd = &cobra.Command{
	Use:   "gitdir <url>...",
	Short: "Download specific directories or files from Git repositories",
	Long: `gitdir is a CLI tool that lets you download individual directories
and files from GitHub, GitLab and Bitbucket repositories without
cloning the entire repo.

Under the hood it uses Git's sparse-checkout to fetch only the
files you need — fast, efficient, and bandwidth-friendly.`,
	Example: `  gitdir https://github.com/owner/repo/tree/main/docs
  gitdir https://github.com/owner/repo/blob/main/config.yml -o my-config.yml
  gitdir https://github.com/owner/repo/tree/main/a https://github.com/owner/repo/tree/main/b -o out`,
	Args:          cobra.MinimumNArgs(1),
	Version:       version.String(),
	SilenceErrors: true, // Execute prints them
	SilenceUsage:  true,
	RunE: func(cmd *cobra.Command, args []string) error {
		repos := make([]*repourl.Repo, len(args))
		for i, arg := range args {
			repo, err := repourl.Parse(arg)
			if err != nil {
				return fmt.Errorf("invalid URL '%s': %w", arg, err)
			}
			repos[i] = repo
		}

		if !quiet {
			for _, repo := range repos {
				target := "entire repository"
				if len(repo.RefPath) > 0 {
					target = strings.Join(repo.RefPath, "/")
				}
				fmt.Printf("%s '%s' %s %s...\n",
					paint(os.Stdout, colorCyan, "Downloading"),
					paint(os.Stdout, colorYellow, target),
					paint(os.Stdout, colorCyan, "from"),
					paint(os.Stdout, colorGreen, repo.FullName))
			}
		}

		err := git.Download(cmd.Context(), repos, git.Options{
			Output:   destDir,
			Force:    force,
			Progress: !quiet && isTerminal(os.Stderr),
			Stderr:   os.Stderr,
		})
		if err != nil {
			return err
		}
		if !quiet {
			fmt.Println(paint(os.Stdout, colorGreen, "Done."))
		}
		return nil
	},
}

// Execute runs the CLI and exits with status 1 on failure.
func Execute() {
	// Cancelling the context, rather than dying on the signal, lets the
	// temporary directory be cleaned up.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := rootCmd.ExecuteContext(ctx)
	interrupted := ctx.Err() != nil
	stop()

	if err != nil {
		if interrupted {
			fmt.Fprintln(os.Stderr, paint(os.Stderr, colorYellow, "Interrupted."))
			os.Exit(130)
		}
		fmt.Fprintln(os.Stderr, paint(os.Stderr, colorYellow, fmt.Sprintf("Error: %v", err)))
		os.Exit(1)
	}
}

// paint colors s if f is a terminal and the user has not opted out.
func paint(f *os.File, color, s string) string {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" || !isTerminal(f) {
		return s
	}
	return color + s + colorReset
}

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func init() {
	rootCmd.Flags().StringVarP(&destDir, "output", "o", "", "output path; with several URLs, the directory to put them in\n(default: the name of the directory or file being downloaded)")
	rootCmd.Flags().BoolVarP(&force, "force", "f", false, "write into an existing destination, overwriting files with the same name")
	rootCmd.Flags().BoolVarP(&quiet, "quiet", "q", false, "only print errors")
}
