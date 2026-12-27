package adif

import (
	"testing"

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
