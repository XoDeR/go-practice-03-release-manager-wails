package trigger_pipeline

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

type BitbucketCreds struct {
	Username    string `json:"username"`
	AppPassword string `json:"appPassword"`
	Workspace   string `json:"workspace"`
	RepoSlug    string `json:"repoSlug"`
	Branch      string `json:"branch"`
}

// PipelineRequest defines the structure for triggering a branch pipeline
type PipelineRequest struct {
	Target struct {
		RefType string `json:"ref_type"`
		Type    string `json:"type"`
		RefName string `json:"ref_name"`
	} `json:"target"`
}

// TriggerPipeline sends the API request to Bitbucket
func Trigger(creds BitbucketCreds) string {
	url := fmt.Sprintf("https://api.bitbucket.org/2.0/repositories/%s/%s/pipelines/", creds.Workspace, creds.RepoSlug)

	// Build the payload
	data := PipelineRequest{}
	data.Target.RefType = "branch"
	data.Target.Type = "pipeline_ref_target"
	data.Target.RefName = creds.Branch

	jsonData, _ := json.Marshal(data)

	// Create request
	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	req.SetBasicAuth(creds.Username, creds.AppPassword)
	req.Header.Set("Content-Type", "application/json")

	// Execute request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Sprintf("Error: %s", err.Error())
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusCreated {
		return "Pipeline triggered successfully!"
	}

	return fmt.Sprintf("Failed with status: %s", resp.Status)
}
