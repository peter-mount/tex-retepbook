package report

import "github.com/spf13/cobra"

var (
	ReportFile string
)

func InitCommand(cmd *cobra.Command) error {
	flags := cmd.Flags()
	flags.StringVarP(&ReportFile, "output", "o", "", "Output directory to write the report to")
	return cobra.MarkFlagDirname(flags, "output")
}
