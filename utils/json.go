// Copyright (C) 2019-2022, Ava Labs, Inc. All rights reserved.
// See the file LICENSE for licensing terms.

package utils

import "encoding/json"

// Set k=v in JSON string
// e.g., "track-subnets" is the key and value is "a,b,c".
func SetJSONKey(jsonBody string, k string, v string) (string, error) {
	var config map[string]interface{}

	if err := json.Unmarshal([]byte(jsonBody), &config); err != nil {
		return "", err
	}
	if config == nil {
		config = map[string]interface{}{}
	}

	if v == "" {
		delete(config, k)
	} else {
		config[k] = v
	}

	updatedJSON, err := json.Marshal(config)
	if err != nil {
		return "", err
	}
	return string(updatedJSON), nil
}

func CombineJSONs(baseJSON string, addedJSON string) (string, error) {
	var baseConfig map[string]interface{}
	if err := json.Unmarshal([]byte(baseJSON), &baseConfig); err != nil {
		return "", err
	}
	if baseConfig == nil {
		baseConfig = map[string]interface{}{}
	}
	var addedConfig map[string]interface{}
	if err := json.Unmarshal([]byte(addedJSON), &addedConfig); err != nil {
		return "", err
	}
	for k, v := range addedConfig {
		baseConfig[k] = v
	}
	updatedJSON, err := json.Marshal(baseConfig)
	if err != nil {
		return "", err
	}
	return string(updatedJSON), nil
}
