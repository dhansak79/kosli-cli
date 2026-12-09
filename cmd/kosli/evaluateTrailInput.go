package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/kosli-dev/cli/internal/evaluate"
	"github.com/kosli-dev/cli/internal/requests"
)

func fetchAndEnrichTrail(flowName, trailName string, attestations []string) (any, error) {
	trailURL, err := url.JoinPath(global.Host, "api/v2/trails", global.Org, flowName, trailName)
	if err != nil {
		return nil, err
	}

	reqParams := &requests.RequestParams{
		Method: http.MethodGet,
		URL:    trailURL,
		Token:  global.ApiToken,
	}
	response, err := kosliClient.Do(reqParams)
	if err != nil {
		return nil, err
	}

	var trailData any
	err = json.Unmarshal([]byte(response.Body), &trailData)
	if err != nil {
		return nil, fmt.Errorf("failed to parse trail response: %v", err)
	}

	trailData = evaluate.TransformTrail(trailData)
	trailData = evaluate.FilterAttestations(trailData, attestations)

	ids := evaluate.CollectAttestationIDs(trailData)
	if len(ids) == 0 {
		return trailData, nil
	}
	details, err := fetchTrailAttestationDetails(ids)
	if err != nil {
		return nil, err
	}
	return evaluate.RehydrateTrail(trailData, details), nil
}

func fetchTrailAttestationDetails(ids []string) (map[string]any, error) {
	endpoint, err := url.JoinPath(global.Host, "api/v2/attestations", global.Org)
	if err != nil {
		return nil, err
	}
	details := make(map[string]any)
	for _, id := range ids {
		entry, err := fetchTrailAttestation(endpoint, id)
		if err != nil {
			return nil, err
		}
		if entry != nil {
			details[id] = entry
		}
	}
	return details, nil
}

func fetchTrailAttestation(endpoint, id string) (map[string]any, error) {
	query := url.Values{"attestation_id": {id}}
	response, err := kosliClient.Do(&requests.RequestParams{
		Method: http.MethodGet,
		URL:    endpoint + "?" + query.Encode(),
		Token:  global.ApiToken,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to fetch attestation detail for %s: %w", id, err)
	}
	var wrapper map[string]any
	if err := json.Unmarshal([]byte(response.Body), &wrapper); err != nil {
		return nil, fmt.Errorf("failed to parse attestation detail for %s: %w", id, err)
	}
	entries, _ := wrapper["data"].([]any)
	if len(entries) == 0 {
		return nil, nil
	}
	entry, _ := entries[0].(map[string]any)
	return entry, nil
}
