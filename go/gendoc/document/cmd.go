package document

import "github.com/spf13/cobra"

var (
	// directory containing index and generated files
	buildDir string
)

func InitCommand(cmd *cobra.Command) error {
	flags := cmd.Flags()
	flags.StringVarP(&buildDir, "output", "o", "", "Directory to write documentation to.")
	err := cobra.MarkFlagRequired(flags, "output")
	if err == nil {
		err = cobra.MarkFlagDirname(flags, "output")
	}
	return err
}
