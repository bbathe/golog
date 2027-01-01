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

func withExportLookups(t *testing.T) {
	t.Helper()

	prevModes := config.Modes
	prevBands := config.Bands
	config.Modes = []config.Mode{
		{Mode: "CW"},
		{Mode: "FT8"},
		{Mode: "MFSK", Submode: "FT4"},
		{Mode: "SSB"},
		{Mode: "SSB", Submode: "USB"},
		{Mode: "SSB", Submode: "LSB"},
	}
	config.Bands = []config.Band{
		{Band: "40m", FreqLow: 7000, FreqHigh: 7300},
		{Band: "20m", FreqLow: 14000, FreqHigh: 14350},
	}
	t.Cleanup(func() {
		config.Modes = prevModes
		config.Bands = prevBands
	})
}

func TestQSOToADIFRecordFields(t *testing.T) {
	withExportLookups(t)

	got, err := QSOToADIFRecord(qso.QSO{
		StationCallsign: "TEST1",
		Call:            "TEST2",
		Band:            "20m",
		Mode:            "CW",
		Date:            "2024-02-29",
		Time:            "12:34",
		RSTRcvd:         "559",
		RSTSent:         "599",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := "<station_callsign:5>TEST1<call:5>TEST2<band:3>20m<mode:2>CW" +
		"<qso_date:8>20240229<time_on:4>1234<rst_rcvd:3>559<rst_sent:3>599<eor>\n"
	if got != want {
		t.Errorf("CW record: got %q, want %q", got, want)
	}

	got, err = QSOToADIFRecord(qso.QSO{
		StationCallsign: "TEST1",
		Call:            "TEST2",
		Band:            "20m",
		Mode:            "CW",
		Date:            "2024-02-29",
		Time:            "12:34",
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "rst_rcvd") || strings.Contains(got, "rst_sent") {
		t.Errorf("empty RST should be omitted: %q", got)
	}

	got, err = QSOToADIFRecord(qso.QSO{
		StationCallsign: "TEST1",
		Call:            "TEST2",
		Band:            "20m",
		Mode:            "FT4",
		Date:            "2024-02-29",
		Time:            "12:34",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "<mode:4>MFSK<submode:3>FT4") {
		t.Errorf("FT4 export: got %q", got)
	}

	got, err = QSOToADIFRecord(qso.QSO{
		StationCallsign: "TEST1",
		Call:            "TEST2",
		Band:            "20m",
		Mode:            "SSB",
		Date:            "2024-02-29",
		Time:            "12:34",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "<mode:3>SSB<submode:3>USB") {
		t.Errorf("20m SSB export: got %q", got)
	}

	got, err = QSOToADIFRecord(qso.QSO{
		StationCallsign: "TEST1",
		Call:            "TEST2",
		Band:            "40m",
		Mode:            "SSB",
		Date:            "2024-02-29",
		Time:            "12:34",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "<mode:3>SSB<submode:3>LSB") {
		t.Errorf("40m SSB export: got %q", got)
	}

	_, err = QSOToADIFRecord(qso.QSO{
		StationCallsign: "TEST1",
		Call:            "TEST2",
		Band:            "20m",
		Mode:            "CW",
		Date:            "not-a-date",
		Time:            "12:34",
	})
	if err == nil {
		t.Fatal("invalid date should fail")
	}
}

func TestWriteThenReadRoundTrip(t *testing.T) {
	withExportLookups(t)

	prevCall := config.Station.Callsign
	config.Station.Callsign = "TEST1"
	t.Cleanup(func() { config.Station.Callsign = prevCall })

	want := qso.QSO{
		StationCallsign: "TEST1",
		Call:            "TEST2",
		Band:            "20m",
		Mode:            "FT4",
		Date:            "2024-02-29",
		Time:            "12:34",
		RSTRcvd:         "559",
		RSTSent:         "599",
	}

	dir := t.TempDir()
	fname := filepath.Join(dir, "roundtrip.adi")
	if err := WriteToFile([]qso.QSO{want}, fname); err != nil {
		t.Fatal(err)
	}

	qsos, err := ReadFromFile(fname, qso.NotSent, qso.Sent, qso.NotSent)
	if err != nil {
		t.Fatal(err)
	}
	if len(qsos) != 1 {
		t.Fatalf("got %d QSOs, want 1", len(qsos))
	}
	got := qsos[0]
	if got.StationCallsign != want.StationCallsign || got.Call != want.Call ||
		got.Band != want.Band || got.Mode != want.Mode || got.Date != want.Date ||
		got.Time != want.Time || got.RSTRcvd != want.RSTRcvd || got.RSTSent != want.RSTSent {
		t.Errorf("round trip: got %+v, want %+v", got, want)
	}
	if got.QSLLotw != qso.NotSent || got.QSLQrz != qso.Sent || got.QSLClublog != qso.NotSent {
		t.Errorf("QSL flags: lotw=%v qrz=%v clublog=%v", got.QSLLotw, got.QSLQrz, got.QSLClublog)
	}
}

func TestReadFromFileRecords(t *testing.T) {
	prevCall := config.Station.Callsign
	config.Station.Callsign = "TEST1"
	t.Cleanup(func() { config.Station.Callsign = prevCall })

	dir := t.TempDir()
	fname := filepath.Join(dir, "records.adi")
	content := "<call:5>TEST2<band:3>20m<mode:2>CW<qso_date:8>20240229<time_on:4>1234<EOR>\r\n" +
		"<call:5>BADCL<mode:2>CW<qso_date:8>20240229<time_on:4>1245<eor>\r\n" +
		"<call:5>TEST3<band:3>40m<mode:2>CW<qso_date:8>20240229<time_on:4>1301<eor>\r\n"
	if err := os.WriteFile(fname, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	qsos, err := ReadFromFile(fname, qso.Sent, qso.Sent, qso.Sent)
	if err != nil {
		t.Fatal(err)
	}
	if len(qsos) != 2 {
		t.Fatalf("got %d QSOs, want 2", len(qsos))
	}
	if qsos[0].Call != "TEST2" || qsos[0].Band != "20m" || qsos[0].Time != "12:34" {
		t.Errorf("first QSO: %+v", qsos[0])
	}
	if qsos[1].Call != "TEST3" || qsos[1].Band != "40m" || qsos[1].Time != "13:01" {
		t.Errorf("second QSO: %+v", qsos[1])
	}
	if qsos[0].StationCallsign != "TEST1" || qsos[1].StationCallsign != "TEST1" {
		t.Errorf("station callsign default: %q %q", qsos[0].StationCallsign, qsos[1].StationCallsign)
	}
}

func TestQSOFromADIFRecordTimes(t *testing.T) {
	got, err := QSOFromADIFRecord(
		"<call:5>TEST2<band:3>20m<mode:2>CW<qso_date:8>20240229<time_on:4>1234<eor>",
	)
	if err != nil {
		t.Fatal(err)
	}
	if got.Time != "12:34" {
		t.Errorf("HHMM time: got %q, want %q", got.Time, "12:34")
	}

	got, err = QSOFromADIFRecord(
		"<call:5>TEST2<band:3>20m<mode:3>FT8<qso_date:8>20240229" +
			"<time_on:6>000000<time_off:6>123456<eor>",
	)
	if err != nil {
		t.Fatal(err)
	}
	if got.Time != "12:34" {
		t.Errorf("FT8 zero TIME_ON: got %q, want %q", got.Time, "12:34")
	}

	got, err = QSOFromADIFRecord(
		"<call:5>TEST2<band:3>20m<mode:3>FT4<qso_date:8>20240229" +
			"<time_on:6>000000<time_off:4>1301<eor>",
	)
	if err != nil {
		t.Fatal(err)
	}
	if got.Time != "13:01" {
		t.Errorf("FT4 zero TIME_ON: got %q, want %q", got.Time, "13:01")
	}

	got, err = QSOFromADIFRecord(
		"<call:5>TEST2<band:3>20m<mode:2>CW<qso_date:8>20240229" +
			"<time_on:4>0000<time_off:4>1234<eor>",
	)
	if err != nil {
		t.Fatal(err)
	}
	if got.Time != "00:00" {
		t.Errorf("CW midnight TIME_ON should stay: got %q, want %q", got.Time, "00:00")
	}
}

func TestQSOFromADIFRecordWithHeaderPrefix(t *testing.T) {
	got, err := QSOFromADIFRecord(
		"generated test <adif_ver:5>3.1.8<eoh>\n" +
			"<call:5>TEST2<band:3>20m<mode:2>CW<qso_date:8>20240229<time_on:4>1234<eor>",
	)
	if err != nil {
		t.Fatal(err)
	}
	if got.Call != "TEST2" || got.Band != "20m" || got.Mode != "CW" ||
		got.Date != "2024-02-29" || got.Time != "12:34" {
		t.Errorf("header prefix: got %+v", got)
	}
}
