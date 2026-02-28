package logfile

import (
	"github.com/peter-mount/retep/go/util"
	"testing"
)

func TestLogFile_handleAlert(t *testing.T) {
	tests := []struct {
		name        string
		line        string
		wantType    string
		wantMessage string
	}{
		{
			name:        "Emergency stop",
			line:        `! Emergency stop.`,
			wantType:    "Fatal",
			wantMessage: "Emergency stop",
		},
		{
			name:        "Fatal",
			line:        `!  ==> Fatal error occurred, no output PDF file produced!`,
			wantType:    "Fatal",
			wantMessage: "no output PDF file produced!",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log := &LogFile{
				LogFileName: "dummy",
				LineBuffer:  util.NewLineBuffer(LogBufferSize),
			}

			log.handleAlert(tt.line, alertableLine)

			if log.alerts.IsEmpty() {
				t.Error("No alert captured")
			}

			for _, e := range log.alerts {
				if tt.wantType != e.alertType {
					t.Errorf("AlertType got %q expected %q", e.alertType, tt.wantType)
				}

				if tt.wantMessage != e.message {
					t.Errorf("Alert Message got %q expected %q", e.message, tt.wantMessage)
				}
			}
		})
	}
}

func TestLogFile_getAlerts(t *testing.T) {
	tests := []struct {
		name        string
		line        string
		wantType    string
		wantMessage string
	}{
		{
			name:        "Emergency stop",
			line:        `! Emergency stop.`,
			wantType:    "Fatal",
			wantMessage: "Emergency stop",
		},
		{
			name:        "Fatal",
			line:        `!  ==> Fatal error occurred, no output PDF file produced!`,
			wantType:    "Fatal",
			wantMessage: "no output PDF file produced!",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log := &LogFile{
				LogFileName: "dummy",
				LineBuffer:  util.NewLineBuffer(LogBufferSize),
			}

			log.handleAlert(tt.line, alertableLine)

			found := false
			log.getAlerts(func(s ...string) {
				found = true
				alertType, message := s[0], s[1]
				if tt.wantType != alertType {
					t.Errorf("AlertType got %q expected %q", alertType, tt.wantType)
				}

				if tt.wantMessage != message {
					t.Errorf("Alert Message got %q expected %q", message, tt.wantMessage)
				}
			})

			if !found {
				t.Error("No alert captured")
			}
		})
	}
}

func TestLogFile_matchAlert(t *testing.T) {
	tests := []struct {
		name          string
		line          string
		alertableType alertableType
		wantAlertType string
		wantMessage   string
	}{
		{
			// Issued when labels change between runs and an additional run is required
			// Have seen this where it was word wrapped
			name:          "labels",
			line:          `LaTeX Warning: Label(s) may have changed. Rerun to get cross-references right.`,
			alertableType: alertableWarning,
			wantAlertType: " LaTeX",
			wantMessage:   `LaTeX Warning: Label(s) may have changed. Rerun to get cross-references right.`,
		},
		{
			name:          "biber",
			line:          `Please (re)run Biber on the file: (biblatex)                retep (biblatex)                and rerun LaTeX afterwards`,
			alertableType: alertableWarning,
			wantAlertType: " LaTeX",
			wantMessage:   `Please (re)run Biber on the file: (biblatex)                retep (biblatex)                and rerun LaTeX afterwards`,
		},
		{
			name:          "file not found",
			line:          "! LaTeX Error: File `retepbook.cls' not found.",
			alertableType: alertableError,
			wantAlertType: "File",
			wantMessage:   "File `retepbook.cls' not found",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log := &LogFile{}

			log.handleAlert(tt.line, tt.alertableType)

			got := log.alerts.Get(0)
			if got == nil {
				t.Error("No match")
			} else {
				if got.alertType != tt.wantAlertType {
					t.Errorf("matchAlert() got type = %q, want %q", got.alertType, tt.wantAlertType)
				}
				if got.message != tt.wantMessage {
					t.Errorf("matchAlert() got message = %q, want %q", got.message, tt.wantMessage)
				}
			}
		})
	}
}
