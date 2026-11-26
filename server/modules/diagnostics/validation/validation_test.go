package validation

import (
	"strings"
	"testing"

	"financaspro/server/modules/diagnostics/types"
)

func TestClientReport(t *testing.T) {
	cases := []struct {
		name      string
		req       types.ClientReportRequest
		wantErr   bool
		wantLevel string
		checkMsg  func(t *testing.T, r *types.ClientReportRequest)
	}{
		{
			name:      "happy path",
			req:       types.ClientReportRequest{Message: "  boom  ", Level: "warning", Stack: "at foo"},
			wantLevel: "warning",
			checkMsg: func(t *testing.T, r *types.ClientReportRequest) {
				if r.Message != "boom" {
					t.Errorf("message=%q", r.Message)
				}
			},
		},
		{
			name:      "level default error",
			req:       types.ClientReportRequest{Message: "x"},
			wantLevel: "error",
		},
		{
			name:      "fatal ok",
			req:       types.ClientReportRequest{Message: "crash", Level: "fatal"},
			wantLevel: "fatal",
		},
		{
			name:    "sem mensagem",
			req:     types.ClientReportRequest{Message: "   "},
			wantErr: true,
		},
		{
			name:    "level invalido",
			req:     types.ClientReportRequest{Message: "x", Level: "info"},
			wantErr: true,
		},
		{
			name: "trunca message e stack",
			req: types.ClientReportRequest{
				Message: strings.Repeat("m", maxMessageLen+50),
				Stack:   strings.Repeat("s", maxStackLen+50),
				Level:   "error",
			},
			wantLevel: "error",
			checkMsg: func(t *testing.T, r *types.ClientReportRequest) {
				if len(r.Message) != maxMessageLen {
					t.Errorf("message len=%d, want %d", len(r.Message), maxMessageLen)
				}
				if len(r.Stack) != maxStackLen {
					t.Errorf("stack len=%d, want %d", len(r.Stack), maxStackLen)
				}
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := c.req
			err := ClientReport(&r)
			if (err != nil) != c.wantErr {
				t.Errorf("ClientReport() err=%v, wantErr=%v", err, c.wantErr)
			}
			if err != nil {
				return
			}
			if c.wantLevel != "" && r.Level != c.wantLevel {
				t.Errorf("level=%q, want %q", r.Level, c.wantLevel)
			}
			if c.checkMsg != nil {
				c.checkMsg(t, &r)
			}
		})
	}
}

func TestTruncateContext(t *testing.T) {
	small := []byte(`{"a":1}`)
	if got := TruncateContext(small); string(got) != string(small) {
		t.Errorf("pequeno nao deveria mudar: %s", got)
	}
	exact := make([]byte, maxContextLen)
	for i := range exact {
		exact[i] = 'x'
	}
	if got := TruncateContext(exact); len(got) != maxContextLen {
		t.Errorf("exato deveria manter, len=%d", len(got))
	}
	big := make([]byte, maxContextLen+1)
	for i := range big {
		big[i] = 'y'
	}
	if got := TruncateContext(big); string(got) != "{}" {
		t.Errorf("grande deveria virar {}, got %s", got)
	}
}
