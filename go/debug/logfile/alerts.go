package logfile

import (
	"context"
	"github.com/peter-mount/retep/go/debug/report"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/dataset"
	"github.com/peter-mount/retep/go/util/regex"
	"github.com/peter-mount/retep/go/util/task"
	"regexp"
	"sort"
	"strconv"
)

var (
	pAlertFatalMsg int

	alertFatalRegex = regex.New().
		//
		StartOfLine().
		Append(`!`).
		WhiteSpace().NotWhiteSpace().WhiteSpace().
		Append("Fatal error occurred,").
		WhiteSpace().
		Group(&pAlertFatalMsg).Append(`.+`).End().
		Append(`!?`).
		WhiteSpace().
		EndOfLine().
		MustCompile()

	pAlertEmergencyStop     int
	alertEmergencyStopRegex = regex.New().
		//
		StartOfLine().
		Append(`!`).
		WhiteSpace().
		Group(&pAlertEmergencyStop).Append(`Emergency stop`).End().
		Append(`\.?`).
		WhiteSpace().
		EndOfLine().
		MustCompile()

	pAlertFileEnded     int
	alertFileEndedRegex = regex.New().
		//
		Group(&pAlertFileEnded).
		OneOf(nil,
			`The file`,
			`Paragraph ended`,
		).
		Append(`.+`).
		Append(`\.?`).
		End().
		MustCompile()

	pAlertMacroEnded int
	alertMacroRegex  = regex.New().
		//
		Append(`!?`).
		WhiteSpace().
		Group(&pAlertMacroEnded).
		Append(`.*`).
		OneOf(nil,
			`Argument of`,
			`Illegal parameter number in definition`,
			`meant to type ## instead of #`,
			` doesn't match its definition`,
			`all text was ignored after`,
		).
		Append(`.*`).
		Append(`\.?`).
		End().
		MustCompile()

	pAlertMissingEnded int
	alertMissingRegex  = regex.New().
		//
		Append(`!?`).
		WhiteSpace().
		Group(&pAlertMissingEnded).
		OneOf(nil,
			`Missing`,
		).
		Append(`.*`).
		OneOf(nil,
			`inserted`,
			`nullfont`,
		).
		Append(`[!\.]?`).
		End().
		MustCompile()

	alerts = []alertable{
		{"Fatal", alertFatalRegex, &pAlertFatalMsg},
		{"Fatal", alertEmergencyStopRegex, &pAlertEmergencyStop},
		{"File", alertFileEndedRegex, &pAlertFileEnded},
		{"Macro", alertMacroRegex, &pAlertMacroEnded},
		{"Missing", alertMissingRegex, &pAlertMissingEnded},
	}
)

type Alert struct {
	file      *File
	lineNo    string
	alertType string
	message   string
}

type alertable struct {
	alertType    string
	regex        *regexp.Regexp
	messageParam *int
}

func (log *LogFile) handleAlert(line string) {
	for _, e := range alerts {
		if match := e.regex.FindStringSubmatch(line); match != nil {
			a := &Alert{
				file:      log.GetCurrentFile(),
				lineNo:    strconv.Itoa(log.GetLineNo()),
				alertType: e.alertType,
				message:   match[*e.messageParam],
			}
			log.alerts.Add(a)
			if util.IsVerbose() {
				log.Printf("NewAlert: %s %q %s %s",
					a.alertType,
					a.message,
					a.file.RelFileName(),
					a.lineNo)
			}
		}
	}
}

func (log *LogFile) getAlerts(consumer dataset.DataRowConsumer) {
	var s [][]string
	for _, e := range log.alerts {
		s = append(s, []string{e.alertType, e.message, e.file.RelFileName(), e.lineNo})
	}

	sort.SliceStable(s, util.SortSliceInsensitive(s, 0, 3))

	for _, e := range s {
		consumer(e...)
	}
}

func Alerts(a task.Task) task.Task {
	return func(ctx context.Context) error {
		state := state2.GetState(ctx)
		line := state.RawLine

		log := GetLogFile(ctx)
		log.handleAlert(line)
		return a.Do(ctx)
	}
}

func (log *LogFile) handleAlerts(ctx context.Context) {
	report.GetReport(ctx).
		Group("errors").
		AddDataSet().
		FullWidth().
		Template("stringMultiRow").
		Class("alerts").
		Title("Alerts").
		Header("Type").
		Header("Message").
		Header("File").
		Header("Log Line").
		GroupBy("Type", "Message").
		Blank("Type").
		Blank("Message").
		Merge("Log Line", ", ", "File").
		Style("Type").CellWidth(5).End().
		Style("File").CellWidth(25).End().
		Style("Log Line").CellWidth(8).AlignRight().End().
		Consume(log.getAlerts).
		Build().
		End()

}
