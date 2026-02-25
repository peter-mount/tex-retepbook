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

			log.handleAlert(tt.line)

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

			log.handleAlert(tt.line)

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
