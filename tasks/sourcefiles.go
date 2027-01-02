package tasks

import (
	"errors"
	"io"
	"log"
	"os"
	"strings"
	"sync"

	"github.com/bbathe/golog/adif"
	"github.com/bbathe/golog/config"
	"github.com/bbathe/golog/models/qso"
)

var muxSourceFiles sync.Mutex

// SourceFiles is the task that aggregates all changes from the adifs being monitored and inserts them into the qso database
func SourceFiles() error {
	muxSourceFiles.Lock()
	defer muxSourceFiles.Unlock()

	// process all sourcefiles
	for i, wf := range config.SourceFiles {
		// test if file exists
		_, err := os.Stat(wf.Location)
		if err != nil {
			if os.IsNotExist(err) {
				// nothing to do
				continue
			}
		}

		// open file to get adif records added since last execution
		f, err := os.Open(wf.Location)
		if err != nil {
			log.Printf("%+v", err)
			return err
		}
		closeSourceFile := func() {
			if cerr := f.Close(); cerr != nil {
				log.Printf("%+v", cerr)
			}
		}

		// get to last location
		_, err = f.Seek(wf.Offset, 0)
		if err != nil {
			log.Printf("%+v", err)
			closeSourceFile()
			return err
		}

		// be sure to process only whole adif records
		var nprocessed int64
		var record string
		var lowerRecord string
		c := []byte{0}
		for {
			_, err := f.Read(c)
			if err != nil {
				if err == io.EOF {
					break
				} else {
					log.Printf("%+v", err)
					closeSourceFile()
					return err
				}
			} else {
				// accumulate characters to test for whole record
				record += string(c)
				lowerRecord += strings.ToLower(string(c))

				// got to the end of a record?
				if strings.HasSuffix(lowerRecord, "<eor>") {
					// parse record to QSO
					newQSO, err := adif.QSOFromADIFRecord(record)
					if err != nil {
						log.Printf("%+v", err)
						closeSourceFile()
						return err
					}

					// if not set, assume current station callsign
					if newQSO.StationCallsign == "" {
						newQSO.StationCallsign = config.Station.Callsign
					}

					// persist to database; skip duplicates already in the log
					err = newQSO.Add()
					if err != nil && !errors.Is(err, qso.ErrAlreadyInLog) {
						log.Printf("%+v", err)
						closeSourceFile()
						return err
					}

					// accumlate bytes processed
					nprocessed += int64(len(record))

					// reset record
					record = ""
					lowerRecord = ""
				}
			}
		}

		// anything processed?
		if nprocessed == 0 {
			closeSourceFile()
			continue
		}

		// update offset
		config.SourceFiles[i].Offset += nprocessed

		// write out changes individually
		err = config.Write()
		if err != nil {
			log.Printf("%+v", err)
			closeSourceFile()
			return err
		}

		closeSourceFile()
	}

	return nil
}
