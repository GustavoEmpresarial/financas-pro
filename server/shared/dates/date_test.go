package dates

import (
	"encoding/json"
	"testing"
	"time"
)

func TestParseDateAndNewDate(t *testing.T) {
	d, err := ParseDate("2026-03-15")
	if err != nil {
		t.Fatal(err)
	}
	if d.String() != "2026-03-15" || d.Year() != 2026 || d.Month() != 3 || d.Day() != 15 {
		t.Fatalf("%+v", d)
	}
	if d.IsZero() {
		t.Fatal("nao deveria ser zero")
	}
	if d.Time().Location() != time.UTC && d.Time().Hour() != 0 {
		// Parse usa UTC implícito do layout sem zona
	}

	n := NewDate(time.Date(2026, 7, 4, 15, 30, 0, 0, time.FixedZone("X", 3600)))
	if n.String() != "2026-07-04" {
		t.Fatalf("NewDate deveria descartar hora: %s", n)
	}

	if _, err := ParseDate("2026-02-30"); err == nil {
		t.Fatal("data inexistente deveria falhar")
	}
	if _, err := ParseDate("lixo"); err == nil {
		t.Fatal("formato invalido deveria falhar")
	}
}

func TestTodayAndTodayDate(t *testing.T) {
	want := time.Now().Format(Layout)
	if got := Today(); got != want {
		t.Fatalf("Today=%s want %s", got, want)
	}
	td := TodayDate()
	if td.String() != want {
		t.Fatalf("TodayDate=%s want %s", td, want)
	}
}

func TestDateAddMonths(t *testing.T) {
	d, _ := ParseDate("2026-01-31")
	got := d.AddMonths(1)
	if got.String() != "2026-02-28" {
		t.Fatalf("AddMonths=%s", got)
	}
	got = d.AddMonthsFixingDay(1, 31)
	if got.String() != "2026-02-28" {
		t.Fatalf("AddMonthsFixingDay=%s", got)
	}
	got = d.AddMonthsFixingDay(2, 31)
	if got.String() != "2026-03-31" {
		t.Fatalf("AddMonthsFixingDay 2=%s", got)
	}
}

func TestClampDay(t *testing.T) {
	ref := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		day  int
		want string
	}{
		{31, "2026-02-28"},
		{0, "2026-02-01"},
		{-5, "2026-02-01"},
		{15, "2026-02-15"},
		{28, "2026-02-28"},
	}
	for _, c := range cases {
		if got := ClampDay(ref, c.day); got != c.want {
			t.Errorf("ClampDay(feb,%d)=%s want %s", c.day, got, c.want)
		}
	}
	leap := time.Date(2028, 2, 1, 0, 0, 0, 0, time.UTC)
	if got := ClampDay(leap, 31); got != "2028-02-29" {
		t.Fatalf("bissexto=%s", got)
	}
}

func TestDateScan(t *testing.T) {
	var d Date

	if err := d.Scan(nil); err != nil || !d.IsZero() {
		t.Fatalf("nil: err=%v d=%v", err, d)
	}

	ts := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	if err := d.Scan(ts); err != nil || d.String() != "2026-05-01" {
		t.Fatalf("time: err=%v d=%s", err, d)
	}

	if err := d.Scan("2026-06-02"); err != nil || d.String() != "2026-06-02" {
		t.Fatalf("string: err=%v d=%s", err, d)
	}
	if err := d.Scan([]byte("2026-07-03")); err != nil || d.String() != "2026-07-03" {
		t.Fatalf("bytes: err=%v d=%s", err, d)
	}
	if err := d.Scan("bad"); err == nil {
		t.Fatal("string invalida deveria falhar")
	}
	if err := d.Scan(123); err == nil {
		t.Fatal("tipo desconhecido deveria falhar")
	}
}

func TestDateValue(t *testing.T) {
	var zero Date
	v, err := zero.Value()
	if err != nil || v != nil {
		t.Fatalf("zero: v=%v err=%v", v, err)
	}
	d, _ := ParseDate("2026-01-01")
	v, err = d.Value()
	if err != nil || v != "2026-01-01" {
		t.Fatalf("value=%v err=%v", v, err)
	}
}

func TestDateJSON(t *testing.T) {
	var zero Date
	b, err := json.Marshal(zero)
	if err != nil || string(b) != "null" {
		t.Fatalf("zero marshal=%s err=%v", b, err)
	}

	d, _ := ParseDate("2026-09-01")
	b, err = json.Marshal(d)
	if err != nil || string(b) != `"2026-09-01"` {
		t.Fatalf("marshal=%s err=%v", b, err)
	}

	cases := []struct {
		name    string
		in      string
		want    string
		wantErr bool
		zero    bool
	}{
		{"string", `"2026-09-01"`, "2026-09-01", false, false},
		{"null", `null`, "", false, true},
		{"string vazia", `""`, "", false, true},
		{"invalida", `"2026-02-30"`, "", true, false},
		{"numero", `1`, "", true, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var got Date
			err := json.Unmarshal([]byte(c.in), &got)
			if (err != nil) != c.wantErr {
				t.Fatalf("err=%v wantErr=%v", err, c.wantErr)
			}
			if c.wantErr {
				return
			}
			if c.zero {
				if !got.IsZero() {
					t.Fatalf("esperava zero, veio %s", got)
				}
				return
			}
			if got.String() != c.want {
				t.Fatalf("got=%s want=%s", got, c.want)
			}
		})
	}
}

func TestParse(t *testing.T) {
	tm, err := Parse("2026-01-02")
	if err != nil {
		t.Fatal(err)
	}
	if tm.Format(Layout) != "2026-01-02" {
		t.Fatalf("%v", tm)
	}
	if _, err := Parse("nope"); err == nil {
		t.Fatal("esperava erro")
	}
}
