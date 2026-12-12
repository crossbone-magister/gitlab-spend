package output

import (
	"fmt"
	"io"

	"github.com/crossbone-magister/timewlib"
)

func PrintReport(output io.Writer, intervals []timewlib.Interval, successes int, errors int, shouldDedup bool) error {
	_, err := fmt.Fprintln(output, "Intervals processed:", len(intervals))
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(output, "Intervals registered:", successes)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(output, "Intervals registration failed:", errors)
	if err != nil {
		return err
	}
	var dedup = "NO"
	if shouldDedup {
		dedup = "YES"
	}
	_, err = fmt.Fprintln(output, "Intervals reannotated for deduplication:", dedup)
	if err != nil {
		return err
	}
	return nil
}
