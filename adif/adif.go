package adif

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/bbathe/golog/config"
	"github.com/bbathe/golog/models/qso"
)

func formatTime(ts string) (string, error) {
	var err error
	var t time.Time

	if len(ts) > 4 {
		t, err = time.Parse("150405", ts)
		if err != nil {
			log.Printf("%+v", err)
			return "", err
		}
	} else {
		t, err = time.Parse("1504", ts)
		if err != nil {
			log.Printf("%+v", err)
			return "", err
		}
	}

	// we don't keep seconds
	return t.Format("15:04"), nil
}

// parseSpecifier returns the field name and data length from an ADI data specifier.
// Tags such as eoh and eor are not data specifiers.
func parseSpecifier(spec string) (string, int, bool) {
	parts := strings.Split(spec, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return "", 0, false
	}

	n, err := strconv.Atoi(parts[1])
	if err != nil || n < 0 {
		return "", 0, false
	}

	return strings.ToLower(parts[0]), n, true
}

// eachADIFField walks ADI data specifiers using the declared length so field
// values may contain spaces or '<'. It stops at <eor>.
func eachADIFField(record string, fn func(name, value string)) {
	i := 0
	for i < len(record) {
		lt := strings.IndexByte(record[i:], '<')
		if lt < 0 {
			return
		}
		i += lt + 1

		gt := strings.IndexByte(record[i:], '>')
		if gt < 0 {
			return
		}
		spec := record[i : i+gt]
		i += gt + 1

		if strings.EqualFold(spec, "eor") {
			return
		}

		name, n, ok := parseSpecifier(spec)
		if !ok {
			continue
		}
		if i+n > len(record) {
			return
		}

		fn(name, record[i:i+n])
		i += n
	}
}

// bandFromFreq maps an ADIF FREQ value in megahertz to a band name.
func bandFromFreq(freq string) string {
	mhz, err := strconv.ParseFloat(strings.TrimSpace(freq), 64)
	if err != nil {
		log.Printf("%+v", err)
		return ""
	}

	return config.LookupBand(int(math.Round(mhz * 1000)))
}

func QSOFromADIFRecord(record string) (*qso.QSO, error) {
	var err error
	var qso qso.QSO
	var timeOn, timeOff, freq string
	submode := ""

	eachADIFField(record, func(name, value string) {
		switch name {
		case "station_callsign":
			qso.StationCallsign = strings.ToUpper(value)
		case "band":
			qso.Band = strings.ToLower(value)
		case "freq":
			freq = value
		case "call":
			qso.Call = strings.ToUpper(value)
		case "mode":
			qso.Mode = strings.ToUpper(value)
		case "submode":
			submode = strings.ToUpper(value)
		case "qso_date":
			t, err := time.Parse("20060102", value)
			if err != nil {
				log.Printf("%+v", err)
				return
			}
			qso.Date = t.Format("2006-01-02")
		case "time_on":
			timeOn, err = formatTime(value)
			if err != nil {
				log.Printf("%+v", err)
			}
		case "time_off":
			timeOff, err = formatTime(value)
			if err != nil {
				log.Printf("%+v", err)
			}
		case "rst_rcvd":
			qso.RSTRcvd = strings.ToUpper(value)
		case "rst_sent":
			qso.RSTSent = strings.ToUpper(value)
		}
	})

	applyADIFFixups(&qso, submode, freq, timeOn, timeOff)

	return &qso, nil
}

// applyADIFFixups fills band, mode, and time after the ADIF fields are read.
func applyADIFFixups(q *qso.QSO, submode, freq, timeOn, timeOff string) {
	// ADIF allows BAND, FREQ, or both. Keep BAND when it is present.
	if q.Band == "" && freq != "" {
		q.Band = bandFromFreq(freq)
	}

	// fixup mode/submode
	q.Mode = config.LookupMode(q.Mode, submode)

	// figure out qso time
	// jtdx will sometimes generate zero time_on
	q.Time = timeOn
	if q.Mode == "FT8" || q.Mode == "FT4" {
		if timeOn == "00:00" && timeOff != "" {
			q.Time = timeOff
		}
	}
}

