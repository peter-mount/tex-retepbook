package distribution

import "github.com/spf13/cobra"

var (
	// Directory to contain compiled files
	distDir string
)

func InitCommand(cmd *cobra.Command) error {
	flags := cmd.Flags()
	flags.StringVarP(&distDir, "dist", "d", "", "Distribution directory to write stripped packages to.")
	return cobra.MarkFlagDirname(flags, "dist")
}
