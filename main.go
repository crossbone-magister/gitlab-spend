package main

import (
	"bufio"
	"fmt"
	"github.com/crossbone-magister/timewlib"
	"gitlab-spend/config"
	"gitlab-spend/issue"
	"gitlab-spend/logic"
	"gitlab-spend/output"
	"log"
	"net/http"
	"os"
)

func main() {
	var client = &http.Client{}
	if raw, err := timewlib.Parse(os.Stdin); err == nil {
		var configuration timewlib.Configuration = raw.Configuration
		timewlib.ExitOnNoData(raw.Intervals, raw.Configuration)
		timewlib.SetupLogging(configuration)
		var extConfig, configErr = config.New(configuration)
		timewlib.ExitIfError(configErr)
		shouldDedup := deduplicationPrompt(extConfig, configuration)
		if intervals, processErr := timewlib.Process(raw.Intervals); processErr == nil {
			var successes = 0
			var errors = 0
			for _, interval := range intervals {
				toRegister, err := issue.NewIssue(interval)
				if err == nil {
					var err = logic.RegisterTimeSpent(*toRegister, client, extConfig, configuration)
					if err != nil {
						fmt.Println("Error: ", err, " for interval ", interval.String())
						errors++
					} else {
						successes++
					}
					if shouldDedup {
						logic.DedupRegistration(interval, configuration)
					}
				} else {
					log.Printf("Skipping interval %s, no issue found\n\n", interval.String())
				}
			}
			reportErr := output.PrintReport(os.Stdout, intervals, successes, errors, shouldDedup)
			timewlib.ExitIfError(reportErr)
		}
	}
}

func deduplicationPrompt(extConfig config.GitlabSpendConfiguration, configuration timewlib.Configuration) bool {
	var shouldDedup = extConfig.DedupEnabled()
	var err error = nil
	if shouldDedup && configuration.RequireConfirmation() {
		shouldDedup, err = requestConfirmation("Allow the extension to reannotate intervals for deduplication?")
		timewlib.ExitIfError(err)
	}
	return shouldDedup
}

func requestConfirmation(prompt string) (bool, error) {
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	timewlib.ExitIfError(err)

	defer silentClose(tty)

	_, err = fmt.Fprint(tty, prompt, " [y/N] ")
	timewlib.ExitIfError(err)

	reader := bufio.NewReader(tty)
	choice, _, err := reader.ReadRune()
	timewlib.ExitIfError(err)

	return choice == 'Y' || choice == 'y', nil
}

func silentClose(toClose *os.File) {
	if err := toClose.Close(); err != nil {
		log.Println("Error closing response", err)
	}
}