// recordsFromADI returns complete ADI records, skipping an optional header.
// Record boundaries follow field lengths so a value may contain <eor>.
func recordsFromADI(content string) []string {
	lower := strings.ToLower(content)
	if i := strings.Index(lower, "<eoh>"); i >= 0 {
		content = content[i+len("<eoh>"):]
	}

	var records []string
	start := 0
	i := 0
	for i < len(content) {
		lt := strings.IndexByte(content[i:], '<')
		if lt < 0 {
			break
		}
		i += lt + 1

		gt := strings.IndexByte(content[i:], '>')
		if gt < 0 {
			break
		}
		spec := content[i : i+gt]
		i += gt + 1

		if strings.EqualFold(spec, "eor") {
			records = append(records, content[start:i])
			start = i
			continue
		}

		_, n, ok := parseSpecifier(spec)
		if !ok {
			continue
		}
		if i+n > len(content) {
			break
		}
		i += n
	}

	return records
}

// ReadFromFile reads QSOs from the ADIF file fname
func ReadFromFile(fname string, qsllotw, qslqrz, qslclublog qso.QSLSent) ([]qso.QSO, error) {
	loadedAt := time.Now().Unix()

	bs, err := os.ReadFile(fname)
	if err != nil {
		log.Printf("%+v", err)
		return nil, err
	}

	qsos := make([]qso.QSO, 0, 128)
	for _, record := range recordsFromADI(string(bs)) {
		qso, err := QSOFromADIFRecord(record)
		if err != nil {
			log.Println(record)
			log.Printf("%+v", err)
			continue
		}

		// override/default some fields
		qso.LoadedAt = loadedAt
		qso.QSLLotw = qsllotw
		qso.QSLQrz = qslqrz
		qso.QSLClublog = qslclublog
		if qso.StationCallsign == "" {
			qso.StationCallsign = config.Station.Callsign
		}

		// make sure all is good
		err = qso.Validate(false)
		if err != nil {
			log.Println(record)
			log.Printf("%+v", err)
		} else {
			qsos = append(qsos, *qso)
		}
	}

	return qsos, nil
}

// QSOToADIFRecord returns the adif record from the qso
func QSOToADIFRecord(qso qso.QSO) (string, error) {
	// format date
	t, err := time.Parse("2006-01-02", qso.Date)
	if err != nil {
		log.Printf("%+v", err)
		return "", err
	}
	qsodate := t.Format("20060102")

	// format time
	t, err = time.Parse("15:04", qso.Time)
	if err != nil {
		log.Printf("%+v", err)
		return "", err
	}
	qsotime := t.Format("1504")

	// handle optional fields
	var rstrcvd string
	if qso.RSTRcvd != "" {
		rstrcvd = fmt.Sprintf("<rst_rcvd:%d>%s", len(qso.RSTRcvd), qso.RSTRcvd)
	}

	var rstsent string
	if qso.RSTSent != "" {
		rstsent = fmt.Sprintf("<rst_sent:%d>%s", len(qso.RSTSent), qso.RSTSent)
	}

	var submode string
	mode, s := config.LookupModeSubmode(qso.Band, qso.Mode)
	if s != "" {
		submode = fmt.Sprintf("<submode:%d>%s", len(s), s)
	}

	return fmt.Sprintf(
		"<station_callsign:%d>%s<call:%d>%s<band:%d>%s<mode:%d>%s%s<qso_date:%d>%s<time_on:%d>%s%s%s<eor>\n",
		len(qso.StationCallsign),
		qso.StationCallsign,
		len(qso.Call),
		qso.Call,
		len(qso.Band),
		qso.Band,
		len(mode),
		mode,
		submode,
		len(qsodate),
		qsodate,
		len(qsotime),
		qsotime,
		rstrcvd,
		rstsent,
	), nil
}

// WriteToFile creates an ADIF file with all qsos
func WriteToFile(qsos []qso.QSO, fname string) (err error) {
	// create file
	f, err := os.Create(fname)
	if err != nil {
		log.Printf("%+v", err)
		return err
	}
	defer func() {
		if cerr := f.Close(); cerr != nil {
			log.Printf("%+v", cerr)
			if err == nil {
				err = cerr
			}
		}
	}()
	w := bufio.NewWriter(f)

	// minimal header
	_, err = w.WriteString("<adif_ver:5>3.1.8<eoh>\n")
	if err != nil {
		log.Printf("%+v", err)
		return err
	}

	// adif records
	for _, qso := range qsos {
		// qso to adif record
		var s string
		s, err = QSOToADIFRecord(qso)
		if err != nil {
			log.Printf("%+v", err)
			return err
		}

		// write record
		_, err = w.WriteString(s)
		if err != nil {
			log.Printf("%+v", err)
			return err
		}
	}

	err = w.Flush()
	if err != nil {
		log.Printf("%+v", err)
		return err
	}

	return nil
}
