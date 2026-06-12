package logger

import (
	"testing"

	"github.com/rs/zerolog"
)

func TestNewValidLevels(t *testing.T) {
	tests := []struct {
		level string
		want  zerolog.Level
	}{
		{"debug", zerolog.DebugLevel},
		{"info", zerolog.InfoLevel},
		{"warn", zerolog.WarnLevel},
		{"error", zerolog.ErrorLevel},
	}

	for _, tt := range tests {
		t.Run(tt.level, func(t *testing.T) {
			log := New(tt.level)
			if log.GetLevel() != tt.want {
				t.Errorf("expected level %v, got %v", tt.want, log.GetLevel())
			}
		})
	}
}

func TestNewInvalidLevel(t *testing.T) {
	log := New("invalid")
	if log.GetLevel() != zerolog.InfoLevel {
		t.Errorf("expected InfoLevel fallback, got %v", log.GetLevel())
	}
}

func TestNewEmptyLevel(t *testing.T) {
	log := New("")
	if log.GetLevel() != zerolog.NoLevel {
		t.Errorf("expected NoLevel, got %v", log.GetLevel())
	}
}

func TestNewReturnsLogger(t *testing.T) {
	log := New("info")
	if log.GetLevel() != zerolog.InfoLevel {
		t.Fatal("expected a valid logger")
	}
}
