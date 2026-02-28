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
	"strings"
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
		{
			// Usual case where we need to run another TeX pass again
			alertType:     " LaTeX",
			alertableType: alertableWarning,
			contains:      `LaTeX Warning: Label(s) may have changed`,
		},
		{
			// Biber or biblatex asks for a rerun
			alertType:     " LaTeX",
			alertableType: alertableWarning,
			contains:      "rerun LaTeX",
		},
		{
			alertType:     "Fatal",
			alertableType: alertableAny,
			regex:         alertFatalRegex,
			messageParam:  &pAlertFatalMsg,
		},
		{
			alertType:     "Fatal",
			alertableType: alertableAny,
			regex:         alertFatalRegex,
			messageParam:  &pAlertFatalMsg,
		},
		{
			alertType:     "Fatal",
			alertableType: alertableAny,
			regex:         alertEmergencyStopRegex,
			messageParam:  &pAlertEmergencyStop,
		},
		{
			alertType:     "File",
			alertableType: alertableError,
			regex: regex.New().
				Append("File [`']").
				Group(nil).Append(`.+`).End().
				Append("' not found").
				MustCompile(),
		},
		{
			alertType:     "File",
			alertableType: alertableAny,
			regex:         alertFileEndedRegex,
			messageParam:  &pAlertFileEnded,
		},
		{
			alertType:     "Macro",
			alertableType: alertableAny,
			regex:         alertMacroRegex,
			messageParam:  &pAlertMacroEnded,
		},
		{
			alertType:     "Missing",
			alertableType: alertableAny,
			regex:         alertMissingRegex,
		},
	}
)

type Alert struct {
	file      *File
	lineNo    string
	alertType string
	message   string
}

type alertable struct {
	alertType     string
	alertableType alertableType
	contains      string
	regex         *regexp.Regexp
	messageParam  *int
}

type alertableType uint8

func (a alertableType) Allows(b alertableType) bool {
	return a == 0 || (a&b) != 0
}

const (
	alertableWarning alertableType = 1 << iota
	alertableError
	alertableLine
	alertableAny = 0xff
)

func (log *LogFile) handleAlert(line string, alertableType alertableType) {
	var alert *Alert
	for _, e := range alerts {
		if e.alertableType.Allows(alertableType) {
			switch {
			case e.contains != "":
				if strings.Contains(line, e.contains) {
					alert = &Alert{
						file:      log.GetCurrentFile(),
						lineNo:    strconv.Itoa(log.GetLineNo()),
						alertType: e.alertType,
						message:   line,
					}
				}

			case e.regex != nil && e.messageParam != nil:
				if match := e.regex.FindStringSubmatch(line); match != nil {
					alert = &Alert{
						file:      log.GetCurrentFile(),
						lineNo:    strconv.Itoa(log.GetLineNo()),
						alertType: e.alertType,
						message:   match[*e.messageParam],
					}
				}

			case e.regex != nil:
				if match := e.regex.FindStringSubmatch(line); match != nil {
					alert = &Alert{
						file:      log.GetCurrentFile(),
						lineNo:    strconv.Itoa(log.GetLineNo()),
						alertType: e.alertType,
						message:   match[0],
					}
				}

			default:
				panic(log.Errorf("invalid alertable configuration"))
			}
		}
	}

	if alert != nil {
		log.alerts.Add(alert)
		if util.IsVerbose() {
			log.Printf("NewAlert: %s %q %s %s",
				alert.alertType,
				alert.message,
				alert.file.RelFileName(),
				alert.lineNo)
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
		log.handleAlert(line, alertableLine)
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
