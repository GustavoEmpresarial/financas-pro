package logger

import (
	"log/slog"
	"testing"
)

func TestNew(t *testing.T) {
	cases := []struct {
		level string
		want  slog.Level
	}{
		{"debug", slog.LevelDebug},
		{"warn", slog.LevelWarn},
		{"error", slog.LevelError},
		{"info", slog.LevelInfo},
		{"", slog.LevelInfo},
		{"whatever", slog.LevelInfo},
	}
	for _, c := range cases {
		t.Run(c.level, func(t *testing.T) {
			log := New(c.level)
			if log == nil {
				t.Fatal("nil logger")
			}
			if !log.Enabled(nil, c.want) {
				t.Fatalf("nivel %v nao habilitado para input %q", c.want, c.level)
			}
			// Nivel imediatamente acima nao deve estar habilitado (exceto error, que e o max util).
			if c.want < slog.LevelError {
				above := c.want + 4
				if above > slog.LevelError {
					above = slog.LevelError + 4
				}
				if c.want == slog.LevelInfo && log.Enabled(nil, slog.LevelDebug) {
					t.Fatal("info nao deveria habilitar debug")
				}
			}
		})
	}
}
