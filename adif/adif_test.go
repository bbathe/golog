package adif

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bbathe/golog/config"
	"github.com/bbathe/golog/models/qso"
)

func TestQSOFromADIFRecordDataTypes(t *testing.T) {
	want := qso.QSO{
		StationCallsign: "TEST1", Call: "TEST2", Band: "20m", Mode: "CW",
		Date: "2024-02-29", Time: "12:34", RSTRcvd: "559", RSTSent: "599",
	}
	for _, record := range []string{
		"<station_callsign:5>TEST1<call:5>TEST2<band:3>20M<mode:2>CW" +
			"<qso_date:8>20240229<time_on:6>123456<rst_rcvd:3>559<rst_sent:3>599<eor>",
		"<station_callsign:5:S>TEST1<CALL:5:s>TEST2<band:3:E>20M<mode:2:E>CW" +
			"<qso_date:8:D>20240229<time_on:6:T>123456<rst_rcvd:3:S>559<rst_sent:3:S>599<eor>",
	} {
		got, err := QSOFromADIFRecord(record)
		if err != nil {
			t.Fatal(err)
		}
		if *got != want {
			t.Errorf("parsing %q: got %+v, want %+v", record, *got, want)
		}
	}
}

func TestQSOFromADIFRecordFreqWithoutBand(t *testing.T) {
	prev := config.Bands
	config.Bands = []config.Band{{Band: "20m", FreqLow: 14000, FreqHigh: 14350}}
	t.Cleanup(func() { config.Bands = prev })

	got, err := QSOFromADIFRecord(
		"<call:5>TEST2<freq:6>14.074<mode:3>FT8<qso_date:8>20240229<time_on:4>1234<eor>",
	)
	if err != nil {
		t.Fatal(err)
	}
	if got.Band != "20m" {
		t.Errorf("band from FREQ: got %q, want %q", got.Band, "20m")
	}
}

func TestQSOFromADIFRecordBandWinsOverFreq(t *testing.T) {
	prev := config.Bands
	config.Bands = []config.Band{
		{Band: "20m", FreqLow: 14000, FreqHigh: 14350},
		{Band: "40m", FreqLow: 7000, FreqHigh: 7300},
	}
	t.Cleanup(func() { config.Bands = prev })

	got, err := QSOFromADIFRecord(
		"<call:5>TEST2<band:3>40m<freq:6>14.074<mode:2>CW<qso_date:8>20240229<time_on:4>1234<eor>",
	)
	if err != nil {
		t.Fatal(err)
	}
	if got.Band != "40m" {
		t.Errorf("BAND should be kept when FREQ is also present: got %q, want %q", got.Band, "40m")
	}
}

func TestQSOFromADIFRecordSpacedSubmode(t *testing.T) {
	got, err := QSOFromADIFRecord(
		"<call:5>TEST2<band:3>20m<mode:3>JT9<submode:9>JT9E FAST" +
			"<comment:11>hello world<qso_date:8>20240229<time_on:4>1234<eor>",
	)
	if err != nil {
		t.Fatal(err)
	}
	if got.Mode != "JT9E FAST" {
		t.Errorf("spaced submode: got %q, want %q", got.Mode, "JT9E FAST")
	}
	if got.Call != "TEST2" {
		t.Errorf("call after spaced comment: got %q, want %q", got.Call, "TEST2")
	}
}

func TestReadFromFilePreservesSpaces(t *testing.T) {
	prevCall := config.Station.Callsign
	config.Station.Callsign = "TEST1"
	t.Cleanup(func() { config.Station.Callsign = prevCall })

	dir := t.TempDir()
	fname := filepath.Join(dir, "spaced.adi")
	content := "generated test <adif_ver:5>3.1.8<eoh>\n" +
		"<call:5>TEST2<band:3>20m<mode:3>JT9<submode:9>JT9E FAST" +
		"<comment:11>hello world<qso_date:8>20240229<time_on:4>1234<eor>\n"
	if err := os.WriteFile(fname, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	qsos, err := ReadFromFile(fname, qso.NotSent, qso.NotSent, qso.NotSent)
	if err != nil {
		t.Fatal(err)
	}
	if len(qsos) != 1 {
		t.Fatalf("got %d QSOs, want 1", len(qsos))
	}
	if qsos[0].Mode != "JT9E FAST" {
		t.Errorf("mode: got %q, want %q", qsos[0].Mode, "JT9E FAST")
	}
	if qsos[0].Call != "TEST2" || qsos[0].Band != "20m" {
		t.Errorf("got call %q band %q", qsos[0].Call, qsos[0].Band)
	}
	if qsos[0].StationCallsign != "TEST1" {
		t.Errorf("station callsign: got %q, want %q", qsos[0].StationCallsign, "TEST1")
	}
}

func TestWriteToFileADIFVer(t *testing.T) {
	prevModes := config.Modes
	config.Modes = []config.Mode{{Mode: "CW"}}
	t.Cleanup(func() { config.Modes = prevModes })

	dir := t.TempDir()
	fname := filepath.Join(dir, "export.adi")
	err := WriteToFile([]qso.QSO{{
		StationCallsign: "TEST1",
		Call:            "TEST2",
		Band:            "20m",
		Mode:            "CW",
		Date:            "2024-02-29",
		Time:            "12:34",
	}}, fname)
	if err != nil {
		t.Fatal(err)
	}

	bs, err := os.ReadFile(fname)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(bs), "<adif_ver:5>3.1.8<eoh>\n") {
		t.Errorf("header: got %q", string(bs))
	}
}
