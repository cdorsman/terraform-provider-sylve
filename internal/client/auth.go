package client

import (
	"encoding/json"
	"fmt"
)

// Login authenticates with a Sylve user and returns the API token.
func (c *Client) Login(username, password string) (string, error) {
	body, err := c.doRequest("POST", "/auth/login", map[string]string{
		"username": username,
		"password": password,
		"authType": "sylve",
	})
	if err != nil {
		return "", err
	}

	var result struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("error unmarshaling login response: %w", err)
	}
	if result.Token == "" {
		return "", fmt.Errorf("login succeeded but no token was returned")
	}

	return result.Token, nil
}
