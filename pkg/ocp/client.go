package ocp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Client struct {
	Endpoint  string
	AuthToken string
	Client    *http.Client
}

type CreateInstanceInput struct {
	Name      string
	ProjectID string
	FlavorID  string
	ImageID   string
	NetworkID string
	PublicIP  bool
	UserData  string
}

type graphQLRequest struct {
	Query     string                 `json:"query"`
	Variables map[string]interface{} `json:"variables,omitempty"`
}

type graphQLResponse struct {
	Data   json.RawMessage `json:"data"`
	Errors []graphQLError  `json:"errors"`
}

type graphQLError struct {
	Message string `json:"message"`
}

func NewClient(endpoint, token string) *Client {
	return &Client{
		Endpoint:  endpoint,
		AuthToken: token,
		Client:    &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Client) CreateInstance(input CreateInstanceInput) (string, error) {
	vars := map[string]interface{}{
		"input": map[string]interface{}{
			"name":        input.Name,
			"projectId":   input.ProjectID,
			"flavorId":    input.FlavorID,
			"imageId":     input.ImageID,
			"networkId":   input.NetworkID,
			"publicIp":    input.PublicIP,
			"userDataB64": input.UserData,
		},
	}

	var payload struct {
		CreateInstance struct {
			ID string `json:"id"`
		} `json:"createInstance"`
	}

	if err := c.do(graphQLCreateInstance, vars, &payload); err != nil {
		return "", err
	}

	if payload.CreateInstance.ID == "" {
		return "", fmt.Errorf("missing instance ID in response")
	}

	return payload.CreateInstance.ID, nil
}

func (c *Client) DeleteInstance(instanceID string) error {
	vars := map[string]interface{}{
		"id": instanceID,
	}

	var payload struct {
		DeleteInstance struct {
			Success bool `json:"success"`
		} `json:"deleteInstance"`
	}

	return c.do(graphQLDeleteInstance, vars, &payload)
}

func (c *Client) GetInstanceState(instanceID string) (string, error) {
	vars := map[string]interface{}{
		"id": instanceID,
	}

	var payload struct {
		Instance struct {
			State string `json:"state"`
		} `json:"instance"`
	}

	if err := c.do(graphQLGetInstanceState, vars, &payload); err != nil {
		return "", err
	}

	return payload.Instance.State, nil
}

func (c *Client) GetInstanceIP(instanceID string) (string, error) {
	vars := map[string]interface{}{
		"id": instanceID,
	}

	var payload struct {
		Instance struct {
			PrimaryIP string `json:"primaryIp"`
		} `json:"instance"`
	}

	if err := c.do(graphQLGetInstanceIP, vars, &payload); err != nil {
		return "", err
	}

	return payload.Instance.PrimaryIP, nil
}

func (c *Client) PowerOnInstance(instanceID string) error {
	vars := map[string]interface{}{
		"id": instanceID,
	}

	var payload struct {
		PowerOnInstance struct {
			Success bool `json:"success"`
		} `json:"powerOnInstance"`
	}

	return c.do(graphQLPowerOn, vars, &payload)
}

func (c *Client) PowerOffInstance(instanceID string) error {
	vars := map[string]interface{}{
		"id": instanceID,
	}

	var payload struct {
		PowerOffInstance struct {
			Success bool `json:"success"`
		} `json:"powerOffInstance"`
	}

	return c.do(graphQLPowerOff, vars, &payload)
}

func (c *Client) RebootInstance(instanceID string) error {
	vars := map[string]interface{}{
		"id": instanceID,
	}

	var payload struct {
		RebootInstance struct {
			Success bool `json:"success"`
		} `json:"rebootInstance"`
	}

	return c.do(graphQLReboot, vars, &payload)
}

func (c *Client) do(query string, variables map[string]interface{}, out interface{}) error {
	body, err := json.Marshal(graphQLRequest{Query: query, Variables: variables})
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPost, c.Endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Auth-Token", c.AuthToken)

	resp, err := c.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var gqlResp graphQLResponse
	if err := json.NewDecoder(resp.Body).Decode(&gqlResp); err != nil {
		return err
	}

	if len(gqlResp.Errors) > 0 {
		return fmt.Errorf("ocp graphql error: %s", gqlResp.Errors[0].Message)
	}

	if out == nil {
		return nil
	}

	return json.Unmarshal(gqlResp.Data, out)
}

const graphQLCreateInstance = `mutation CreateInstance($input: CreateInstanceInput!) {
  createInstance(input: $input) {
    id
  }
}`

const graphQLDeleteInstance = `mutation DeleteInstance($id: ID!) {
  deleteInstance(id: $id) {
    success
  }
}`

const graphQLGetInstanceState = `query InstanceState($id: ID!) {
  instance(id: $id) {
    state
  }
}`

const graphQLGetInstanceIP = `query InstanceIP($id: ID!) {
  instance(id: $id) {
    primaryIp
  }
}`

const graphQLPowerOn = `mutation PowerOnInstance($id: ID!) {
  powerOnInstance(id: $id) {
    success
  }
}`

const graphQLPowerOff = `mutation PowerOffInstance($id: ID!) {
  powerOffInstance(id: $id) {
    success
  }
}`

const graphQLReboot = `mutation RebootInstance($id: ID!) {
  rebootInstance(id: $id) {
    success
  }
}`
