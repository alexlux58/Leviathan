package marketdata

import (
	"os"
	"strings"
	"testing"
)

func TestMalformedEventsFailClosed(t *testing.T) {
	data, err := os.ReadFile("../../testdata/synthetic-v1.csv")
	if err != nil {
		t.Fatal(err)
	}
	if e, _, err := Parse(data, "AAPL"); err != nil || len(e) != 240 {
		t.Fatal("fixture invalid", err)
	}
	first := strings.Split(string(data), "\n")
	valid := strings.Join(first[:4], "\n") + "\n"
	for _, bad := range []string{"bad\n", strings.Replace(valid, "2,", "3,", 1), strings.Replace(valid, "2026-01-05T14:31:00Z", "2026-01-05T14:30:00Z", 1), strings.Replace(valid, first[1], "1,2026-01-05T14:30:00Z,AAPL,-1", 1), valid + "broken,row\n"} {
		if _, _, err := Parse([]byte(bad), "AAPL"); err == nil {
			t.Fatalf("accepted corrupt stream %s", bad)
		}
	}
}
func FuzzParse(f *testing.F) {
	data, _ := os.ReadFile("../../testdata/synthetic-v1.csv")
	f.Add(data)
	f.Add([]byte("sequence,timestamp,symbol,price_cents\n"))
	f.Fuzz(func(t *testing.T, data []byte) { _, _, _ = Parse(data, "AAPL") })
}
