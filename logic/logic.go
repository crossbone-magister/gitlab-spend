package logic

import (
	"fmt"
	"gitlab-spend/config"
	"gitlab-spend/issue"
	"io"
	"log"
	"net/http"
	"net/url"
	"os/exec"
	"strings"

	"github.com/crossbone-magister/timewlib"
)

func RegisterTimeSpent(issue issue.Issue, client *http.Client, config config.GitlabSpendConfiguration, timewConfig timewlib.Configuration) error {
	var requestBody = url.Values{"duration": {issue.Duration.String()}, "summary": {issue.Details()}}
	log.Println(requestBody)
	var apiUrl = fmt.Sprintf("https://%s/api/v4/projects/%s/issues/%s/add_spent_time", config.Host(), url.PathEscape(issue.Project), issue.Iid)
	var request, _ = http.NewRequest(http.MethodPost, apiUrl, strings.NewReader(requestBody.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("PRIVATE-TOKEN", config.Token())
	log.Println(request)
	var response, err = client.Do(request)
	if err != nil {
		return err
	}
	defer closeBody(response)
	if response.StatusCode != 201 {
		if timewConfig.IsDebug() {
			log.Println(response)
			all, err := io.ReadAll(response.Body)
			if err != nil {
				log.Println("Error reading response body:", err)
			} else {
				log.Println("Response body: ", string(all))
			}
		}
		return fmt.Errorf("unexpected response code: %s for issue %s", response.Status, issue.Iid)
	}
	return nil
}

func closeBody(response *http.Response) {
	if err := response.Body.Close(); err != nil {
		log.Println("Error closing response", err)
	}
}

func DedupRegistration(interval timewlib.Interval, timewConfig timewlib.Configuration) {
	cmd := exec.Command("timew", "annotate", fmt.Sprintf("@%d", interval.Id), fmt.Sprintf("registered:%s", interval.Annotation))
	output, err := cmd.Output()
	if err != nil {
		log.Println("Dedup command execution error:", err)
	} else if timewConfig.IsDebug() {
		log.Println("Dedup command execution output:", string(output))
	}
}
